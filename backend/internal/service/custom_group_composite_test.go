//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func customCompositeGateway() *GatewayService {
	return &GatewayService{
		accountRepo: customGroupAvailabilityAccountRepoStub{accountsByGroupID: map[int64][]Account{
			42: {
				{Platform: PlatformGemini, Credentials: map[string]any{"model_mapping": map[string]any{"gemini-2.5-flash": "gemini-2.5-flash"}}},
				{Platform: PlatformAnthropic, Credentials: map[string]any{"model_mapping": map[string]any{"claude-sonnet-4-5": "claude-sonnet-4-5"}}},
			},
		}},
		compositeResolver: NewCompositeRouteResolver(compositeRouteRepoStub{routes: []CompositeModelRoute{
			{ID: 1, GroupID: 42, Enabled: true, MatchType: CompositeRouteMatchExact, PublicModel: "flash-per-call", UpstreamModel: "gemini-2.5-flash", TargetPlatform: PlatformGemini},
			{ID: 2, GroupID: 42, Enabled: true, MatchType: CompositeRouteMatchExact, PublicModel: "ag-flash", UpstreamModel: "gemini-2.5-flash", TargetPlatform: PlatformAntigravity},
			{ID: 3, GroupID: 42, Enabled: true, MatchType: CompositeRouteMatchExact, PublicModel: "ag-claude", UpstreamModel: "claude-sonnet-4-5", TargetPlatform: PlatformAntigravity},
		}}),
	}
}

func TestCustomGroupCompositeSourceCatalogAndValidation(t *testing.T) {
	ctx := context.Background()
	source := &Group{ID: 42, Status: StatusActive, Platform: PlatformComposite}
	gateway := customCompositeGateway()
	for _, catalog := range [][]string{gateway.CustomGroupSourceModels(ctx, source), gateway.CustomGroupSourceModelsCached(ctx, source)} {
		require.ElementsMatch(t, []string{"gemini-2.5-flash", "claude-sonnet-4-5", "flash-per-call", "ag-flash", "ag-claude"}, catalog)
	}
	svc := &UserCustomGroupService{
		userRepo:  customGroupValidationUserRepoStub{user: &User{ID: 9}},
		groupRepo: customGroupValidationGroupRepoStub{groups: map[int64]*Group{42: source}},
		gateway:   gateway,
	}
	models := []UserCustomGroupModelInput{{PublicModel: "my-flash", SourceGroupID: 42, SourceModel: "flash-per-call"}}
	require.NoError(t, svc.validateModels(ctx, 9, models))
	models[0].SourceModel = "missing-model"
	require.ErrorIs(t, svc.validateModels(ctx, 9, models), ErrUserCustomGroupInvalidModel)

	source.ModelAllowlist = GroupModelAllowlist{Enabled: true, Models: []string{"flash-per-call", "gemini-missing"}}
	require.Equal(t, []string{"flash-per-call"}, gateway.CustomGroupSourceModels(ctx, source))
	models[0].SourceModel = "gemini-2.5-flash"
	require.ErrorIs(t, svc.validateModels(ctx, 9, models), ErrUserCustomGroupInvalidModel)
}

func TestCustomGroupCompositeSourceResolveAndPermissions(t *testing.T) {
	ctx := context.Background()
	source := &Group{ID: 42, Status: StatusActive, Platform: PlatformComposite}
	customID := int64(7)
	key := &APIKey{UserID: 9, User: &User{ID: 9}, CustomGroupID: &customID}
	svc := &APIKeyService{
		customGroupRepo:    customGroupRouteRepoStub{route: &UserCustomGroupModel{PublicModel: "my-flash", SourceModel: "flash-per-call", SourceGroupID: 42}},
		groupRepo:          customGroupSourceRepoStub{groups: map[int64]*Group{42: source}},
		customGroupGateway: customCompositeGateway(),
	}
	resolved, err := svc.ResolveCustomGroupModel(ctx, key, "my-flash")
	require.NoError(t, err)
	require.NotSame(t, key, resolved.APIKey)
	require.Nil(t, key.GroupID)
	require.Equal(t, int64(42), *resolved.APIKey.GroupID)
	require.Same(t, source, resolved.APIKey.Group)
	require.Equal(t, customID, *resolved.APIKey.CustomGroupID)
	require.Equal(t, "flash-per-call", resolved.SourceModel)

	for _, change := range []func(){
		func() { source.Status = StatusDisabled },
		func() { source.Status = StatusActive; source.IsExclusive = true },
		func() { source.IsExclusive = false; source.MinTotalRechargeUSD = 50 },
	} {
		change()
		_, err = svc.ResolveCustomGroupModel(ctx, key, "my-flash")
		require.ErrorIs(t, err, ErrGroupNotAllowed)
	}
	key.User.TotalRecharged = 50
	_, err = svc.ResolveCustomGroupModel(ctx, key, "my-flash")
	require.NoError(t, err)
}

