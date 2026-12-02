//go:build unit

package service

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestChannelPriceMultiplierBilling(t *testing.T) {
	bs := newTestBillingService()
	for _, multiplier := range []*float64{nil, testPtrFloat64(1), testPtrFloat64(0.25), testPtrFloat64(3)} {
		card := ChannelModelPricing{
			Platform: PlatformOpenAI, Models: []string{"claude-sonnet-4"},
			PriceMultiplier: multiplier, InputPrice: testPtrFloat64(1e-6), OutputPrice: testPtrFloat64(5e-6),
			FastMultiplier: testPtrFloat64(2.5), FlexMultiplier: testPtrFloat64(0.4), UltrafastMultiplier: testPtrFloat64(6),
		}
		groupID := int64(9876)
		resolver := NewModelPricingResolver(newChannelServiceWithPricings(groupID, []ChannelModelPricing{card}), bs)
		factor := 1.0
		if multiplier != nil {
			factor = *multiplier
		}
		for tier, tierFactor := range map[string]float64{"default": 1, "priority": 2.5, "flex": 0.4, "ultrafast": 6} {
			input := CostInput{Ctx: context.Background(), Model: "claude-sonnet-4", GroupID: &groupID,
				Tokens: UsageTokens{InputTokens: 1000, OutputTokens: 200}, RateMultiplier: 1.5,
				ServiceTier: tier, Resolver: resolver, DisableModelLongContextPricing: true}
			cost, err := bs.CalculateCostUnified(input)
			require.NoError(t, err)
			require.InDelta(t, 0.002*factor*tierFactor, cost.TotalCost, 1e-12)
			require.InDelta(t, cost.TotalCost*1.5, cost.ActualCost, 1e-12)
			legacy, err := bs.calculateCostInternalWithPolicy(input.Model, input.Tokens, input.RateMultiplier, tier, &card, false)
			require.NoError(t, err)
			require.InDelta(t, cost.TotalCost, legacy.TotalCost, 1e-12)
		}
		require.Equal(t, 1e-6, *card.InputPrice)
	}
}

func TestChannelPriceMultiplierInheritedCatalogAndIntervals(t *testing.T) {
	bs := newTestBillingService()
	resolver := NewModelPricingResolver(nil, bs)
	catalog, err := bs.GetModelPricing("claude-sonnet-4")
	require.NoError(t, err)
	card := ChannelModelPricing{PriceMultiplier: testPtrFloat64(2), ImageOutputPrice: testPtrFloat64(8e-6),
		Intervals: []PricingInterval{{MinTokens: 100, InputPrice: testPtrFloat64(7e-6), OutputMultiplier: testPtrFloat64(3)}}}
	resolved := resolver.resolveConfiguredPricing(&card, "claude-sonnet-4", PricingSourceChannel)
	base := resolver.GetIntervalPricing(resolved, 50)
	require.InDelta(t, catalog.InputPricePerToken*2, base.InputPricePerToken, 1e-15)
	require.InDelta(t, catalog.OutputPricePerToken*2, base.OutputPricePerToken, 1e-15)
	for i := 0; i < 2; i++ {
		interval := resolver.GetIntervalPricing(resolved, 101)
		require.Equal(t, 14e-6, interval.InputPricePerToken)
		require.InDelta(t, catalog.OutputPricePerToken*6, interval.OutputPricePerToken, 1e-15)
		require.Equal(t, 16e-6, interval.ImageOutputPricePerToken)
	}
	require.Equal(t, 7e-6, *card.Intervals[0].InputPrice)
	after, err := bs.GetModelPricing("claude-sonnet-4")
	require.NoError(t, err)
	require.Equal(t, catalog.InputPricePerToken, after.InputPricePerToken)
}

func TestChannelPriceMultiplierStacksWithTimeAndReasoning(t *testing.T) {
	bs := newTestBillingService()
	resolver := NewModelPricingResolver(nil, bs)
	card := ChannelModelPricing{InputPrice: testPtrFloat64(1e-6), PriceMultiplier: testPtrFloat64(3),
		FastMultiplier: testPtrFloat64(2), ReasoningEffortMultipliers: map[string]float64{"high": 4},
		TimePricing: &ChannelTimePricing{Timezone: "UTC", Periods: []ChannelTimePricingPeriod{
			{StartTime: "10:00", EndTime: "12:00", Multiplier: 0.5},
		}}}
	cost, err := bs.CalculateCostUnified(CostInput{Model: "claude-sonnet-4", Tokens: UsageTokens{InputTokens: 1000},
		Resolver: resolver, Resolved: resolver.resolveConfiguredPricing(&card, "claude-sonnet-4", PricingSourceChannel),
		ServiceTier: "priority", ReasoningEffort: "high", RateMultiplier: 1.5,
		PricingAt: time.Date(2026, 12, 2, 11, 0, 0, 0, time.UTC)})
	require.NoError(t, err)
	require.InDelta(t, 0.001*3*2*4*0.5, cost.TotalCost, 1e-12)
	require.InDelta(t, cost.TotalCost*1.5, cost.ActualCost, 1e-12)
}

