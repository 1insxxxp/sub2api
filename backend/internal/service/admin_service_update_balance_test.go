//go:build unit

package service

import (
	"context"
	"errors"
	"testing"

	dbent "github.com/Wei-Shaw/sub2api/ent"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

type balanceUserRepoStub struct {
	*userRepoStub
	adjustErr        error
	activeAdminTotal int64
	listFilters      []UserListFilters
	// changes 记录每次原子余额变更，顺序与调用顺序一致。
	changes []BalanceChange
}

func (s *balanceUserRepoStub) AdjustBalance(ctx context.Context, id int64, delta float64) (BalanceChange, error) {
	return s.apply(func(current float64) float64 { return current + delta })
}

func (s *balanceUserRepoStub) SetBalance(ctx context.Context, id int64, value float64) (BalanceChange, error) {
	return s.apply(func(float64) float64 { return value })
}

func (s *balanceUserRepoStub) ListWithFilters(ctx context.Context, params pagination.PaginationParams, filters UserListFilters) ([]User, *pagination.PaginationResult, error) {
	s.listFilters = append(s.listFilters, filters)
	return nil, &pagination.PaginationResult{
		Total:    s.activeAdminTotal,
		Page:     params.Page,
		PageSize: params.PageSize,
		Pages:    1,
	}, nil
}

func (s *balanceUserRepoStub) apply(next func(current float64) float64) (BalanceChange, error) {
	if s.adjustErr != nil {
		return BalanceChange{}, s.adjustErr
	}
	if s.userRepoStub == nil || s.userRepoStub.user == nil {
		return BalanceChange{}, ErrUserNotFound
	}
	change := BalanceChange{Old: s.userRepoStub.user.Balance}
	change.New = next(change.Old)
	if change.New < 0 {
		return change, ErrBalanceNegative
	}
	s.userRepoStub.user.Balance = change.New
	s.changes = append(s.changes, change)
	return change, nil
}

type balanceRedeemRepoStub struct {
	*redeemRepoStub
	created []*RedeemCode
}

func (s *balanceRedeemRepoStub) Create(ctx context.Context, code *RedeemCode) error {
	if code == nil {
		return nil
	}
	code.ID = int64(len(s.created) + 1)
	clone := *code
	s.created = append(s.created, &clone)
	return nil
}

type authCacheInvalidatorStub struct {
	userIDs  []int64
	groupIDs []int64
	keys     []string
}

type adminRechargeAffiliateAccruerStub struct {
	calls  []adminRechargeAffiliateAccrual
	rebate float64
	err    error
}

type adminRechargeAffiliateAccrual struct {
	userID int64
	amount float64
}

func (s *adminRechargeAffiliateAccruerStub) AccrueTierAwareInviteRebateForOrder(_ context.Context, userID int64, amount float64, sourceOrderID *int64) (float64, error) {
	if sourceOrderID != nil {
		return 0, errors.New("admin recharge should not pass a source order")
	}
	s.calls = append(s.calls, adminRechargeAffiliateAccrual{userID: userID, amount: amount})
	return s.rebate, s.err
}

func (s *adminRechargeAffiliateAccruerStub) ProcessBalanceRechargeRebate(ctx context.Context, _ *dbent.Client, sourceID, userID int64, amount float64, _ bool) (float64, error) {
	if sourceID <= 0 {
		return 0, errors.New("admin recharge must have a source")
	}
	return s.AccrueTierAwareInviteRebateForOrder(ctx, userID, amount, nil)
}

func adminRechargeSettingService(enabled bool) *SettingService {
	values := map[string]string{}
	if enabled {
		values[SettingKeyAffiliateAdminRechargeEnabled] = "true"
	}
	return NewSettingService(&settingRepoStub{values: values}, nil)
}

func (s *authCacheInvalidatorStub) InvalidateAuthCacheByKey(ctx context.Context, key string) {
	s.keys = append(s.keys, key)
}

func (s *authCacheInvalidatorStub) InvalidateAuthCacheByUserID(ctx context.Context, userID int64) {
	s.userIDs = append(s.userIDs, userID)
}

func (s *authCacheInvalidatorStub) InvalidateAuthCacheByGroupID(ctx context.Context, groupID int64) {
	s.groupIDs = append(s.groupIDs, groupID)
}

// 管理员调账必须走原子的 AdjustBalance/SetBalance，而不是"读余额→算新值→整行写回"，
// 后者会把并发的计费扣款覆盖掉。userRepoStub.Update 对未预期的调用会 panic，
// 因此这里同时证明它没被走到。
func TestAdminService_UpdateUserBalance_UsesAtomicPrimitives(t *testing.T) {
	tests := []struct {
		name      string
		operation string
		amount    float64
		want      BalanceChange
	}{
		{name: "add", operation: "add", amount: 5, want: BalanceChange{Old: 10, New: 15}},
		{name: "set", operation: "set", amount: 2, want: BalanceChange{Old: 10, New: 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &balanceUserRepoStub{userRepoStub: &userRepoStub{user: &User{ID: 7, Balance: 10}}}
			svc := &adminServiceImpl{
				entClient:      newRechargeSourceTestClient(t),
				userRepo:       repo,
				redeemCodeRepo: &balanceRedeemRepoStub{redeemRepoStub: &redeemRepoStub{}},
			}

			user, err := svc.UpdateUserBalance(context.Background(), 7, tt.amount, tt.operation, "")
			require.NoError(t, err)
			require.Equal(t, []BalanceChange{tt.want}, repo.changes)
			require.Equal(t, tt.want.New, user.Balance)
		})
	}
}

func TestAdminService_UpdateUserBalance_RejectsNegativeResult(t *testing.T) {
	repo := &balanceUserRepoStub{userRepoStub: &userRepoStub{user: &User{ID: 7, Balance: 3}}}
	svc := &adminServiceImpl{
		entClient:      newRechargeSourceTestClient(t),
		userRepo:       repo,
		redeemCodeRepo: &balanceRedeemRepoStub{redeemRepoStub: &redeemRepoStub{}},
	}

	_, err := svc.UpdateUserBalance(context.Background(), 7, -1, "set", "")
	require.Error(t, err)
	require.Contains(t, err.Error(), "balance cannot be negative")
	require.Empty(t, repo.changes, "refused adjustment must not be applied")
	require.Equal(t, 3.0, repo.userRepoStub.user.Balance)
}

func TestAdminService_UpdateUserBalance_RejectsUnknownOperation(t *testing.T) {
	repo := &balanceUserRepoStub{userRepoStub: &userRepoStub{user: &User{ID: 7, Balance: 10}}}
	svc := &adminServiceImpl{
		entClient:      newRechargeSourceTestClient(t),
		userRepo:       repo,
		redeemCodeRepo: &balanceRedeemRepoStub{redeemRepoStub: &redeemRepoStub{}},
	}

	_, err := svc.UpdateUserBalance(context.Background(), 7, 1, "multiply", "")
	require.Error(t, err)
	require.Empty(t, repo.changes)
}

func TestAdminService_UpdateUserBalance_InvalidatesAuthCache(t *testing.T) {
	baseRepo := &userRepoStub{user: &User{ID: 7, Balance: 10}}
	repo := &balanceUserRepoStub{userRepoStub: baseRepo}
	redeemRepo := &balanceRedeemRepoStub{redeemRepoStub: &redeemRepoStub{}}
	invalidator := &authCacheInvalidatorStub{}
	svc := &adminServiceImpl{
		entClient:            newRechargeSourceTestClient(t),
		userRepo:             repo,
		redeemCodeRepo:       redeemRepo,
		authCacheInvalidator: invalidator,
	}

	_, err := svc.UpdateUserBalance(context.Background(), 7, 5, "add", "")
	require.NoError(t, err)
	require.Equal(t, []int64{7}, invalidator.userIDs)
	require.Len(t, redeemRepo.created, 1)
}

func TestAdminService_UpdateUserBalance_NoChangeNoInvalidate(t *testing.T) {
	baseRepo := &userRepoStub{user: &User{ID: 7, Balance: 10}}
	repo := &balanceUserRepoStub{userRepoStub: baseRepo}
	redeemRepo := &balanceRedeemRepoStub{redeemRepoStub: &redeemRepoStub{}}
	invalidator := &authCacheInvalidatorStub{}
	svc := &adminServiceImpl{
		entClient:            newRechargeSourceTestClient(t),
		userRepo:             repo,
		redeemCodeRepo:       redeemRepo,
		authCacheInvalidator: invalidator,
	}

	_, err := svc.UpdateUserBalance(context.Background(), 7, 10, "set", "")
	require.NoError(t, err)
	require.Empty(t, invalidator.userIDs)
	require.Empty(t, redeemRepo.created)
}

func TestAdminService_UpdateUserBalance_AdminRechargeAffiliateRebate(t *testing.T) {
	tests := []struct {
		name      string
		enabled   bool
		operation string
		amount    float64
		wantCalls []adminRechargeAffiliateAccrual
	}{
		{
			name:      "disabled by default",
			operation: "add",
			amount:    5,
		},
		{
			name:      "enabled add",
			enabled:   true,
			operation: "add",
			amount:    0.1,
			wantCalls: []adminRechargeAffiliateAccrual{{userID: 7, amount: 0.1}},
		},
		{
			name:      "enabled set increase",
			enabled:   true,
			operation: "set",
			amount:    15,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseRepo := &userRepoStub{user: &User{ID: 7, Balance: 10}}
			repo := &balanceUserRepoStub{userRepoStub: baseRepo}
			redeemRepo := &balanceRedeemRepoStub{redeemRepoStub: &redeemRepoStub{}}
			affiliate := &adminRechargeAffiliateAccruerStub{}
			svc := &adminServiceImpl{
				entClient:        newRechargeSourceTestClient(t),
				userRepo:         repo,
				redeemCodeRepo:   redeemRepo,
				settingService:   adminRechargeSettingService(tt.enabled),
				affiliateService: affiliate,
			}

			_, err := svc.UpdateUserBalance(context.Background(), 7, tt.amount, tt.operation, "")
			require.NoError(t, err)
			require.Equal(t, tt.wantCalls, affiliate.calls)
		})
	}
}

