package service

func (p *ChannelModelPricing) priceMultiplier() float64 {
	if p == nil || p.PriceMultiplier == nil {
		return 1
	}
	return *p.PriceMultiplier
}

// EffectivePrices projects a saved card into unit prices without modifying the
// saved prices. Clearing the multiplier makes the projection safe to reuse.
func (p ChannelModelPricing) EffectivePrices() ChannelModelPricing {
	cp := p.Clone()
	multiplier := p.priceMultiplier()
	cp.PriceMultiplier = nil
	if multiplier == 1 {
		return cp
	}
	scale := func(fields ...**float64) {
		for _, field := range fields {
			if *field != nil {
				value := **field * multiplier
				*field = &value
			}
		}
	}
	scale(&cp.InputPrice, &cp.OutputPrice, &cp.CacheWritePrice, &cp.CacheWrite1hPrice,
		&cp.CacheWrite12hPrice, &cp.CacheReadPrice, &cp.ImageInputPrice, &cp.ImageOutputPrice, &cp.PerRequestPrice)
	for i := range cp.Intervals {
		iv := &cp.Intervals[i]
		scale(&iv.InputPrice, &iv.OutputPrice, &iv.CacheWritePrice, &iv.CacheWrite1hPrice,
			&iv.CacheWrite12hPrice, &iv.CacheReadPrice, &iv.PerRequestPrice)
	}
	return cp
}

// scaleModelPrices includes catalog prices inherited by partially filled cards.
// The caller owns the pricing copy, including a replacement for the 12h pointer.
func scaleModelPrices(pricing *ModelPricing, multiplier float64) {
	if pricing == nil || multiplier == 1 {
		return
	}
	pricing.InputPricePerToken *= multiplier
	pricing.InputPricePerTokenPriority *= multiplier
	pricing.OutputPricePerToken *= multiplier
	pricing.OutputPricePerTokenPriority *= multiplier
	pricing.CacheCreationPricePerToken *= multiplier
	pricing.CacheCreationPricePerTokenPriority *= multiplier
	pricing.CacheReadPricePerToken *= multiplier
	pricing.CacheReadPricePerTokenPriority *= multiplier
	pricing.CacheCreation5mPrice *= multiplier
	pricing.CacheCreation1hPrice *= multiplier
	pricing.ImageInputPricePerToken *= multiplier
	pricing.ImageCacheReadPricePerToken *= multiplier
	pricing.ImageOutputPricePerToken *= multiplier
	if pricing.CacheCreation12hPricePerToken != nil {
		value := *pricing.CacheCreation12hPricePerToken * multiplier
		pricing.CacheCreation12hPricePerToken = &value
	}
}
