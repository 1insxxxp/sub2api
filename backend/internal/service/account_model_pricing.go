package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/lib/pq"
)

type AccountModelPricingDraft struct {
	AccountID            int64                           `json:"account_id,omitempty"`
	Platform             string                          `json:"platform"`
	ModelMapping         map[string]string               `json:"model_mapping"`
	GroupIDs             *[]int64                        `json:"group_ids"`
	SkipDefaultGroupBind bool                            `json:"skip_default_group_bind,omitempty"`
	Assignments          []AccountModelPricingAssignment `json:"assignments,omitempty"`
}

type AccountModelPricingAssignment struct {
	GroupID   int64 `json:"group_id"`
	ChannelID int64 `json:"channel_id"`
}

type AccountModelPricingModel struct {
	Model           string               `json:"model"`
	Platform        string               `json:"platform"`
	DefaultPricing  *ChannelModelPricing `json:"default_pricing"`
	HasChannelPrice bool                 `json:"has_channel_price"`
	GroupOverride   bool                 `json:"group_override"`
}

type AccountModelPricingTarget struct {
	ChannelID          int64                      `json:"channel_id"`
	ChannelName        string                     `json:"channel_name"`
	Revision           string                     `json:"revision"`
	GroupIDs           []int64                    `json:"group_ids"`
	GroupNames         []string                   `json:"group_names"`
	Models             []AccountModelPricingModel `json:"models"`
	UnassignedGroupIDs []int64                    `json:"unassigned_group_ids"`
}

type AccountModelPricingPreview struct {
	Targets           []AccountModelPricingTarget        `json:"targets"`
	NeedsAccountGroup bool                               `json:"needs_account_group"`
	Channels          []AccountModelPricingChannelOption `json:"channels"`
	RequiresCheck     bool                               `json:"-"`
}

func (p *AccountModelPricingPreview) needsPricing() bool {
	if p.NeedsAccountGroup {
		return true
	}
	for _, target := range p.Targets {
		if len(target.UnassignedGroupIDs) > 0 {
			return true
		}
		for _, model := range target.Models {
			if !model.HasChannelPrice {
				return true
			}
		}
	}
	return false
}

type AccountModelPricingChannelOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type AccountModelPricingChange struct {
	ChannelID      int64                 `json:"channel_id"`
	NewChannelName string                `json:"new_channel_name,omitempty"`
	Revision       string                `json:"revision"`
	GroupIDs       []int64               `json:"group_ids"`
	Pricing        []ChannelModelPricing `json:"pricing"`
}

type AccountModelPricingAdminService interface {
	PreviewAccountModelPricing(context.Context, AccountModelPricingDraft) (*AccountModelPricingPreview, error)
}

func accountPricingMapping(credentials map[string]any) map[string]string {
	if credentials == nil {
		return nil
	}
	value, exists := credentials["model_mapping"]
	if !exists {
		return nil
	}
	result := map[string]string{}
	data, _ := json.Marshal(value)
	_ = json.Unmarshal(data, &result)
	return result
}

func accountPricingChangedModels(old, next map[string]string, newGroup bool) []string {
	var models []string
	for model, target := range next {
		if strings.Contains(model, "*") || strings.TrimSpace(model) == "" {
			continue
		}
		if previous, exists := old[model]; newGroup || !exists || previous != target {
			models = append(models, model)
		}
	}
	sort.Strings(models)
	return models
}

