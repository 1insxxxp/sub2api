package service

import (
	"context"
	"errors"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"

	"github.com/stretchr/testify/require"
)

type accountPricingChannelsStub struct {
	ChannelRepository
	channels map[int64]*Channel
	bindings map[int64]int64
	txWrites *[]bool
}

func (r accountPricingChannelsStub) Create(_ context.Context, channel *Channel) error {
	channel.ID = 10
	r.channels[channel.ID] = channel.Clone()
	for _, groupID := range channel.GroupIDs {
		r.bindings[groupID] = channel.ID
	}
	return nil
}

func (r accountPricingChannelsStub) CreateModelPricing(ctx context.Context, price *ChannelModelPricing) error {
	if r.txWrites != nil {
		*r.txWrites = append(*r.txWrites, dbent.TxFromContext(ctx) != nil)
	}
	price.ID = int64(len(r.channels[price.ChannelID].ModelPricing) + 100)
	r.channels[price.ChannelID].ModelPricing = append(r.channels[price.ChannelID].ModelPricing, *price)
	return nil
}
func (r accountPricingChannelsStub) UpdateModelPricing(_ context.Context, price *ChannelModelPricing) error {
	for i := range r.channels[price.ChannelID].ModelPricing {
		if r.channels[price.ChannelID].ModelPricing[i].ID == price.ID {
			r.channels[price.ChannelID].ModelPricing[i] = *price
			return nil
		}
	}
	return ErrChannelNotFound
}
func (r accountPricingChannelsStub) DeleteModelPricing(_ context.Context, id int64) error {
	for _, channel := range r.channels {
		for i, price := range channel.ModelPricing {
			if price.ID == id {
				channel.ModelPricing = append(channel.ModelPricing[:i], channel.ModelPricing[i+1:]...)
				return nil
			}
		}
	}
	return ErrChannelNotFound
}

func (r accountPricingChannelsStub) GetByID(_ context.Context, id int64) (*Channel, error) {
	return r.channels[id].Clone(), nil
}
func (r accountPricingChannelsStub) GetChannelIDByGroupID(_ context.Context, id int64) (int64, error) {
	return r.bindings[id], nil
}
func (r accountPricingChannelsStub) ListAll(context.Context) ([]Channel, error) {
	result := []Channel{}
	for _, ch := range r.channels {
		result = append(result, *ch.Clone())
	}
	return result, nil
}

type accountPricingGroupsStub struct {
	AdminGroupRepository
	groups map[int64]*Group
}

func (r accountPricingGroupsStub) GetByID(_ context.Context, id int64) (*Group, error) {
	return r.groups[id], nil
}
func (r accountPricingGroupsStub) ListActiveByPlatform(_ context.Context, platform string) ([]Group, error) {
	result := []Group{}
	for _, group := range r.groups {
		if group.Platform == platform {
			result = append(result, *group)
		}
	}
	return result, nil
}

type accountPricingAccountsStub struct {
	AccountRepository
	account *Account
}

func (r accountPricingAccountsStub) GetByID(context.Context, int64) (*Account, error) {
	return r.account, nil
}

func TestAccountPricingModelChanges(t *testing.T) {
	old := map[string]string{"public": "old", "unchanged": "same"}
	next := map[string]string{"public": "new", "unchanged": "same", "added": "added"}
	require.Equal(t, []string{"added", "public"}, accountPricingChangedModels(old, next, false))
	require.Equal(t, []string{"added", "public", "unchanged"}, accountPricingChangedModels(old, next, true))
	require.Empty(t, accountPricingChangedModels(old, old, false))
}

