//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/stretchr/testify/require"
)

func customCompositeBillingContext(group *Group) context.Context {
	ctx := context.WithValue(context.Background(), ctxkey.Group, group)
	ctx = WithCustomGroupModelResolution(ctx, "my-flash", "flash-per-call")
	return WithCompositeRouteDecision(ctx, CompositeRouteDecision{
		Matched: true, PublicModel: "flash-per-call", UpstreamModel: "gemini-2.5-flash", TargetPlatform: PlatformGemini,
	})
}

func TestCustomGroupCompositePerRequestReservation(t *testing.T) {
	price, concretePrice := .08, .24
	group := &Group{ID: 42, Hydrated: true, Status: StatusActive, Platform: PlatformComposite, RateMultiplier: 1.25, ModelPricing: []ChannelModelPricing{
		{Models: []string{"flash-per-call"}, BillingMode: BillingModePerRequest, PerRequestPrice: &price},
		{Models: []string{"gemini-2.5-flash"}, BillingMode: BillingModePerRequest, PerRequestPrice: &concretePrice},
	}}
	key := &APIKey{ID: 1, User: &User{ID: 9}, GroupID: &group.ID, Group: group}
	svc := newInflightEstimateGateway(t, nil)
	for _, source := range []string{"", BillingModelSourceRequested, BillingModelSourceChannelMapped} {
		t.Run(source, func(t *testing.T) {
			deps := svc.inflightEstimateDeps()
			deps.resolveMapping = func(_ context.Context, _ int64, model string) ChannelMappingResult {
				return ChannelMappingResult{MappedModel: model, BillingModelSource: source}
			}
			deps.accountMappedModels = func(context.Context, *APIKey, string) []string {
				t.Fatal("explicit source tariff must not fall back to account prices")
				return nil
			}
			cost, priced := deps.estimate(customCompositeBillingContext(group), key, InflightEstimateRequest{
				Model: "gemini-2.5-flash", BodyBytes: 10000, MaxTokens: 1000000,
			})
			require.True(t, priced)
			require.InDelta(t, price*group.RateMultiplier, cost, 1e-12)
		})
	}
}

func TestCustomGroupCompositeBillingModelPrecedence(t *testing.T) {
	price, mappedPrice, concretePrice := .08, .16, .24
	group := &Group{ID: 42, Hydrated: true, Status: StatusActive, Platform: PlatformComposite, RateMultiplier: 1.25, ModelPricing: []ChannelModelPricing{
		{Models: []string{"flash-per-call"}, BillingMode: BillingModePerRequest, PerRequestPrice: &price},
		{Models: []string{"actual-channel-model"}, BillingMode: BillingModePerRequest, PerRequestPrice: &mappedPrice},
		{Models: []string{"gemini-2.5-flash"}, BillingMode: BillingModePerRequest, PerRequestPrice: &concretePrice},
	}}
	key := &APIKey{ID: 1, User: &User{ID: 9}, GroupID: &group.ID, Group: group}
	svc := newInflightEstimateGateway(t, nil)
	openai := &OpenAIGatewayService{billingService: svc.billingService, resolver: svc.resolver}
	ctx := customCompositeBillingContext(group)
	for _, tt := range []struct {
		policy string
		mapped bool
		want   string
	}{
		{BillingModelSourceRequested, true, "flash-per-call"},
		{BillingModelSourceChannelMapped, false, "flash-per-call"},
		{BillingModelSourceChannelMapped, true, "actual-channel-model"},
		{BillingModelSourceUpstream, false, "gemini-2.5-flash"},
	} {
		t.Run(tt.policy+"/"+tt.want, func(t *testing.T) {
			mapping := ChannelMappingResult{MappedModel: "gemini-2.5-flash", BillingModelSource: tt.policy, Mapped: tt.mapped}
			if tt.mapped {
				mapping.MappedModel = "actual-channel-model"
			}
			deps := svc.inflightEstimateDeps()
			deps.resolveMapping = func(context.Context, int64, string) ChannelMappingResult { return mapping }
			primary, _, _, fixed := inflightBillingModelCandidates(ctx, deps, key, "gemini-2.5-flash")
			require.Equal(t, tt.want, primary[0])
			require.Equal(t, tt.want == "flash-per-call", fixed)
			fields := mapping.ToUsageFields("my-flash", "gemini-2.5-flash")
			model := svc.recordUsageBillingModel(ctx, key, nil, &ForwardResult{Model: "gemini-2.5-flash", UpstreamModel: "gemini-2.5-flash"}, fields)
			require.Equal(t, tt.want, model)
			candidates := openai.openAIRecordUsageBillingModels(ctx, &OpenAIRecordUsageInput{
				APIKey: key, Account: &Account{Platform: PlatformOpenAI}, ChannelUsageFields: fields,
				Result: &OpenAIForwardResult{Model: "gemini-2.5-flash", UpstreamModel: "gemini-2.5-flash"},
			})
			require.Equal(t, tt.want, candidates[0])
		})
	}
}