func TestCustomGroupCompositeModelsFilterNativeGeminiPerRoute(t *testing.T) {
	source := &Group{ID: 42, Status: StatusActive, Platform: PlatformComposite}
	custom := &UserCustomGroup{ID: 7, Status: StatusActive}
	for _, name := range []string{"gemini-2.5-flash", "claude-sonnet-4-5", "flash-per-call", "ag-flash", "ag-claude"} {
		custom.Models = append(custom.Models, UserCustomGroupModel{PublicModel: "my-" + name, SourceModel: name, SourceGroupID: 42, SourceGroup: source})
	}
	svc := &APIKeyService{customGroupRepo: customGroupRouteRepoStub{group: custom}, customGroupGateway: customCompositeGateway()}
	key := &APIKey{UserID: 9, User: &User{ID: 9}, CustomGroupID: &custom.ID}
	all, err := svc.ListCustomGroupModels(context.Background(), key)
	require.NoError(t, err)
	require.Len(t, all, 5)
	geminiModels, err := svc.ListCustomGroupModelsForPlatform(context.Background(), key, PlatformGemini)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"my-gemini-2.5-flash", "my-flash-per-call", "my-ag-flash"}, geminiModels)
}

func TestCustomGroupCompositeSourceRestoresAfterReenable(t *testing.T) {
	source := &Group{ID: 42, Status: StatusDisabled, Platform: PlatformComposite}
	model := UserCustomGroupModel{ID: 3, SourceGroupID: 42, SourceGroup: source, SourceModel: "flash-per-call", PublicModel: "my-flash"}
	svc := &UserCustomGroupService{userRepo: customGroupValidationUserRepoStub{user: &User{ID: 9}}, gateway: customCompositeGateway()}
	list := func() UserCustomGroup {
		groups := []UserCustomGroup{{ID: 7, Models: []UserCustomGroupModel{model}}}
		require.NoError(t, svc.selectAvailableSources(context.Background(), 9, groups))
		return groups[0]
	}
	disabled := list()
	require.Empty(t, disabled.Models)
	require.Equal(t, []int64{3}, disabled.SuspendedModelIDs)
	source.Status = StatusActive
	active := list()
	require.Len(t, active.Models, 1)
	require.Empty(t, active.SuspendedModelIDs)
}

func TestCustomGroupCompositeResolutionPreservesAllModelIdentities(t *testing.T) {
	ctx := WithCustomGroupModelResolution(context.Background(), "my-flash", "flash-per-call")
	ctx = WithCompositeRouteDecision(ctx, CompositeRouteDecision{Matched: true, PublicModel: "flash-per-call", UpstreamModel: "gemini-2.5-flash", TargetPlatform: PlatformGemini})
	public, source, ok := CustomGroupModelResolutionFromContext(ctx)
	require.True(t, ok)
	require.Equal(t, "my-flash", public)
	require.Equal(t, "flash-per-call", source)
	upstream, ok := ResolvedUpstreamModelFromContext(ctx)
	require.True(t, ok)
	require.Equal(t, "gemini-2.5-flash", upstream)
	require.Equal(t, "my-flash", requestedModelForUsage(ctx, "fallback"))
	require.Equal(t, "my-flash", compositeClientModel(ctx, "fallback"))
	require.Equal(t, "flash-per-call", billingModelFromOriginalUsageField(ctx, "my-flash"))
	require.Equal(t, "flash-per-call", billingModelFromMappedUsageField(ctx, "my-flash"))
	require.Equal(t, "actual-channel-map", billingModelFromMappedUsageField(ctx, "actual-channel-map"))
}

func TestCustomGroupCompositeSourceEligibility(t *testing.T) {
	require.False(t, (*Group)(nil).CanBeCustomGroupSource())
	require.False(t, (&Group{Platform: PlatformComposite, Status: StatusDisabled}).CanBeCustomGroupSource())
	require.False(t, (&Group{Platform: PlatformComposite, Status: StatusActive, IsCategoryDefault: true}).CanBeCustomGroupSource())
	require.False(t, (&Group{Platform: PlatformComposite, Status: StatusActive, SubscriptionType: SubscriptionTypeSubscription, SystemCustomRoutingEnabled: true}).CanBeCustomGroupSource())
	require.True(t, (&Group{Platform: PlatformComposite, Status: StatusActive}).CanBeCustomGroupSource())
}

func TestCustomGroupCompositeEmptyPoolDoesNotResurrectAllowlist(t *testing.T) {
	source := &Group{ID: 42, Platform: PlatformComposite, Status: StatusActive,
		ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"gemini-2.5-flash"}},
	}
	gateway := &GatewayService{accountRepo: customGroupAvailabilityAccountRepoStub{}}
	require.Empty(t, gateway.CustomGroupSourceModels(context.Background(), source))
	require.Empty(t, gateway.CustomGroupSourceModelsCached(context.Background(), source))
}