func TestChannelPriceMultiplierPerRequestAndReservation(t *testing.T) {
	bs := newTestBillingService()
	resolver := NewModelPricingResolver(nil, bs)
	for _, mode := range []BillingMode{BillingModePerRequest, BillingModeImage, BillingModeVideo} {
		card := ChannelModelPricing{BillingMode: mode, PriceMultiplier: testPtrFloat64(2.5),
			PerRequestPrice: testPtrFloat64(0.1), Intervals: []PricingInterval{{TierLabel: "HD", PerRequestPrice: testPtrFloat64(0.4)}}}
		resolved := resolver.resolveConfiguredPricing(&card, "custom", PricingSourceChannel)
		require.InDelta(t, 1, maxPerRequestPrice(resolved), 1e-12)
		for _, tier := range []string{"", "HD"} {
			cost, err := bs.CalculateCostUnified(CostInput{Model: "custom", Resolver: resolver, Resolved: resolved,
				SizeTier: tier, RequestCount: 2, RateMultiplier: 1.5})
			require.NoError(t, err)
			want := 0.5
			if tier == "HD" {
				want = 2
			}
			require.InDelta(t, want, cost.TotalCost, 1e-12)
			require.InDelta(t, want*1.5, cost.ActualCost, 1e-12)
		}
	}
}

func TestChannelPriceMultiplierEffectivePrices(t *testing.T) {
	p := testPtrFloat64(0.01)
	card := ChannelModelPricing{PriceMultiplier: testPtrFloat64(3), InputPrice: p, OutputPrice: p,
		CacheWritePrice: p, CacheWrite1hPrice: p, CacheWrite12hPrice: p, CacheReadPrice: p,
		ImageInputPrice: p, ImageOutputPrice: p, PerRequestPrice: p,
		Intervals: []PricingInterval{{InputPrice: p, OutputPrice: p, CacheWritePrice: p, CacheWrite1hPrice: p,
			CacheWrite12hPrice: p, CacheReadPrice: p, PerRequestPrice: p, InputMultiplier: testPtrFloat64(2)}}}
	effective := card.EffectivePrices()
	for _, price := range []*float64{effective.InputPrice, effective.OutputPrice, effective.CacheWritePrice,
		effective.CacheWrite1hPrice, effective.CacheWrite12hPrice, effective.CacheReadPrice, effective.ImageInputPrice,
		effective.ImageOutputPrice, effective.PerRequestPrice, effective.Intervals[0].InputPrice,
		effective.Intervals[0].OutputPrice, effective.Intervals[0].CacheWritePrice, effective.Intervals[0].CacheWrite1hPrice,
		effective.Intervals[0].CacheWrite12hPrice, effective.Intervals[0].CacheReadPrice, effective.Intervals[0].PerRequestPrice} {
		require.Equal(t, 0.03, *price)
	}
	require.Equal(t, 2.0, *effective.Intervals[0].InputMultiplier)
	require.Equal(t, effective, effective.EffectivePrices())
	require.Equal(t, 0.01, *p)
	cost := calculateStatsCost(&card, UsageTokens{InputTokens: 10}, 1)
	require.NotNil(t, cost)
	require.InDelta(t, 0.3, *cost, 1e-12)
}

func TestChannelPriceMultiplierValidation(t *testing.T) {
	for _, value := range []float64{0, -1, math.Inf(1), math.Inf(-1), math.NaN()} {
		err := checkPricesNotNegative(ChannelModelPricing{PriceMultiplier: &value})
		require.Error(t, err)
	}
	for _, value := range []float64{0.01, 1, 5} {
		require.NoError(t, checkPricesNotNegative(ChannelModelPricing{PriceMultiplier: &value}))
	}
}