func TestCustomGroupCompositePricingAdmissionUsesSourceTariff(t *testing.T) {
	price := .08
	group := &Group{ID: 42, Hydrated: true, Status: StatusActive, Platform: PlatformComposite, ModelPricing: []ChannelModelPricing{
		{Models: []string{"flash-per-call"}, BillingMode: BillingModePerRequest, PerRequestPrice: &price},
	}}
	billing := newTestBillingService()
	gateway := &GatewayService{billingService: billing, resolver: NewModelPricingResolver(nil, billing)}
	openai := &OpenAIGatewayService{billingService: billing, resolver: NewModelPricingResolver(nil, billing)}
	account := &Account{Platform: PlatformGemini}
	ctx := customCompositeBillingContext(group)
	require.NoError(t, gateway.validateSelectedAccountPricing(ctx, &group.ID, "vendor-unknown-model", account))
	require.NoError(t, openai.validateSelectedAccountPricing(ctx, &group.ID, "vendor-unknown-model", account))
	group.ModelPricing = nil
	require.ErrorIs(t, gateway.validateSelectedAccountPricing(ctx, &group.ID, "vendor-unknown-model", account), ErrModelPricingUnavailable)
}

func TestCustomGroupCompositePerRequestGatewaySettlement(t *testing.T) {
	for _, source := range []string{"", BillingModelSourceRequested, BillingModelSourceChannelMapped} {
		t.Run(source, func(t *testing.T) {
			usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
			userRepo := &openAIRecordUsageUserRepoStub{}
			svc := newGatewayRecordUsageServiceForTest(usageRepo, userRepo, &openAIRecordUsageSubRepoStub{})
			svc.resolver = NewModelPricingResolver(nil, svc.billingService)
			svc.usageBillingRepo = &gatewayUsageBillingRepoForTest{userRepo: userRepo}
			price, concretePrice := .08, .24
			group := &Group{ID: 42, Hydrated: true, Status: StatusActive, Platform: PlatformComposite, RateMultiplier: 1.25, ModelPricing: []ChannelModelPricing{
				{Models: []string{"flash-per-call"}, BillingMode: BillingModePerRequest, PerRequestPrice: &price},
				{Models: []string{"gemini-2.5-flash"}, BillingMode: BillingModePerRequest, PerRequestPrice: &concretePrice},
			}}
			input := &RecordUsageInput{
				Result: &ForwardResult{
					RequestID: "nested-composite", Model: "gemini-2.5-flash", UpstreamModel: "gemini-2.5-flash",
					Usage: ClaudeUsage{InputTokens: 1200, OutputTokens: 300}, Duration: time.Second,
				},
				APIKey: &APIKey{ID: 1, GroupID: &group.ID, Group: group}, User: &User{ID: 9}, Account: &Account{ID: 3, Platform: PlatformGemini},
				ChannelUsageFields: ChannelUsageFields{OriginalModel: "my-flash", ChannelMappedModel: "my-flash", BillingModelSource: source},
			}
			ctx := customCompositeBillingContext(group)
			require.InDelta(t, price*group.RateMultiplier, svc.QuoteUsageCost(ctx, input), 1e-12)
			require.NoError(t, svc.RecordUsage(ctx, input))
			require.NotNil(t, usageRepo.lastLog)
			require.Equal(t, "my-flash", usageRepo.lastLog.RequestedModel)
			require.Equal(t, "gemini-2.5-flash", *usageRepo.lastLog.UpstreamModel)
			require.Equal(t, string(BillingModePerRequest), *usageRepo.lastLog.BillingMode)
			require.InDelta(t, price*group.RateMultiplier, usageRepo.lastLog.ActualCost, 1e-12)
			require.InDelta(t, price*group.RateMultiplier, userRepo.lastAmount, 1e-12)
		})
	}
}

func TestCustomGroupCompositePerRequestOpenAISettlement(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, &openAIRecordUsageSubRepoStub{}, nil)
	svc.resolver = NewModelPricingResolver(nil, svc.billingService)
	price, concretePrice := .08, .24
	group := &Group{ID: 42, Hydrated: true, Status: StatusActive, Platform: PlatformComposite, RateMultiplier: 1.25, ModelPricing: []ChannelModelPricing{
		{Models: []string{"flash-per-call"}, BillingMode: BillingModePerRequest, PerRequestPrice: &price},
		{Models: []string{"gemini-2.5-flash"}, BillingMode: BillingModePerRequest, PerRequestPrice: &concretePrice},
	}}
	err := svc.RecordUsage(customCompositeBillingContext(group), &OpenAIRecordUsageInput{
		Result: &OpenAIForwardResult{
			RequestID: "nested-composite-openai", Model: "gemini-2.5-flash", UpstreamModel: "gemini-2.5-flash",
			Usage: OpenAIUsage{InputTokens: 1200, OutputTokens: 300}, Duration: time.Second,
		},
		APIKey: &APIKey{ID: 1, GroupID: &group.ID, Group: group}, User: &User{ID: 9}, Account: &Account{ID: 3, Platform: PlatformOpenAI},
		ChannelUsageFields: ChannelUsageFields{OriginalModel: "my-flash", ChannelMappedModel: "my-flash"},
	})
	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "my-flash", usageRepo.lastLog.RequestedModel)
	require.Equal(t, "gemini-2.5-flash", *usageRepo.lastLog.UpstreamModel)
	require.Equal(t, string(BillingModePerRequest), *usageRepo.lastLog.BillingMode)
	require.InDelta(t, price*group.RateMultiplier, usageRepo.lastLog.ActualCost, 1e-12)
	require.InDelta(t, price*group.RateMultiplier, userRepo.lastAmount, 1e-12)
}