func TestAccountPricingChannelRequiredDespiteDefaultAndGroupPrice(t *testing.T) {
	groups := []int64{1, 2}
	svc := &adminServiceImpl{
		pricingChannels: accountPricingChannelsStub{channels: map[int64]*Channel{10: {ID: 10, Name: "shared", Status: StatusActive, GroupIDs: groups}}, bindings: map[int64]int64{1: 10, 2: 10}},
		groupRepo: accountPricingGroupsStub{groups: map[int64]*Group{
			1: {ID: 1, Name: "a", Platform: PlatformGemini, ModelPricing: []ChannelModelPricing{{Models: []string{"gemini-2.5-pro"}, InputPrice: coveragePrice(0)}}},
			2: {ID: 2, Name: "b", Platform: PlatformGemini},
		}},
		billingService: NewBillingService(nil, nil),
	}
	preview, err := svc.PreviewAccountModelPricing(context.Background(), AccountModelPricingDraft{Platform: PlatformGemini, ModelMapping: map[string]string{"gemini-2.5-pro": "gemini-2.5-pro"}, GroupIDs: &groups})
	require.NoError(t, err)
	require.Len(t, preview.Targets, 1)
	require.Equal(t, groups, preview.Targets[0].GroupIDs)
	require.Len(t, preview.Targets[0].Models, 1)
	require.Equal(t, "gemini-2.5-pro", preview.Targets[0].Models[0].Model)
}

func TestAccountPricingUsesChannelBillingNamesAndWildcards(t *testing.T) {
	channel := &Channel{ID: 10, Status: StatusActive, BillingModelSource: BillingModelSourceUpstream, GroupIDs: []int64{1}, ModelPricing: []ChannelModelPricing{{Platform: PlatformGemini, Models: []string{"real-*"}, BillingMode: BillingModeToken, InputPrice: coveragePrice(0), OutputPrice: coveragePrice(0)}}}
	group := &Group{ID: 1, Platform: PlatformGemini}
	model, priced := accountPricingChannelModel(context.Background(), channel, group, "public", map[string]string{"public": "real-model"}, nil)
	require.Equal(t, "real-model", model)
	require.True(t, priced, "explicit free prices and matching wildcards are configured prices")
	channel.ModelPricing[0].Models = []string{"unrelated"}
	_, priced = accountPricingChannelModel(context.Background(), channel, group, "public", map[string]string{"public": "real-model"}, nil)
	require.False(t, priced)
}

func TestAccountPricingPreviewShowsInheritedPricesForNewModels(t *testing.T) {
	ids := []int64{1}
	channel := &Channel{ID: 10, Name: "pricing", Status: StatusActive, BillingModelSource: BillingModelSourceChannelMapped, GroupIDs: ids, ModelPricing: []ChannelModelPricing{
		{Platform: PlatformOpenAI, Models: []string{"gpt-5.6-sol"}, InputPrice: coveragePrice(0.000005), OutputPrice: coveragePrice(0.000030)},
		{Platform: PlatformOpenAI, Models: []string{"gpt-6.2-sol"}, InputPrice: coveragePrice(0.000002), OutputPrice: coveragePrice(0.000010)},
	}}
	svc := &adminServiceImpl{
		pricingChannels: accountPricingChannelsStub{channels: map[int64]*Channel{10: channel}, bindings: map[int64]int64{1: 10}},
		groupRepo:       accountPricingGroupsStub{groups: map[int64]*Group{1: {ID: 1, Platform: PlatformOpenAI}}},
	}
	preview, err := svc.PreviewAccountModelPricing(context.Background(), AccountModelPricingDraft{Platform: PlatformOpenAI, GroupIDs: &ids, ModelMapping: map[string]string{
		"aaa/gpt-5.6-sol": "gpt-5.6-sol", "bbb/gpt-6.2-sol": "gpt-6.2-sol",
	}})
	require.NoError(t, err)
	require.Len(t, preview.Targets, 1, "inherited prices still need administrator confirmation")
	require.Len(t, preview.Targets[0].Models, 2)
	for i, name := range []string{"aaa/gpt-5.6-sol", "bbb/gpt-6.2-sol"} {
		model := preview.Targets[0].Models[i]
		require.Equal(t, name, model.Model)
		require.NotNil(t, model.DefaultPricing)
		require.Equal(t, channel.ModelPricing[i].InputPrice, model.DefaultPricing.InputPrice)
		require.Equal(t, channel.ModelPricing[i].OutputPrice, model.DefaultPricing.OutputPrice)
	}
}

