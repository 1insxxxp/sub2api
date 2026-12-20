package service

import "context"

type accountPricingCatalogKey struct{}

type accountPricingCatalog struct {
	base     accountModelPricingLookup
	approved map[string]bool
}

func (p accountPricingCatalog) GetModelPricing(model string) (*ModelPricing, error) {
	if p.approved[model] {
		return &ModelPricing{}, nil
	}
	return p.base.GetModelPricing(model)
}

func (s *adminServiceImpl) accountPricingLookup(ctx context.Context) accountModelPricingLookup {
	if lookup, ok := ctx.Value(accountPricingCatalogKey{}).(accountModelPricingLookup); ok {
		return lookup
	}
	return s.billingService
}

// The legacy Ollama save gate can also accept channel prices proved in this transaction.
func (s *adminServiceImpl) accountPricingOllamaContext(ctx context.Context, draft AccountModelPricingDraft) (context.Context, error) {
	if s.billingService == nil || draft.GroupIDs == nil || len(*draft.GroupIDs) == 0 {
		return ctx, nil
	}
	approved := map[string]bool{}
	for requested, upstream := range draft.ModelMapping {
		if upstream == "" {
			upstream = requested
		}
		covered := true
		for _, id := range *draft.GroupIDs {
			group, err := s.groupRepo.GetByID(ctx, id)
			if err != nil {
				return ctx, err
			}
			channelID, err := s.pricingChannels.GetChannelIDByGroupID(ctx, id)
			if err != nil {
				return ctx, err
			}
			if channelID == 0 {
				covered = false
				break
			}
			channel, err := s.pricingChannels.GetByID(ctx, channelID)
			if err != nil {
				return ctx, err
			}
			lookupCtx := ctx
			if group.Platform == PlatformComposite {
				lookupCtx = WithResolvedTargetPlatform(ctx, PlatformOllamaCloud)
			}
			if _, valid := accountPricingChannelModel(lookupCtx, channel, group, requested, draft.ModelMapping, s.billingService); !valid || !channel.IsActive() {
				covered = false
				break
			}
		}
		if covered {
			approved[upstream] = true
		}
	}
	return context.WithValue(ctx, accountPricingCatalogKey{}, accountPricingCatalog{base: s.billingService, approved: approved}), nil
}