func TestAdminService_UpdateUserBalance_PreservesSmallRechargeAtLargeBalance(t *testing.T) {
	for _, tc := range []struct {
		name   string
		amount float64
	}{
		{name: "cent", amount: 0.01},
		{name: "smallest persisted unit", amount: 0.00000001},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			client := newRechargeSourceTestClient(t)
			repo := &balanceUserRepoStub{userRepoStub: &userRepoStub{user: &User{ID: 7, Balance: 1_000_000_000}}}
			redeemRepo := &balanceRedeemRepoStub{redeemRepoStub: &redeemRepoStub{}}
			affiliate := &adminRechargeAffiliateAccruerStub{}
			invalidator := &authCacheInvalidatorStub{}
			svc := &adminServiceImpl{
				entClient:            client,
				userRepo:             repo,
				redeemCodeRepo:       redeemRepo,
				settingService:       adminRechargeSettingService(true),
				affiliateService:     affiliate,
				authCacheInvalidator: invalidator,
			}

			_, err := svc.UpdateUserBalance(ctx, 7, tc.amount, "add", "original credit")
			require.NoError(t, err)
			require.Len(t, redeemRepo.created, 1, "a successful credit always needs an original recharge record")
			require.Equal(t, tc.amount, redeemRepo.created[0].Value, "the record must retain the credited amount without subtracting rounded wallet snapshots")
			rows, err := client.QueryContext(ctx, "SELECT user_id, amount FROM balance_recharge_records WHERE redeem_code_id=$1", redeemRepo.created[0].ID)
			require.NoError(t, err)
			defer rows.Close()
			require.True(t, rows.Next())
			var sourceUserID int64
			var sourceAmount float64
			require.NoError(t, rows.Scan(&sourceUserID, &sourceAmount))
			require.NoError(t, rows.Err())
			require.Equal(t, int64(7), sourceUserID)
			require.Equal(t, tc.amount, sourceAmount, "refund limits must use the exact credited amount")
			require.Equal(t, []adminRechargeAffiliateAccrual{{userID: 7, amount: tc.amount}}, affiliate.calls)
			require.Equal(t, []int64{7}, invalidator.userIDs)
		})
	}
}