func TestChannelPriceMultiplierPlazaImages(t *testing.T) {
	card := ChannelModelPricing{BillingMode: BillingModeToken, PriceMultiplier: testPtrFloat64(2),
		ImageInputPrice: testPtrFloat64(3e-6), ImageOutputPrice: testPtrFloat64(10e-6)}
	schedule := &ContextPricingSchedule{Tiers: []ContextPricingTier{{Input: testPtrFloat64(4e-6), Output: testPtrFloat64(20e-6)}}}
	pricing := plazaPricingFromSchedule(&card, schedule).EffectivePrices()
	require.Equal(t, 4e-6, *pricing.InputPrice)
	require.Equal(t, 20e-6, *pricing.OutputPrice)
	require.Equal(t, 6e-6, *pricing.ImageInputPrice)
	require.Equal(t, 20e-6, *pricing.ImageOutputPrice)
	require.Equal(t, 10e-6, *card.ImageOutputPrice)

	card = ChannelModelPricing{BillingMode: BillingModeImage, PriceMultiplier: testPtrFloat64(2),
		PerRequestPrice: testPtrFloat64(0.2), Intervals: []PricingInterval{{TierLabel: "4K", PerRequestPrice: testPtrFloat64(0.3)}}}
	group := &Group{ImagePrice1K: testPtrFloat64(0.1)}
	pricing = plazaImageDisplayPricing(&card, group).EffectivePrices()
	require.Len(t, pricing.Intervals, 3)
	require.InDelta(t, 0.1, *pricing.Intervals[0].PerRequestPrice, 1e-12)
	require.InDelta(t, 0.4, *pricing.Intervals[1].PerRequestPrice, 1e-12)
	require.InDelta(t, 0.6, *pricing.Intervals[2].PerRequestPrice, 1e-12)
	require.Equal(t, 0.2, *card.PerRequestPrice)
}

func TestChannelPriceMultiplierAcceptance(t *testing.T) {
	account := &Account{Platform: PlatformGemini, GroupIDs: []int64{12}}
	billing := &BillingService{fallbackPrices: map[string]*ModelPricing{
		"gemini-4-argon": {InputPricePerToken: 2e-6, OutputPricePerToken: 10e-6, CacheReadPricePerToken: 0.2e-6},
	}}
	service := NewChannelAcceptanceService(nil, nil, nil, billing, nil)
	for _, inherited := range []bool{false, true} {
		card := &ChannelModelPricing{BillingMode: BillingModeToken, PriceMultiplier: testPtrFloat64(2.5)}
		if !inherited {
			card.InputPrice, card.OutputPrice, card.CacheReadPrice = testPtrFloat64(2e-6), testPtrFloat64(10e-6), testPtrFloat64(0.2e-6)
		}
		service.channels = acceptanceChannelPricingStub{12: {"gemini-4-argon": card}}
		price := service.price(context.Background(), account, "gemini-4-argon", "gemini-4-argon", nil)
		require.NotNil(t, price)
		require.InDelta(t, 5, price.InputPerMillion, 1e-12)
		require.InDelta(t, 25, price.OutputPerMillion, 1e-12)
		require.InDelta(t, 0.5, price.CachePerMillion, 1e-12)
	}
	for _, inherited := range []bool{false, true} {
		for _, timeBased := range []bool{false, true} {
			card := &ChannelModelPricing{BillingMode: BillingModeToken, PriceMultiplier: testPtrFloat64(2)}
			if !inherited {
				card.InputPrice, card.OutputPrice = testPtrFloat64(2e-6), testPtrFloat64(10e-6)
			}
			if timeBased {
				card.TimePricing = &ChannelTimePricing{}
			} else {
				card.Intervals = []PricingInterval{{InputPrice: testPtrFloat64(3e-6)}}
			}
			other := card.Clone()
			other.PriceMultiplier = testPtrFloat64(3)
			service.channels = acceptanceChannelPricingStub{12: {"gemini-4-argon": card}, 13: {"gemini-4-argon": &other}}
			account.GroupIDs = []int64{12, 13}
			price := service.price(context.Background(), account, "gemini-4-argon", "gemini-4-argon", nil)
			require.NotNil(t, price)
			require.InDelta(t, 6, price.InputPerMillion, 1e-12)
			require.InDelta(t, 30, price.OutputPerMillion, 1e-12)
			require.InDelta(t, 0.6, price.CachePerMillion, 1e-12)
		}
	}
}
