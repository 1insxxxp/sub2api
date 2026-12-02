//go:build unit

package service

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdminBalanceRefundDirectSubtractRequiresSource(t *testing.T) {
	repo := &balanceUserRepoStub{userRepoStub: &userRepoStub{user: &User{ID: 7, Balance: 10}}}
	svc := &adminServiceImpl{userRepo: repo, redeemCodeRepo: &balanceRedeemRepoStub{}}
	_, err := svc.UpdateUserBalance(context.Background(), 7, 4, "subtract", "refund")
	require.Error(t, err)
	require.Contains(t, err.Error(), "source")
	require.Empty(t, repo.changes)
}

type manualBalanceRefundRepoStub struct {
	calls     int
	sourceID  int64
	requestID string
	err       error
	user      *User
}

func (r *manualBalanceRefundRepoStub) ListRefundableRecharges(context.Context, int64, int, int) ([]RefundableRecharge, int64, error) {
	return []RefundableRecharge{{ID: 18, Amount: 100, RefundableAmount: 100, Refundable: true}}, 1, r.err
}

func (r *manualBalanceRefundRepoStub) RefundBalanceRecharge(_ context.Context, _, sourceID int64, amount float64, requestID, _ string) (*ManualBalanceRefundResult, error) {
	r.calls++
	r.sourceID = sourceID
	r.requestID = requestID
	if r.err != nil {
		return nil, r.err
	}
	r.user.Balance -= amount
	return &ManualBalanceRefundResult{RebateStatus: "known", RebateAmount: 4}, nil
}

func TestAdminBalanceRefundValidatesBeforePersistence(t *testing.T) {
	for _, tc := range []struct {
		name    string
		source  int64
		amount  float64
		request string
		want    error
	}{
		{"source required", 0, 1, "request", ErrManualRefundSourceRequired},
		{"zero", 18, 0, "request", ErrManualRefundAmountInvalid},
		{"negative", 18, -1, "request", ErrManualRefundAmountInvalid},
		{"non finite", 18, math.NaN(), "request", ErrManualRefundAmountInvalid},
		{"precision", 18, .000000001, "request", ErrManualRefundAmountInvalid},
		{"request required", 18, 1, " ", ErrManualRefundRequestInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &manualBalanceRefundRepoStub{}
			s := &adminServiceImpl{manualBalanceRefundRepo: r}
			_, err := s.RefundUserBalance(context.Background(), 7, tc.source, tc.amount, tc.request, "")
			require.ErrorIs(t, err, tc.want)
			require.Zero(t, r.calls)
		})
	}
}

func TestAdminBalanceRefundUsesAtomicRepositoryAndInvalidatesCaches(t *testing.T) {
	u := &User{ID: 7, Balance: 100}
	r := &manualBalanceRefundRepoStub{user: u}
	wallet := &balanceUserRepoStub{userRepoStub: &userRepoStub{user: u}}
	cache := &authCacheInvalidatorStub{}
	s := &adminServiceImpl{userRepo: wallet, manualBalanceRefundRepo: r, authCacheInvalidator: cache}
	result, err := s.RefundUserBalance(context.Background(), 7, 18, 40, "request-1", "refund")
	require.NoError(t, err)
	require.Equal(t, 60.0, result.Balance)
	require.Equal(t, int64(18), r.sourceID)
	require.Equal(t, "request-1", r.requestID)
	require.Equal(t, []int64{7}, cache.userIDs)
	require.Empty(t, wallet.changes, "the service must not perform a second wallet adjustment")
	r.err = errors.New("refund transaction rolled back")
	_, err = s.RefundUserBalance(context.Background(), 7, 18, 10, "request-2", "")
	require.Error(t, err)
	require.Equal(t, 60.0, u.Balance)
	require.Len(t, cache.userIDs, 1)
}