func TestAdminService_UpdateUserBalance_AffiliateFailureDoesNotRollbackRecharge(t *testing.T) {
	baseRepo := &userRepoStub{user: &User{ID: 7, Balance: 10}}
	repo := &balanceUserRepoStub{userRepoStub: baseRepo}
	redeemRepo := &balanceRedeemRepoStub{redeemRepoStub: &redeemRepoStub{}}
	affiliate := &adminRechargeAffiliateAccruerStub{err: errors.New("affiliate unavailable")}
	svc := &adminServiceImpl{
		entClient:        newRechargeSourceTestClient(t),
		userRepo:         repo,
		redeemCodeRepo:   redeemRepo,
		settingService:   adminRechargeSettingService(true),
		affiliateService: affiliate,
	}

	user, err := svc.UpdateUserBalance(context.Background(), 7, 5, "add", "")
	require.NoError(t, err)
	require.Equal(t, 15.0, user.Balance)
	require.Equal(t, []adminRechargeAffiliateAccrual{{userID: 7, amount: 5}}, affiliate.calls)
	require.Len(t, redeemRepo.created, 1)
}

func TestAdminService_UpdateUserRole_ToSubAdminInvalidatesAuthCache(t *testing.T) {
	baseRepo := &userRepoStub{user: &User{ID: 7, Role: RoleUser, Status: StatusActive, Concurrency: 1}}
	repo := &balanceUserRepoStub{userRepoStub: baseRepo}
	invalidator := &authCacheInvalidatorStub{}
	svc := &adminServiceImpl{
		userRepo:             repo,
		authCacheInvalidator: invalidator,
	}

	user, err := svc.UpdateUser(context.Background(), 7, &UpdateUserInput{Role: RoleSubAdmin})

	require.NoError(t, err)
	require.Equal(t, RoleSubAdmin, user.Role)
	require.Equal(t, []int64{7}, invalidator.userIDs)
	require.Len(t, baseRepo.updated, 1)
}

