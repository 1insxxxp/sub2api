package service

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

func createRedeemRechargeSourceTestTable(t *testing.T, client *dbent.Client) {
	t.Helper()
	_, err := client.ExecContext(context.Background(), `CREATE TABLE IF NOT EXISTS balance_recharge_records (
		redeem_code_id BIGINT PRIMARY KEY, user_id BIGINT NOT NULL, amount NUMERIC NOT NULL,
		rebate_state TEXT NOT NULL, rebate_tier_aware BOOLEAN NULL, refunded_amount NUMERIC NOT NULL DEFAULT 0,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	require.NoError(t, err)
}

func requireResolvedRedeemRechargeSource(t *testing.T, client *dbent.Client, redeemID, userID int64, amount float64) {
	t.Helper()
	rows, err := client.QueryContext(context.Background(), `SELECT user_id, amount, rebate_state, refunded_amount
		FROM balance_recharge_records WHERE redeem_code_id = $1`, redeemID)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	require.True(t, rows.Next())
	var gotUserID int64
	var gotAmount, refundedAmount float64
	var state string
	require.NoError(t, rows.Scan(&gotUserID, &gotAmount, &state, &refundedAmount))
	require.Equal(t, userID, gotUserID)
	require.Equal(t, amount, gotAmount)
	require.Equal(t, BalanceRechargeRebateResolved, state)
	require.Zero(t, refundedAmount)
	require.False(t, rows.Next())
	require.NoError(t, rows.Err())
}

func requireNoRedeemRechargeSource(t *testing.T, client *dbent.Client, redeemID int64) {
	t.Helper()
	rows, err := client.QueryContext(context.Background(), "SELECT COUNT(*) FROM balance_recharge_records WHERE redeem_code_id = $1", redeemID)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	require.True(t, rows.Next())
	var count int
	require.NoError(t, rows.Scan(&count))
	require.Zero(t, count)
}

type giftRedeemUserRepo struct {
	*userRepoStub
	updateAmounts []float64
	giftAmounts   []float64
	giftErr       error
}

func (r *giftRedeemUserRepo) UpdateBalance(_ context.Context, _ int64, amount float64) error {
	r.updateAmounts = append(r.updateAmounts, amount)
	return nil
}

func (r *giftRedeemUserRepo) CreditGiftBalance(_ context.Context, _ int64, amount float64) error {
	r.giftAmounts = append(r.giftAmounts, amount)
	return r.giftErr
}

type ordinaryOnlyRedeemUserRepo struct {
	*userRepoStub
	updateAmounts []float64
}

func (r *ordinaryOnlyRedeemUserRepo) UpdateBalance(_ context.Context, _ int64, amount float64) error {
	r.updateAmounts = append(r.updateAmounts, amount)
	return nil
}

type redeemAuthCacheInvalidator struct {
	userIDs []int64
}

func (*redeemAuthCacheInvalidator) InvalidateAuthCacheByKey(context.Context, string) {}

func (i *redeemAuthCacheInvalidator) InvalidateAuthCacheByUserID(_ context.Context, userID int64) {
	i.userIDs = append(i.userIDs, userID)
}

func (*redeemAuthCacheInvalidator) InvalidateAuthCacheByGroupID(context.Context, int64) {}

func redeemServiceForCode(
	t *testing.T,
	code RedeemCode,
	userRepo UserRepository,
	invalidator APIKeyAuthCacheInvalidator,
) (*RedeemService, *batchRedeemRepo) {
	t.Helper()
	redeemRepo := &batchRedeemRepo{
		redeemRejectRepo: &redeemRejectRepo{},
		codes:            map[string]*RedeemCode{code.Code: &code},
	}
	return NewRedeemService(
		redeemRepo,
		userRepo,
		nil,
		nil,
		nil,
		newCheckinServiceTestClient(t),
		invalidator,
		nil,
	), redeemRepo
}

func TestRedeemGiftBalanceUsesGiftCreditAndInvalidatesCache(t *testing.T) {
	const userID int64 = 7
	userRepo := &giftRedeemUserRepo{userRepoStub: &userRepoStub{user: &User{ID: userID}}}
	invalidator := &redeemAuthCacheInvalidator{}
	svc, _ := redeemServiceForCode(t, RedeemCode{
		ID:              301,
		Code:            "GIFT-10",
		Type:            RedeemTypeBalance,
		Value:           10,
		Status:          StatusUnused,
		ThresholdExempt: true,
	}, userRepo, invalidator)

	got, err := svc.Redeem(context.Background(), userID, "GIFT-10")

	require.NoError(t, err)
	require.Equal(t, "GIFT-10", got.Code)
	require.Equal(t, []float64{10}, userRepo.giftAmounts)
	require.Empty(t, userRepo.updateAmounts)
	require.Equal(t, []int64{userID}, invalidator.userIDs)
	requireNoRedeemRechargeSource(t, svc.entClient, 301)
}

func TestRedeemOrdinaryBalanceKeepsCumulativeCreditPath(t *testing.T) {
	const userID int64 = 7
	userRepo := &giftRedeemUserRepo{userRepoStub: &userRepoStub{user: &User{ID: userID}}}
	svc, _ := redeemServiceForCode(t, RedeemCode{
		ID:     302,
		Code:   "ORDINARY-10",
		Type:   RedeemTypeBalance,
		Value:  10,
		Status: StatusUnused,
	}, userRepo, nil)

	_, err := svc.Redeem(context.Background(), userID, "ORDINARY-10")

	require.NoError(t, err)
	require.Equal(t, []float64{10}, userRepo.updateAmounts)
	require.Empty(t, userRepo.giftAmounts)
	requireResolvedRedeemRechargeSource(t, svc.entClient, 302, userID, 10)
}

func TestRedeemSkipsStandaloneRechargeSourceForPaymentFulfillment(t *testing.T) {
	const userID int64 = 7
	userRepo := &giftRedeemUserRepo{userRepoStub: &userRepoStub{user: &User{ID: userID}}}
	svc, _ := redeemServiceForCode(t, RedeemCode{
		ID:     307,
		Code:   "PAYMENT-10",
		Type:   RedeemTypeBalance,
		Value:  10,
		Status: StatusUnused,
	}, userRepo, nil)

	_, err := svc.Redeem(ContextSkipRedeemAffiliate(context.Background()), userID, "PAYMENT-10")

	require.NoError(t, err)
	require.Equal(t, []float64{10}, userRepo.updateAmounts)
	requireNoRedeemRechargeSource(t, svc.entClient, 307)
}

func TestRedeemGiftBalanceFailsWithoutGiftRepository(t *testing.T) {
	const userID int64 = 7
	userRepo := &ordinaryOnlyRedeemUserRepo{userRepoStub: &userRepoStub{user: &User{ID: userID}}}
	svc, redeemRepo := redeemServiceForCode(t, RedeemCode{
		ID:              303,
		Code:            "GIFT-NO-CAPABILITY",
		Type:            RedeemTypeBalance,
		Value:           10,
		Status:          StatusUnused,
		ThresholdExempt: true,
	}, userRepo, nil)

	got, err := svc.Redeem(context.Background(), userID, "GIFT-NO-CAPABILITY")

	require.Nil(t, got)
	require.ErrorContains(t, err, "does not support gift balance credit")
	require.Empty(t, userRepo.updateAmounts)
	require.Equal(t, StatusUnused, redeemRepo.codes["GIFT-NO-CAPABILITY"].Status)
}

func TestRedeemRejectsCorruptGiftBalanceCodesBeforeUse(t *testing.T) {
	for _, value := range []float64{0, -1, math.NaN(), math.Inf(1), 0.000000001, 1_000_000_000_000} {
		t.Run("invalid_value", func(t *testing.T) {
			const userID int64 = 7
			userRepo := &giftRedeemUserRepo{userRepoStub: &userRepoStub{user: &User{ID: userID}}}
			svc, redeemRepo := redeemServiceForCode(t, RedeemCode{
				ID:              304,
				Code:            "CORRUPT-GIFT",
				Type:            RedeemTypeBalance,
				Value:           value,
				Status:          StatusUnused,
				ThresholdExempt: true,
			}, userRepo, nil)

			got, err := svc.Redeem(context.Background(), userID, "CORRUPT-GIFT")

			require.Nil(t, got)
			require.Error(t, err)
			require.True(t, errors.Is(err, ErrRedeemCodeInvalidGiftBalance))
			require.Empty(t, userRepo.updateAmounts)
			require.Empty(t, userRepo.giftAmounts)
			require.Equal(t, StatusUnused, redeemRepo.codes["CORRUPT-GIFT"].Status)
		})
	}
}

func TestRedeemRejectsThresholdExemptNonBalanceCodesBeforeUse(t *testing.T) {
	groupID := int64(11)
	for _, code := range []RedeemCode{
		{
			ID: 305, Code: "CORRUPT-GIFT-CONCURRENCY", Type: RedeemTypeConcurrency,
			Value: 1, Status: StatusUnused, ThresholdExempt: true,
		},
		{
			ID: 306, Code: "CORRUPT-GIFT-SUBSCRIPTION", Type: RedeemTypeSubscription,
			Value: 1, Status: StatusUnused, ThresholdExempt: true, GroupID: &groupID,
		},
	} {
		t.Run(code.Type, func(t *testing.T) {
			const userID int64 = 7
			userRepo := &giftRedeemUserRepo{userRepoStub: &userRepoStub{user: &User{ID: userID}}}
			svc, redeemRepo := redeemServiceForCode(t, code, userRepo, nil)

			got, err := svc.Redeem(context.Background(), userID, code.Code)

			require.Nil(t, got)
			require.ErrorIs(t, err, ErrRedeemCodeInvalidGiftBalance)
			require.Empty(t, userRepo.updateAmounts)
			require.Empty(t, userRepo.giftAmounts)
			require.Equal(t, StatusUnused, redeemRepo.codes[code.Code].Status)
		})
	}
}

type redeemRejectRepo struct {
	code      RedeemCode
	useCalled bool
}

func (r *redeemRejectRepo) Create(ctx context.Context, code *RedeemCode) error {
	panic("unexpected Create call")
}

func (r *redeemRejectRepo) CreateBatch(ctx context.Context, codes []RedeemCode) error {
	panic("unexpected CreateBatch call")
}

func (r *redeemRejectRepo) GetByID(ctx context.Context, id int64) (*RedeemCode, error) {
	if r.code.ID != id {
		return nil, ErrRedeemCodeNotFound
	}
	clone := r.code
	return &clone, nil
}

func (r *redeemRejectRepo) GetByCode(ctx context.Context, code string) (*RedeemCode, error) {
	if r.code.Code != code {
		return nil, ErrRedeemCodeNotFound
	}
	clone := r.code
	return &clone, nil
}

func (r *redeemRejectRepo) Update(ctx context.Context, code *RedeemCode) error {
	panic("unexpected Update call")
}

func (r *redeemRejectRepo) BatchUpdate(ctx context.Context, ids []int64, fields RedeemCodeBatchUpdateFields) (int64, error) {
	panic("unexpected BatchUpdate call")
}

func (r *redeemRejectRepo) Delete(ctx context.Context, id int64) error {
	panic("unexpected Delete call")
}

func (r *redeemRejectRepo) Use(ctx context.Context, id, userID int64) error {
	r.useCalled = true
	r.code.Status = StatusUsed
	r.code.UsedBy = &userID
	return nil
}

func (r *redeemRejectRepo) List(ctx context.Context, params pagination.PaginationParams) ([]RedeemCode, *pagination.PaginationResult, error) {
	panic("unexpected List call")
}

func (r *redeemRejectRepo) ListWithFilters(ctx context.Context, params pagination.PaginationParams, codeType, status, search string) ([]RedeemCode, *pagination.PaginationResult, error) {
	panic("unexpected ListWithFilters call")
}

func (r *redeemRejectRepo) ListByUser(ctx context.Context, userID int64, limit int) ([]RedeemCode, error) {
	panic("unexpected ListByUser call")
}

func (r *redeemRejectRepo) ListByUserPaginated(ctx context.Context, userID int64, params pagination.PaginationParams, codeType string) ([]RedeemCode, *pagination.PaginationResult, error) {
	panic("unexpected ListByUserPaginated call")
}

func (r *redeemRejectRepo) SumPositiveBalanceByUser(ctx context.Context, userID int64) (float64, error) {
	panic("unexpected SumPositiveBalanceByUser call")
}

func TestRedeemRejectsInvitationCodeBeforeTransaction(t *testing.T) {
	ctx := context.Background()
	redeemRepo := &redeemRejectRepo{
		code: RedeemCode{
			ID:     1,
			Code:   "INVITE-001",
			Type:   RedeemTypeInvitation,
			Status: StatusUnused,
		},
	}
	redeemService := NewRedeemService(redeemRepo, nil, nil, nil, nil, nil, nil, nil)

	got, err := redeemService.Redeem(ctx, 2, redeemRepo.code.Code)

	require.Nil(t, got)
	require.Error(t, err)
	require.True(t, infraerrors.IsBadRequest(err))
	require.Equal(t, "REDEEM_CODE_UNSUPPORTED_TYPE", infraerrors.Reason(err))
	require.Equal(t, "invitation codes can only be used during registration", infraerrors.Message(err))
	require.False(t, redeemRepo.useCalled)
	require.Equal(t, StatusUnused, redeemRepo.code.Status)
	require.Nil(t, redeemRepo.code.UsedBy)
}

func TestRedeemBalanceCodeReconcilesAffiliateQualification(t *testing.T) {
	ctx := context.Background()
	client := newCheckinServiceTestClient(t)
	inviterID := int64(1)
	inviteeID := int64(2)
	code := &RedeemCode{
		ID:     201,
		Code:   "BALANCE-500",
		Type:   RedeemTypeBalance,
		Value:  500,
		Status: StatusUnused,
	}
	redeemRepo := &batchRedeemRepo{
		redeemRejectRepo: &redeemRejectRepo{},
		codes: map[string]*RedeemCode{
			code.Code: code,
		},
	}
	userRepo := &batchRedeemUserRepo{
		userRepoStub: &userRepoStub{user: &User{ID: inviteeID}},
	}
	affiliateRepo := &affiliateTierServiceRepoStub{
		qualifiedCount: 10,
		inviteeSummary: &AffiliateSummary{
			UserID:    inviteeID,
			InviterID: &inviterID,
			CreatedAt: time.Now().Add(-time.Hour),
		},
		inviterSummary: &AffiliateSummary{
			UserID:    inviterID,
			CreatedAt: time.Now().Add(-24 * time.Hour),
		},
	}
	settingRepo := newAffiliateTierServiceSettingRepo()
	settingRepo.values[SettingKeyAffiliateEnabled] = "true"
	affiliateService := NewAffiliateService(affiliateRepo, NewSettingService(settingRepo, nil), nil, nil)
	redeemService := NewRedeemService(redeemRepo, userRepo, nil, nil, nil, client, nil, affiliateService)

	result, err := redeemService.Redeem(ctx, inviteeID, code.Code)

	require.NoError(t, err)
	require.Equal(t, code.Code, result.Code)
	require.Equal(t, 500.0, userRepo.balance)
	require.Equal(t, 60.0, affiliateRepo.accruedAmount)
	require.Equal(t, code.ID, affiliateRepo.accruedRechargeID)
	require.Equal(t, 1, affiliateRepo.reconcileInviteeCalls)
	requireResolvedRedeemRechargeSource(t, client, code.ID, inviteeID, code.Value)
}

func TestRedeemBalanceCodeLeavesRebatePendingWhenTierReconciliationFails(t *testing.T) {
	ctx := context.Background()
	client := newCheckinServiceTestClient(t)
	const inviteeID int64 = 2
	inviterID := int64(1)
	code := &RedeemCode{
		ID:     203,
		Code:   "BALANCE-TIER-RETRY",
		Type:   RedeemTypeBalance,
		Value:  15,
		Status: StatusUnused,
	}
	redeemRepo := &batchRedeemRepo{
		redeemRejectRepo: &redeemRejectRepo{},
		codes:            map[string]*RedeemCode{code.Code: code},
	}
	userRepo := &batchRedeemUserRepo{userRepoStub: &userRepoStub{user: &User{ID: inviteeID}}}
	affiliateRepo := &affiliateTierServiceRepoStub{
		inviteeSummary:      &AffiliateSummary{UserID: inviteeID, InviterID: &inviterID, CreatedAt: time.Now()},
		inviterSummary:      &AffiliateSummary{UserID: inviterID},
		reconcileInviteeErr: errors.New("qualification reconciliation busy"),
	}
	settingRepo := newAffiliateTierServiceSettingRepo()
	settingRepo.values[SettingKeyAffiliateEnabled] = "true"
	affiliateService := NewAffiliateService(affiliateRepo, NewSettingService(settingRepo, nil), nil, nil)
	redeemService := NewRedeemService(redeemRepo, userRepo, nil, nil, nil, client, nil, affiliateService)

	result, err := redeemService.Redeem(ctx, inviteeID, code.Code)

	require.NoError(t, err, "tier reconciliation must not undo a successful balance redemption")
	require.Equal(t, code.Code, result.Code)
	require.Equal(t, 15.0, userRepo.balance)
	require.Zero(t, affiliateRepo.accruedAmount, "a failed tier lookup must not grant the global flat rate")
	snapshot, err := affiliateRepo.ReadReconcilePendingSnapshot(ctx)
	require.NoError(t, err)
	require.True(t, snapshot.Required, "a failed tier lookup must schedule reconciliation")
	rows, err := client.QueryContext(ctx, `SELECT rebate_state, rebate_tier_aware FROM balance_recharge_records WHERE redeem_code_id = $1`, code.ID)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next())
	var state string
	var tierAware sql.NullBool
	require.NoError(t, rows.Scan(&state, &tierAware))
	require.Equal(t, BalanceRechargeRebatePending, state)
	require.False(t, tierAware.Valid, "failed tier lookup must remain eligible for a tier-aware retry")
}

func TestRedeemSkipsAffiliateForBalanceTransferCode(t *testing.T) {
	ctx := context.Background()
	client := newCheckinServiceTestClient(t)
	inviterID := int64(1)
	inviteeID := int64(2)
	code := &RedeemCode{
		ID:     202,
		Code:   "TRANSFER-500",
		Type:   RedeemTypeBalance,
		Value:  500,
		Status: StatusUnused,
		Source: RedeemCodeSourceUserBalanceTransfer,
	}
	redeemRepo := &batchRedeemRepo{
		redeemRejectRepo: &redeemRejectRepo{},
		codes: map[string]*RedeemCode{
			code.Code: code,
		},
	}
	userRepo := &batchRedeemUserRepo{
		userRepoStub: &userRepoStub{user: &User{ID: inviteeID}},
	}
	affiliateRepo := &affiliateTierServiceRepoStub{
		qualifiedCount: 10,
		inviteeSummary: &AffiliateSummary{
			UserID:    inviteeID,
			InviterID: &inviterID,
			CreatedAt: time.Now().Add(-time.Hour),
		},
		inviterSummary: &AffiliateSummary{
			UserID:    inviterID,
			CreatedAt: time.Now().Add(-24 * time.Hour),
		},
	}
	settingRepo := newAffiliateTierServiceSettingRepo()
	settingRepo.values[SettingKeyAffiliateEnabled] = "true"
	affiliateService := NewAffiliateService(affiliateRepo, NewSettingService(settingRepo, nil), nil, nil)
	redeemService := NewRedeemService(redeemRepo, userRepo, nil, nil, nil, client, nil, affiliateService)

	result, err := redeemService.Redeem(ctx, inviteeID, code.Code)

	require.NoError(t, err)
	require.Equal(t, code.Code, result.Code)
	require.Equal(t, 500.0, userRepo.balance)
	require.Zero(t, affiliateRepo.accruedAmount)
	require.Zero(t, affiliateRepo.reconcileInviteeCalls)
	requireNoRedeemRechargeSource(t, client, code.ID)
}