func accountPricingRevision(channel *Channel) string {
	data, _ := json.Marshal(channel)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

// Use the production mapping and normalized pricing lookup without consulting group prices.
func accountPricingChannelModel(ctx context.Context, channel *Channel, group *Group, model string, mapping map[string]string, billing *BillingService) (string, bool) {
	name, _, covered := accountPricingChannelLookup(ctx, channel, group, mapping, billing)(model)
	return name, covered
}

func accountPricingChannelLookup(ctx context.Context, channel *Channel, group *Group, mapping map[string]string, billing *BillingService) func(string) (string, *ChannelModelPricing, bool) {
	channels := &ChannelService{}
	channels.cache.Store(populateChannelCache([]Channel{*channel}, map[int64]string{group.ID: group.Platform}))
	decoded := make(map[string]any, len(mapping))
	for key, value := range mapping {
		decoded[key] = value
	}
	account := &Account{Credentials: map[string]any{"model_mapping": decoded}}
	resolver := NewModelPricingResolver(channels, billing)
	return func(model string) (string, *ChannelModelPricing, bool) {
		routing := channels.ResolveChannelMapping(ctx, group.ID, model)
		billingModel := billingModelForRestriction(routing.BillingModelSource, model, routing.MappedModel)
		if routing.BillingModelSource == BillingModelSourceUpstream {
			billingModel = account.GetMappedModel(routing.MappedModel)
		}
		price := resolver.lookupChannelPricingNormalized(ctx, group.ID, billingModel)
		if price == nil {
			return billingModel, nil, false
		}
		if (price.BillingMode == "" || price.BillingMode == BillingModeToken) && (price.InputPrice == nil || price.OutputPrice == nil) {
			return billingModel, price, false
		}
		resolved := resolver.Resolve(ctx, PricingInput{Model: billingModel, GroupID: &group.ID})
		return billingModel, price, evaluateEffectiveResolvedPricing(resolved).usable
	}
}

func (s *adminServiceImpl) PreviewAccountModelPricing(ctx context.Context, draft AccountModelPricingDraft) (*AccountModelPricingPreview, error) {
	result := &AccountModelPricingPreview{Targets: []AccountModelPricingTarget{}}
	if s.pricingChannels == nil {
		return result, nil
	}
	oldMapping := map[string]string{}
	oldGroups := map[int64]bool{}
	if draft.AccountID != 0 {
		account, err := s.accountRepo.GetByID(ctx, draft.AccountID)
		if err != nil {
			return nil, err
		}
		draft.Platform = account.Platform
		oldMapping = accountPricingMapping(account.Credentials)
		for _, id := range account.GroupIDs {
			oldGroups[id] = true
		}
		if draft.GroupIDs == nil {
			draft.GroupIDs = &account.GroupIDs
		}
		if draft.ModelMapping == nil {
			draft.ModelMapping = oldMapping
		}
	}
	if len(draft.ModelMapping) == 0 {
		return result, nil
	}
	groups := []int64{}
	if draft.GroupIDs != nil {
		groups = *draft.GroupIDs
	}
	if len(groups) == 0 && draft.AccountID == 0 && !draft.SkipDefaultGroupBind {
		active, err := s.groupRepo.ListActiveByPlatform(ctx, draft.Platform)
		if err != nil {
			return nil, err
		}
		for _, group := range active {
			if group.Name == draft.Platform+"-default" {
				groups = []int64{group.ID}
				break
			}
		}
	}
	if len(groups) == 0 {
		result.NeedsAccountGroup = len(accountPricingChangedModels(oldMapping, draft.ModelMapping, false)) > 0
		return result, nil
	}
	indexes := map[int64]int{}
	seenGroups := map[int64]bool{}
	for _, groupID := range groups {
		if seenGroups[groupID] {
			continue
		}
		seenGroups[groupID] = true
		models := accountPricingChangedModels(oldMapping, draft.ModelMapping, !oldGroups[groupID])
		if len(models) == 0 {
			continue
		}
		result.RequiresCheck = true
		group, err := s.groupRepo.GetByID(ctx, groupID)
		if err != nil {
			return nil, err
		}
		if group == nil {
			return nil, infraerrors.BadRequest("INVALID_GROUP", "Account group does not exist")
		}
		channelID, err := s.pricingChannels.GetChannelIDByGroupID(ctx, groupID)
		if err != nil {
			return nil, err
		}
		unassigned := channelID == 0
		for _, assignment := range draft.Assignments {
			if assignment.GroupID != groupID {
				continue
			}
			if channelID != 0 && channelID != assignment.ChannelID {
				return nil, infraerrors.Conflict("ACCOUNT_PRICING_CHANGED", "Group channel changed; refresh pricing")
			}
			channelID = assignment.ChannelID
		}
		channel := &Channel{GroupIDs: []int64{groupID}, Status: StatusActive, BillingModelSource: BillingModelSourceChannelMapped}
		if channelID != 0 {
			channel, err = s.pricingChannels.GetByID(ctx, channelID)
			if err != nil {
				return nil, err
			}
		}
		revision := accountPricingRevision(channel)
		// Include proposed associations only in the isolated lookup cache.
		channel = channel.Clone()
		if unassigned {
			channel.GroupIDs = append(channel.GroupIDs, groupID)
		}
		options := []AccountModelPricingModel{}
		pricingPlatform := group.Platform
		lookupCtx := ctx
		if group.Platform == PlatformComposite {
			if !isConcreteRequestPlatform(draft.Platform) {
				return nil, infraerrors.BadRequest("INVALID_ACCOUNT_PLATFORM", "A concrete account platform is required for composite group pricing")
			}
			pricingPlatform = draft.Platform
			lookupCtx = WithResolvedTargetPlatform(ctx, pricingPlatform)
		}
		lookup := accountPricingChannelLookup(lookupCtx, channel, group, draft.ModelMapping, s.billingService)
		for _, requested := range models {
			model, price, covered := lookup(requested)
			covered = covered && channel.IsActive()
			defaults := s.accountPricingDefault(model, pricingPlatform)
			if covered {
				defaults = price
			}
			options = append(options, AccountModelPricingModel{Model: model, Platform: pricingPlatform, DefaultPricing: defaults, HasChannelPrice: covered, GroupOverride: matchGroupModelPricing(group, requested) != nil || matchGroupModelPricing(group, model) != nil})
		}
		// An unassigned group needs its own destination selection.
		key := channelID
		if key == 0 {
			key = -groupID
		}
		index, exists := indexes[key]
		if !exists {
			index = len(result.Targets)
			indexes[key] = index
			result.Targets = append(result.Targets, AccountModelPricingTarget{ChannelID: channelID, ChannelName: channel.Name, Revision: revision, GroupIDs: []int64{}, GroupNames: []string{}, Models: []AccountModelPricingModel{}, UnassignedGroupIDs: []int64{}})
		}
		target := &result.Targets[index]
		target.GroupIDs = append(target.GroupIDs, groupID)
		target.GroupNames = append(target.GroupNames, group.Name)
		if unassigned {
			target.UnassignedGroupIDs = append(target.UnassignedGroupIDs, groupID)
		}
		for _, entry := range options {
			duplicate := false
			for index, existing := range target.Models {
				if existing.Model == entry.Model && existing.Platform == entry.Platform {
					target.Models[index].GroupOverride = existing.GroupOverride || entry.GroupOverride
					duplicate = true
					break
				}
			}
			if !duplicate {
				target.Models = append(target.Models, entry)
			}
		}
	}
	for _, target := range result.Targets {
		if len(target.UnassignedGroupIDs) == 0 {
			continue
		}
		channels, err := s.pricingChannels.ListAll(ctx)
		if err != nil {
			return nil, err
		}
		result.Channels = []AccountModelPricingChannelOption{}
		for _, channel := range channels {
			if channel.IsActive() {
				result.Channels = append(result.Channels, AccountModelPricingChannelOption{ID: channel.ID, Name: channel.Name})
			}
		}
		break
	}
	return result, nil
}

func (s *adminServiceImpl) accountPricingDefault(model, platform string) *ChannelModelPricing {
	if s.billingService == nil {
		return nil
	}
	price, err := s.billingService.GetModelPricing(model)
	if err != nil {
		return nil
	}
	input, output, write, read := price.InputPricePerToken, price.OutputPricePerToken, price.CacheCreationPricePerToken, price.CacheReadPricePerToken
	multiplier := 1.0
	result := &ChannelModelPricing{Platform: platform, Models: []string{model}, BillingMode: BillingModeToken, PriceMultiplier: &multiplier, InputPrice: &input, OutputPrice: &output, CacheWritePrice: &write, CacheReadPrice: &read}
	if price.SupportsCacheBreakdown {
		five, hour := price.CacheCreation5mPrice, price.CacheCreation1hPrice
		result.CacheWritePrice, result.CacheWrite1hPrice = &five, &hour
	}
	return result
}

type accountPricingWriteContextKey struct{}

func accountPricingWriteInProgress(ctx context.Context) bool {
	return ctx.Value(accountPricingWriteContextKey{}) == true
}

func (s *adminServiceImpl) saveAccountModelPricing(ctx context.Context, draft AccountModelPricingDraft, changes []AccountModelPricingChange, save func(context.Context) (*Account, error)) (*Account, error) {
	if len(changes) > 0 && adminaccess.RestrictedFromContext(ctx) != nil {
		return nil, infraerrors.Forbidden("FULL_ADMIN_REQUIRED", "Only full administrators can configure channel pricing")
	}
	initial, err := s.PreviewAccountModelPricing(ctx, draft)
	if err != nil {
		return nil, err
	}
	if len(initial.Targets) == 0 && !initial.NeedsAccountGroup && (!initial.RequiresCheck || dbent.TxFromContext(ctx) != nil) {
		return save(context.WithValue(ctx, accountPricingWriteContextKey{}, true))
	}
	if draft.AccountID == 0 && !draft.SkipDefaultGroupBind && (draft.GroupIDs == nil || len(*draft.GroupIDs) == 0) {
		groups, e := s.groupRepo.ListActiveByPlatform(ctx, draft.Platform)
		if e != nil {
			return nil, e
		}
		for _, group := range groups {
			if group.Name == draft.Platform+"-default" {
				ids := []int64{group.ID}
				draft.GroupIDs = &ids
				break
			}
		}
	}
	for _, change := range changes {
		for _, groupID := range change.GroupIDs {
			draft.Assignments = append(draft.Assignments, AccountModelPricingAssignment{GroupID: groupID, ChannelID: change.ChannelID})
		}
	}
	if s.entClient == nil {
		return nil, infraerrors.ServiceUnavailable("PRICING_TRANSACTION_UNAVAILABLE", "Account pricing transaction is unavailable")
	}
	if dbent.TxFromContext(ctx) != nil {
		return nil, infraerrors.Forbidden("FULL_ADMIN_REQUIRED", "Use full administrator account management to configure model pricing")
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	ctx = dbent.NewTxContext(ctx, tx)
	if draft.AccountID != 0 {
		if _, err = tx.Client().ExecContext(ctx, "SELECT id FROM accounts WHERE id=$1 AND deleted_at IS NULL FOR UPDATE", draft.AccountID); err != nil {
			return nil, err
		}
		account, readErr := s.accountRepo.GetByID(ctx, draft.AccountID)
		if readErr != nil {
			return nil, readErr
		}
		draft.Platform = account.Platform
		if draft.ModelMapping == nil {
			draft.ModelMapping = accountPricingMapping(account.Credentials)
		}
		if draft.GroupIDs == nil {
			draft.GroupIDs = &account.GroupIDs
		}
	}
	if draft.GroupIDs != nil {
		if _, err = tx.Client().ExecContext(ctx, "SELECT id FROM groups WHERE id=ANY($1) ORDER BY id FOR UPDATE", pq.Array(*draft.GroupIDs)); err != nil {
			return nil, err
		}
	}
	channelIDs := []int64{}
	if draft.GroupIDs != nil {
		for _, groupID := range *draft.GroupIDs {
			id, e := s.pricingChannels.GetChannelIDByGroupID(ctx, groupID)
			if e != nil {
				return nil, e
			}
			if id > 0 {
				channelIDs = append(channelIDs, id)
			}
		}
	}
	for _, change := range changes {
		if change.ChannelID > 0 {
			channelIDs = append(channelIDs, change.ChannelID)
		}
	}
	if len(channelIDs) > 0 {
		if _, err = tx.Client().ExecContext(ctx, "SELECT id FROM channels WHERE id=ANY($1) ORDER BY id FOR UPDATE", pq.Array(channelIDs)); err != nil {
			return nil, err
		}
	}
	preview, err := s.PreviewAccountModelPricing(ctx, draft)
	if err != nil {
		return nil, err
	}
	if preview.NeedsAccountGroup {
		return nil, infraerrors.BadRequest("ACCOUNT_MODEL_PRICING_REQUIRED", "Select an account group before pricing new models")
	}
	if preview.needsPricing() && len(changes) == 0 {
		return nil, infraerrors.BadRequest("ACCOUNT_MODEL_PRICING_REQUIRED", "New account models require channel pricing")
	}
	// A repeated update may already be covered by the first successful save.
	if len(preview.Targets) == 0 {
		changes = nil
	}
	for _, change := range changes {
		if err = s.applyAccountModelPricing(ctx, preview, change); err != nil {
			return nil, err
		}
	}
	draft.Assignments = nil
	remaining, err := s.PreviewAccountModelPricing(ctx, draft)
	if err != nil {
		return nil, err
	}
	if remaining.needsPricing() {
		return nil, infraerrors.BadRequest("ACCOUNT_MODEL_PRICING_REQUIRED", "Complete channel pricing for every associated group")
	}
	saveCtx := context.WithValue(ctx, accountPricingWriteContextKey{}, true)
	if draft.Platform == PlatformOllamaCloud {
		saveCtx, err = s.accountPricingOllamaContext(saveCtx, draft)
		if err != nil {
			return nil, err
		}
	}
	result, err := save(saveCtx)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	cleanCtx := dbent.NewTxContext(ctx, nil)
	if repo, ok := s.accountRepo.(interface {
		ScopedAdminCommitted(context.Context, int64, bool)
	}); ok {
		repo.ScopedAdminCommitted(cleanCtx, result.ID, false)
	}
	if len(changes) > 0 {
		if s.channelCacheInvalidator != nil {
			s.channelCacheInvalidator.InvalidateCache()
		}
		if channels, ok := s.channelCacheInvalidator.(*ChannelService); ok && draft.GroupIDs != nil {
			channels.invalidateAuthCacheForGroups(cleanCtx, *draft.GroupIDs)
		}
	}
	return result, nil
}

func (s *adminServiceImpl) applyAccountModelPricing(ctx context.Context, preview *AccountModelPricingPreview, change AccountModelPricingChange) error {
	allowed := map[string]bool{}
	var target *AccountModelPricingTarget
	for i := range preview.Targets {
		candidate := &preview.Targets[i]
		if candidate.ChannelID == change.ChannelID && equalAccountPricingGroups(candidate.GroupIDs, change.GroupIDs) {
			target = candidate
			break
		}
	}
	if target == nil {
		return infraerrors.Conflict("ACCOUNT_PRICING_CHANGED", "Pricing requirements changed; refresh the pricing dialog")
	}
	for _, model := range target.Models {
		allowed[model.Platform+"\x00"+model.Model] = true
	}
	if len(change.Pricing) == 0 {
		for _, model := range target.Models {
			if !model.HasChannelPrice {
				return infraerrors.BadRequest("ACCOUNT_MODEL_PRICING_REQUIRED", "Model pricing is required")
			}
		}
	}
	if err := validatePricingEntries(change.Pricing); err != nil {
		return err
	}
	if err := validatePricingBillingMode(change.Pricing); err != nil {
		return err
	}
	if err := validatePricingTimePricing(change.Pricing); err != nil {
		return err
	}
	for _, price := range change.Pricing {
		if len(price.Models) != 1 || !allowed[price.Platform+"\x00"+price.Models[0]] {
			return infraerrors.BadRequest("INVALID_PRICING_TARGET", "Only new or changed account model prices may be configured")
		}
		if err := checkPricesNotNegative(price); err != nil {
			return err
		}
		if (price.BillingMode == "" || price.BillingMode == BillingModeToken) && (price.InputPrice == nil || price.OutputPrice == nil) {
			return infraerrors.BadRequest("INCOMPLETE_MODEL_PRICE", "Input and output prices are required; enter zero explicitly for a free model")
		}
	}
	var channel *Channel
	var err error
	if change.ChannelID == 0 {
		if target.ChannelID != 0 || strings.TrimSpace(change.NewChannelName) == "" {
			return infraerrors.BadRequest("CHANNEL_REQUIRED", "Choose or name a channel pricing group")
		}
		channel = &Channel{Name: strings.TrimSpace(change.NewChannelName), Status: StatusActive, GroupIDs: target.GroupIDs, BillingModelSource: BillingModelSourceChannelMapped}
		if err = s.pricingChannels.Create(ctx, channel); err != nil {
			return err
		}
	} else {
		channel, err = s.pricingChannels.GetByID(ctx, change.ChannelID)
		if err != nil {
			return err
		}
		if !channel.IsActive() {
			return infraerrors.BadRequest("INACTIVE_PRICING_CHANNEL", "The selected pricing channel is inactive")
		}
		if change.Revision != accountPricingRevision(channel) {
			return infraerrors.Conflict("ACCOUNT_PRICING_CHANGED", "Channel pricing changed; refresh the pricing dialog")
		}
		if target.ChannelID != 0 && target.Revision != change.Revision {
			return infraerrors.Conflict("ACCOUNT_PRICING_CHANGED", "Channel pricing changed; refresh the pricing dialog")
		}
		if len(target.UnassignedGroupIDs) > 0 {
			channel.GroupIDs = append(channel.GroupIDs, target.UnassignedGroupIDs...)
			if err = s.pricingChannels.SetGroupIDs(ctx, channel.ID, channel.GroupIDs); err != nil {
				return err
			}
		}
	}
	for _, price := range change.Pricing {
		price.ID = 0
		price.ChannelID = channel.ID
		modelKey := normalizeChannelPricingModelName(price.Models[0])
		for index, existing := range channel.ModelPricing {
			if existing.Platform == price.Platform {
				for _, model := range existing.Models {
					if normalizeChannelPricingModelName(model) == modelKey {
						// Split shared entries to preserve the other model prices.
						names := []string{}
						for _, name := range existing.Models {
							if normalizeChannelPricingModelName(name) != modelKey {
								names = append(names, name)
							}
						}
						if len(names) == 0 {
							if err = s.pricingChannels.DeleteModelPricing(ctx, existing.ID); err != nil {
								return err
							}
							channel.ModelPricing[index].Models = nil
						} else {
							existing.Models = names
							if err = s.pricingChannels.UpdateModelPricing(ctx, &existing); err != nil {
								return err
							}
							channel.ModelPricing[index] = existing
						}
					}
				}
			}
		}
		if err = s.pricingChannels.CreateModelPricing(ctx, &price); err != nil {
			return err
		}
		channel.ModelPricing = append(channel.ModelPricing, price)
	}
	return nil
}

func equalAccountPricingGroups(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	found := map[int64]bool{}
	for _, id := range a {
		if found[id] {
			return false
		}
		found[id] = true
	}
	for _, id := range b {
		if !found[id] {
			return false
		}
		delete(found, id)
	}
	return true
}