func TestAdminService_UpdateUserRole_RejectsDowngradingLastActiveAdminToSubAdmin(t *testing.T) {
	baseRepo := &userRepoStub{user: &User{ID: 7, Role: RoleAdmin, Status: StatusActive, Concurrency: 1}}
	repo := &balanceUserRepoStub{userRepoStub: baseRepo, activeAdminTotal: 1}
	svc := &adminServiceImpl{userRepo: repo}

	_, err := svc.UpdateUser(context.Background(), 7, &UpdateUserInput{Role: RoleSubAdmin})

	require.Error(t, err)
	require.Contains(t, err.Error(), "cannot demote the last admin user")
	require.Empty(t, baseRepo.updated)
	require.Len(t, repo.listFilters, 1)
	require.Equal(t, RoleAdmin, repo.listFilters[0].Role)
	require.Equal(t, StatusActive, repo.listFilters[0].Status)
}

func TestAdminService_UpdateUserRole_AllowsDowngradingWhenAnotherActiveAdminExists(t *testing.T) {
	baseRepo := &userRepoStub{user: &User{ID: 7, Role: RoleAdmin, Status: StatusActive, Concurrency: 1}}
	repo := &balanceUserRepoStub{userRepoStub: baseRepo, activeAdminTotal: 2}
	svc := &adminServiceImpl{userRepo: repo}

	user, err := svc.UpdateUser(context.Background(), 7, &UpdateUserInput{Role: RoleSubAdmin})

	require.NoError(t, err)
	require.Equal(t, RoleSubAdmin, user.Role)
	require.Len(t, baseRepo.updated, 1)
}