func TestAccountPricingConfirmOrOverrideInheritedPrice(t *testing.T) {
	for _, custom := range []bool{false, true} {
		t.Run(map[bool]string{false: "keep default", true: "custom alias price"}[custom], func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() { _ = db.Close() }()
			client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
			ids := []int64{1}
			base := ChannelModelPricing{ID: 20, Platform: PlatformOpenAI, Models: []string{"gpt-5.6-sol"}, InputPrice: coveragePrice(0.000005), OutputPrice: coveragePrice(0.000030)}
			channel := &Channel{ID: 10, Status: StatusActive, BillingModelSource: BillingModelSourceChannelMapped, GroupIDs: ids, ModelPricing: []ChannelModelPricing{base}}
			writes := []bool{}
			svc := &adminServiceImpl{entClient: client, pricingChannels: accountPricingChannelsStub{channels: map[int64]*Channel{10: channel}, bindings: map[int64]int64{1: 10}, txWrites: &writes}, groupRepo: accountPricingGroupsStub{groups: map[int64]*Group{1: {ID: 1, Platform: PlatformOpenAI}}}}
			mock.ExpectBegin()
			mock.ExpectExec("SELECT id FROM groups").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec("SELECT id FROM channels").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectCommit()
			changes := []AccountModelPricingChange{{ChannelID: 10, GroupIDs: ids, Revision: accountPricingRevision(channel)}}
			if custom {
				changes = []AccountModelPricingChange{{ChannelID: 10, GroupIDs: ids, Revision: accountPricingRevision(channel), Pricing: []ChannelModelPricing{{Platform: PlatformOpenAI, Models: []string{"aaa/gpt-5.6-sol"}, InputPrice: coveragePrice(0.000007), OutputPrice: coveragePrice(0.000040)}}}}
			}
			saved := false
			_, err = svc.saveAccountModelPricing(context.Background(), AccountModelPricingDraft{Platform: PlatformOpenAI, GroupIDs: &ids, ModelMapping: map[string]string{"aaa/gpt-5.6-sol": "gpt-5.6-sol"}}, changes, func(context.Context) (*Account, error) {
				saved = true
				return &Account{ID: 42}, nil
			})
			require.NoError(t, err)
			require.True(t, saved)
			require.Equal(t, base, channel.ModelPricing[0], "confirming an alias must preserve the base model price")
			if custom {
				require.Equal(t, []bool{true}, writes)
				require.Len(t, channel.ModelPricing, 2)
				require.Equal(t, []string{"aaa/gpt-5.6-sol"}, channel.ModelPricing[1].Models)
				require.Equal(t, 0.000007, *channel.ModelPricing[1].InputPrice)
			} else {
				require.Empty(t, writes)
				require.Len(t, channel.ModelPricing, 1)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestAccountPricingRevisionChangesWithPrices(t *testing.T) {
	ch := &Channel{ID: 1, Status: StatusActive}
	before := accountPricingRevision(ch)
	ch.ModelPricing = []ChannelModelPricing{{Models: []string{"model"}, InputPrice: coveragePrice(1)}}
	require.NotEqual(t, before, accountPricingRevision(ch))
	require.Equal(t, accountPricingRevision(ch), accountPricingRevision(ch.Clone()))
}

func TestAccountPricingDefaultConfirmationRejectsChangedPrices(t *testing.T) {
	ids := []int64{1}
	channel := &Channel{ID: 10, Status: StatusActive, GroupIDs: ids, ModelPricing: []ChannelModelPricing{{Platform: PlatformOpenAI, Models: []string{"gpt-5.6-sol"}, InputPrice: coveragePrice(0.000005), OutputPrice: coveragePrice(0.000030)}}}
	svc := &adminServiceImpl{pricingChannels: accountPricingChannelsStub{channels: map[int64]*Channel{10: channel}, bindings: map[int64]int64{1: 10}}, groupRepo: accountPricingGroupsStub{groups: map[int64]*Group{1: {ID: 1, Platform: PlatformOpenAI}}}}
	preview, err := svc.PreviewAccountModelPricing(context.Background(), AccountModelPricingDraft{Platform: PlatformOpenAI, GroupIDs: &ids, ModelMapping: map[string]string{"aaa/gpt-5.6-sol": "gpt-5.6-sol"}})
	require.NoError(t, err)
	require.Len(t, preview.Targets, 1)
	channel.ModelPricing[0].InputPrice = coveragePrice(0.000007)
	err = svc.applyAccountModelPricing(context.Background(), preview, AccountModelPricingChange{ChannelID: 10, GroupIDs: ids, Revision: preview.Targets[0].Revision})
	require.ErrorContains(t, err, "Channel pricing changed")
	require.Len(t, channel.ModelPricing, 1)
}

func TestAccountPricingCustomPricePreservesOtherSharedModels(t *testing.T) {
	ids := []int64{1}
	channel := &Channel{ID: 10, Status: StatusActive, GroupIDs: ids, ModelPricing: []ChannelModelPricing{{ID: 20, ChannelID: 10, Platform: PlatformOpenAI, Models: []string{"gpt-5.6-sol", "other"}, InputPrice: coveragePrice(0.000005), OutputPrice: coveragePrice(0.000030)}}}
	svc := &adminServiceImpl{pricingChannels: accountPricingChannelsStub{channels: map[int64]*Channel{10: channel}, bindings: map[int64]int64{1: 10}}, groupRepo: accountPricingGroupsStub{groups: map[int64]*Group{1: {ID: 1, Platform: PlatformOpenAI}}}}
	preview, err := svc.PreviewAccountModelPricing(context.Background(), AccountModelPricingDraft{Platform: PlatformOpenAI, GroupIDs: &ids, ModelMapping: map[string]string{"GPT-5.6-SOL": "gpt-5.6-sol"}})
	require.NoError(t, err)
	require.Len(t, preview.Targets, 1)
	err = svc.applyAccountModelPricing(context.Background(), preview, AccountModelPricingChange{ChannelID: 10, GroupIDs: ids, Revision: preview.Targets[0].Revision, Pricing: []ChannelModelPricing{{Platform: PlatformOpenAI, Models: []string{"GPT-5.6-SOL"}, InputPrice: coveragePrice(0.000007), OutputPrice: coveragePrice(0.000040)}}})
	require.NoError(t, err)
	require.Len(t, channel.ModelPricing, 2)
	require.Equal(t, []string{"other"}, channel.ModelPricing[0].Models)
	require.Equal(t, 0.000005, *channel.ModelPricing[0].InputPrice)
	require.Equal(t, []string{"GPT-5.6-SOL"}, channel.ModelPricing[1].Models)
	require.Equal(t, 0.000007, *channel.ModelPricing[1].InputPrice)
}

func TestAccountPricingUnassignedDestinationRechecksModelMapping(t *testing.T) {
	ids := []int64{1}
	svc := &adminServiceImpl{
		pricingChannels: accountPricingChannelsStub{channels: map[int64]*Channel{10: {ID: 10, Name: "chosen", Status: StatusActive, BillingModelSource: BillingModelSourceUpstream}}, bindings: map[int64]int64{}},
		groupRepo:       accountPricingGroupsStub{groups: map[int64]*Group{1: {ID: 1, Name: "group", Platform: PlatformGemini}}},
	}
	draft := AccountModelPricingDraft{Platform: PlatformGemini, ModelMapping: map[string]string{"public": "real-model"}, GroupIDs: &ids}
	preview, err := svc.PreviewAccountModelPricing(context.Background(), draft)
	require.NoError(t, err)
	require.Len(t, preview.Targets, 1)
	require.Equal(t, "public", preview.Targets[0].Models[0].Model)
	require.Len(t, preview.Channels, 1)
	draft.Assignments = []AccountModelPricingAssignment{{GroupID: 1, ChannelID: 10}}
	preview, err = svc.PreviewAccountModelPricing(context.Background(), draft)
	require.NoError(t, err)
	require.Equal(t, "real-model", preview.Targets[0].Models[0].Model)
	require.Equal(t, []int64{1}, preview.Targets[0].UnassignedGroupIDs)
}

func TestAccountPricingHistoricalGapsDoNotBlockUnrelatedEdits(t *testing.T) {
	ids := []int64{1}
	svc := &adminServiceImpl{
		accountRepo:     accountPricingAccountsStub{account: &Account{ID: 2, Platform: PlatformGemini, GroupIDs: ids, Credentials: map[string]any{"model_mapping": map[string]string{"old": "old"}}}},
		pricingChannels: accountPricingChannelsStub{channels: map[int64]*Channel{10: {ID: 10, Status: StatusActive, GroupIDs: ids}}, bindings: map[int64]int64{1: 10}},
		groupRepo:       accountPricingGroupsStub{groups: map[int64]*Group{1: {ID: 1, Platform: PlatformGemini}}},
	}
	preview, err := svc.PreviewAccountModelPricing(context.Background(), AccountModelPricingDraft{AccountID: 2})
	require.NoError(t, err)
	require.Empty(t, preview.Targets)
	require.False(t, preview.RequiresCheck)
	preview, err = svc.PreviewAccountModelPricing(context.Background(), AccountModelPricingDraft{AccountID: 2, ModelMapping: map[string]string{"old": "old", "new": "new"}})
	require.NoError(t, err)
	require.Len(t, preview.Targets[0].Models, 1)
	require.Equal(t, "new", preview.Targets[0].Models[0].Model)
}

func TestAccountPricingDefaultGroupAndExplicitFreePrice(t *testing.T) {
	svc := &adminServiceImpl{
		pricingChannels: accountPricingChannelsStub{channels: map[int64]*Channel{10: {ID: 10, Status: StatusActive, GroupIDs: []int64{1}, ModelPricing: []ChannelModelPricing{{Platform: PlatformGemini, Models: []string{"free"}, InputPrice: coveragePrice(0), OutputPrice: coveragePrice(0)}}}}, bindings: map[int64]int64{1: 10}},
		groupRepo:       accountPricingGroupsStub{groups: map[int64]*Group{1: {ID: 1, Name: PlatformGemini + "-default", Platform: PlatformGemini}}},
	}
	draft := AccountModelPricingDraft{Platform: PlatformGemini, ModelMapping: map[string]string{"free": "free"}}
	preview, err := svc.PreviewAccountModelPricing(context.Background(), draft)
	require.NoError(t, err)
	require.Len(t, preview.Targets, 1)
	require.True(t, preview.Targets[0].Models[0].HasChannelPrice)
	require.False(t, preview.needsPricing())
	require.True(t, preview.RequiresCheck)
	draft.ModelMapping["new"] = "new"
	preview, err = svc.PreviewAccountModelPricing(context.Background(), draft)
	require.NoError(t, err)
	require.Equal(t, []int64{1}, preview.Targets[0].GroupIDs)
	require.Len(t, preview.Targets[0].Models, 2)
	require.Equal(t, "new", preview.Targets[0].Models[1].Model)
	draft.SkipDefaultGroupBind = true
	preview, err = svc.PreviewAccountModelPricing(context.Background(), draft)
	require.NoError(t, err)
	require.True(t, preview.NeedsAccountGroup)
}

func TestAccountPricingMissingOutputIsNotExplicitZero(t *testing.T) {
	channel := &Channel{ID: 10, Status: StatusActive, GroupIDs: []int64{1}, ModelPricing: []ChannelModelPricing{{Platform: PlatformGemini, Models: []string{"m"}, InputPrice: coveragePrice(0)}}}
	_, priced := accountPricingChannelModel(context.Background(), channel, &Group{ID: 1, Platform: PlatformGemini}, "m", nil, nil)
	require.False(t, priced)
	channel.ModelPricing[0].OutputPrice = coveragePrice(0)
	_, priced = accountPricingChannelModel(context.Background(), channel, &Group{ID: 1, Platform: PlatformGemini}, "m", nil, nil)
	require.True(t, priced)
}

type accountPricingInvalidator struct{ calls int }

func (i *accountPricingInvalidator) InvalidateCache() { i.calls++ }

func TestAccountPricingAccountAndPriceSaveShareTransaction(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{true: "rollback", false: "commit"}[fail], func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() { _ = db.Close() }()
			client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
			ids := []int64{1}
			channel := &Channel{ID: 10, Name: "pricing", Status: StatusActive, GroupIDs: ids}
			writes := []bool{}
			invalidator := &accountPricingInvalidator{}
			svc := &adminServiceImpl{entClient: client, pricingChannels: accountPricingChannelsStub{channels: map[int64]*Channel{10: channel}, bindings: map[int64]int64{1: 10}, txWrites: &writes}, groupRepo: accountPricingGroupsStub{groups: map[int64]*Group{1: {ID: 1, Platform: PlatformGemini}}}, channelCacheInvalidator: invalidator}
			mock.ExpectBegin()
			mock.ExpectExec("SELECT id FROM groups").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec("SELECT id FROM channels").WillReturnResult(sqlmock.NewResult(0, 1))
			if fail {
				mock.ExpectRollback()
			} else {
				mock.ExpectCommit()
			}
			effects := 0
			_, err = svc.saveAccountModelPricing(context.Background(), AccountModelPricingDraft{Platform: PlatformGemini, GroupIDs: &ids, ModelMapping: map[string]string{"m": "m"}}, []AccountModelPricingChange{{ChannelID: 10, Revision: accountPricingRevision(channel), GroupIDs: ids, Pricing: []ChannelModelPricing{{Platform: PlatformGemini, Models: []string{"m"}, InputPrice: coveragePrice(0), OutputPrice: coveragePrice(0)}}}}, func(ctx context.Context) (*Account, error) {
				require.NotNil(t, dbent.TxFromContext(ctx))
				require.Zero(t, invalidator.calls)
				AfterAccountCommit(ctx, func(context.Context) { effects++ })
				if fail {
					return nil, errors.New("account save failed")
				}
				return &Account{ID: 41}, nil
			})
			if fail {
				require.ErrorContains(t, err, "account save failed")
				require.Zero(t, effects)
				require.Zero(t, invalidator.calls)
			} else {
				require.NoError(t, err)
				require.Equal(t, 1, effects)
				require.Equal(t, 1, invalidator.calls)
			}
			require.Equal(t, []bool{true}, writes)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestAccountPricingRejectsConcurrentPriceChanges(t *testing.T) {
	channel := &Channel{ID: 10, Name: "before", Status: StatusActive, GroupIDs: []int64{1}}
	revision := accountPricingRevision(channel)
	channel.Name = "changed"
	svc := &adminServiceImpl{pricingChannels: accountPricingChannelsStub{channels: map[int64]*Channel{10: channel}}}
	err := svc.applyAccountModelPricing(context.Background(), &AccountModelPricingPreview{Targets: []AccountModelPricingTarget{{ChannelID: 10, Revision: revision, GroupIDs: []int64{1}, Models: []AccountModelPricingModel{{Platform: PlatformGemini, Model: "m"}}}}}, AccountModelPricingChange{ChannelID: 10, Revision: revision, GroupIDs: []int64{1}, Pricing: []ChannelModelPricing{{Platform: PlatformGemini, Models: []string{"m"}, InputPrice: coveragePrice(0), OutputPrice: coveragePrice(0)}}})
	require.Error(t, err)
	require.Empty(t, channel.ModelPricing)
}

func TestAccountPricingRepairsSharedIncompletePricesWithoutLosingOtherModels(t *testing.T) {
	ctx := context.Background()
	ids := []int64{1}
	channel := &Channel{ID: 10, Name: "pricing", Status: StatusActive, GroupIDs: ids, ModelPricing: []ChannelModelPricing{{ID: 4, ChannelID: 10, Platform: PlatformGemini, Models: []string{"a", "b", "keep"}, InputPrice: coveragePrice(1)}}}
	svc := &adminServiceImpl{pricingChannels: accountPricingChannelsStub{channels: map[int64]*Channel{10: channel}, bindings: map[int64]int64{1: 10}}, groupRepo: accountPricingGroupsStub{groups: map[int64]*Group{1: {ID: 1, Platform: PlatformGemini}}}}
	preview, err := svc.PreviewAccountModelPricing(ctx, AccountModelPricingDraft{Platform: PlatformGemini, GroupIDs: &ids, ModelMapping: map[string]string{"a": "a", "b": "b"}})
	require.NoError(t, err)
	prices := []ChannelModelPricing{}
	for _, name := range []string{"a", "b"} {
		prices = append(prices, ChannelModelPricing{Platform: PlatformGemini, Models: []string{name}, InputPrice: coveragePrice(0), OutputPrice: coveragePrice(0)})
	}
	err = svc.applyAccountModelPricing(ctx, preview, AccountModelPricingChange{ChannelID: 10, Revision: preview.Targets[0].Revision, GroupIDs: ids, Pricing: prices})
	require.NoError(t, err)
	require.Len(t, channel.ModelPricing, 3)
	require.Equal(t, []string{"keep"}, channel.ModelPricing[0].Models)
	require.Equal(t, 1.0, *channel.ModelPricing[0].InputPrice)
	for _, price := range channel.ModelPricing[1:] {
		require.NotNil(t, price.OutputPrice)
		require.Zero(t, *price.OutputPrice)
	}
}

func TestAccountPricingOllamaAcceptsProvedChannelPrice(t *testing.T) {
	ids := []int64{1}
	model := "custom-ollama-model-with-no-global-default"
	svc := &adminServiceImpl{billingService: NewBillingService(nil, nil), pricingChannels: accountPricingChannelsStub{channels: map[int64]*Channel{10: {ID: 10, Status: StatusActive, GroupIDs: ids, ModelPricing: []ChannelModelPricing{{Platform: PlatformOllamaCloud, Models: []string{model}, InputPrice: coveragePrice(0), OutputPrice: coveragePrice(0)}}}}, bindings: map[int64]int64{1: 10}}, groupRepo: accountPricingGroupsStub{groups: map[int64]*Group{1: {ID: 1, Platform: PlatformOllamaCloud}}}}
	ctx, err := svc.accountPricingOllamaContext(context.Background(), AccountModelPricingDraft{Platform: PlatformOllamaCloud, GroupIDs: &ids, ModelMapping: map[string]string{model: model}})
	require.NoError(t, err)
	account := &Account{Platform: PlatformOllamaCloud, Credentials: map[string]any{"model_mapping": map[string]any{model: model}}}
	require.Error(t, validateOllamaCloudAccountModelPricingGate(svc.billingService, account))
	require.NoError(t, validateOllamaCloudAccountModelPricingGate(svc.accountPricingLookup(ctx), account))
}

func TestAccountPricingNewChannelSaveForAccountPlatform(t *testing.T) {
	for _, groupPlatform := range []string{PlatformAnthropic, PlatformComposite} {
		t.Run(groupPlatform, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() { _ = db.Close() }()
			client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
			ids := []int64{1}
			channels := accountPricingChannelsStub{channels: map[int64]*Channel{}, bindings: map[int64]int64{}}
			svc := &adminServiceImpl{entClient: client, pricingChannels: channels, groupRepo: accountPricingGroupsStub{groups: map[int64]*Group{1: {ID: 1, Platform: groupPlatform}}}}
			draft := AccountModelPricingDraft{Platform: PlatformAnthropic, GroupIDs: &ids, ModelMapping: map[string]string{"claude-opus-4-6": "claude-opus-4-6", "claude-opus-5-5": "claude-opus-5-5"}}
			preview, err := svc.PreviewAccountModelPricing(context.Background(), draft)
			require.NoError(t, err)
			require.Len(t, preview.Targets, 1)
			prices := []ChannelModelPricing{}
			for _, model := range preview.Targets[0].Models {
				require.Equal(t, PlatformAnthropic, model.Platform)
				prices = append(prices, ChannelModelPricing{Platform: model.Platform, Models: []string{model.Model}, InputPrice: coveragePrice(1), OutputPrice: coveragePrice(2)})
			}
			mock.ExpectBegin()
			mock.ExpectExec("SELECT id FROM groups").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectCommit()
			_, err = svc.saveAccountModelPricing(context.Background(), draft, []AccountModelPricingChange{{NewChannelName: "new channel", GroupIDs: ids, Revision: preview.Targets[0].Revision, Pricing: prices}}, func(context.Context) (*Account, error) { return &Account{ID: 41}, nil })
			require.NoError(t, err)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestAccountPricingCompositeUsesAccountPlatformForLookup(t *testing.T) {
	ids := []int64{1}
	channel := &Channel{ID: 10, Status: StatusActive, GroupIDs: ids, ModelPricing: []ChannelModelPricing{
		{Platform: PlatformOpenAI, Models: []string{"shared-model"}, InputPrice: coveragePrice(3), OutputPrice: coveragePrice(4)},
	}}
	svc := &adminServiceImpl{
		pricingChannels: accountPricingChannelsStub{channels: map[int64]*Channel{10: channel}, bindings: map[int64]int64{1: 10}},
		groupRepo:       accountPricingGroupsStub{groups: map[int64]*Group{1: {ID: 1, Platform: PlatformComposite}}},
	}
	draft := AccountModelPricingDraft{Platform: PlatformAnthropic, GroupIDs: &ids, ModelMapping: map[string]string{"shared-model": "shared-model"}}
	preview, err := svc.PreviewAccountModelPricing(context.Background(), draft)
	require.NoError(t, err)
	require.Len(t, preview.Targets, 1)
	require.Equal(t, PlatformAnthropic, preview.Targets[0].Models[0].Platform)
	require.False(t, preview.Targets[0].Models[0].HasChannelPrice)

	channel.ModelPricing = append(channel.ModelPricing, ChannelModelPricing{Platform: PlatformAnthropic, Models: []string{"shared-model"}, InputPrice: coveragePrice(1), OutputPrice: coveragePrice(2)})
	preview, err = svc.PreviewAccountModelPricing(context.Background(), draft)
	require.NoError(t, err)
	require.True(t, preview.Targets[0].Models[0].HasChannelPrice)
	require.Equal(t, 1.0, *preview.Targets[0].Models[0].DefaultPricing.InputPrice)
}

func TestAccountPricingOllamaCompositeUsesOnlyOllamaPrice(t *testing.T) {
	ids := []int64{1}
	model := "custom-ollama-model-with-no-global-default"
	channel := &Channel{ID: 10, Status: StatusActive, GroupIDs: ids, ModelPricing: []ChannelModelPricing{{Platform: PlatformOpenAI, Models: []string{model}, InputPrice: coveragePrice(0), OutputPrice: coveragePrice(0)}}}
	svc := &adminServiceImpl{billingService: NewBillingService(nil, nil), pricingChannels: accountPricingChannelsStub{channels: map[int64]*Channel{10: channel}, bindings: map[int64]int64{1: 10}}, groupRepo: accountPricingGroupsStub{groups: map[int64]*Group{1: {ID: 1, Platform: PlatformComposite}}}}
	draft := AccountModelPricingDraft{Platform: PlatformOllamaCloud, GroupIDs: &ids, ModelMapping: map[string]string{model: model}}
	account := &Account{Platform: PlatformOllamaCloud, Credentials: map[string]any{"model_mapping": map[string]any{model: model}}}
	ctx, err := svc.accountPricingOllamaContext(context.Background(), draft)
	require.NoError(t, err)
	require.Error(t, validateOllamaCloudAccountModelPricingGate(svc.accountPricingLookup(ctx), account))
	channel.ModelPricing = append(channel.ModelPricing, ChannelModelPricing{Platform: PlatformOllamaCloud, Models: []string{model}, InputPrice: coveragePrice(0), OutputPrice: coveragePrice(0)})
	ctx, err = svc.accountPricingOllamaContext(context.Background(), draft)
	require.NoError(t, err)
	require.NoError(t, validateOllamaCloudAccountModelPricingGate(svc.accountPricingLookup(ctx), account))
}
