//go:build integration

package repository

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type refundClawbackRepo interface {
	ClawbackRefund(context.Context, int64, int64, float64, float64) (string, error)
}

func TestAffiliateRefundConcurrentTransferAndReplay(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	client := testEntClient(t)
	base := NewAffiliateRepository(client, integrationDB)
	repo := base.(refundClawbackRepo)
	inviter := mustCreateCommittedAffiliateWithdrawUser(t, "refund-race-inviter", 0, 0, 0)
	invitee := mustCreateCommittedAffiliateWithdrawUser(t, "refund-race-invitee", 0, 0, 0)
	now := time.Now()
	id := fmt.Sprintf("race-%d", now.UnixNano())
	o, err := client.PaymentOrder.Create().SetUserID(invitee.ID).SetUserEmail(invitee.Email).SetUserName("refund").SetAmount(100).SetPayAmount(100).SetFeeRate(0).SetRechargeCode(id).SetOutTradeNo(id).SetPaymentType("test").SetPaymentTradeNo(id).SetOrderType("balance").SetStatus("COMPLETED").SetExpiresAt(now.Add(time.Hour)).SetClientIP("127.0.0.1").SetSrcHost("test").Save(ctx)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM payment_orders WHERE id = $1", o.ID)
	})
	applied, err := base.AccrueQuota(ctx, inviter.ID, invitee.ID, 10, 0, &o.ID)
	require.NoError(t, err)
	require.True(t, applied)
	before := querySingleFloat(t, ctx, client, "SELECT balance::double precision FROM users WHERE id=$1", inviter.ID)
	const workers = 8
	errs := make([]error, workers)
	results := make([]string, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i], errs[i] = repo.ClawbackRefund(ctx, o.ID, invitee.ID, 100, 100)
		}(i)
	}
	var transferred float64
	var transferErr error
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		transferred, _, transferErr = base.TransferQuotaToBalance(ctx, inviter.ID)
	}()
	close(start)
	wg.Wait()
	for i := range errs {
		require.NoError(t, errs[i])
		require.Equal(t, "recovered", results[i])
	}
	if transferErr != nil {
		require.ErrorIs(t, transferErr, service.ErrAffiliateQuotaEmpty)
	}
	require.InDelta(t, before+transferred, querySingleFloat(t, ctx, client, "SELECT balance::double precision FROM users WHERE id=$1", inviter.ID), 1e-9)
	require.InDelta(t, -transferred, querySingleFloat(t, ctx, client, "SELECT aff_quota::double precision FROM user_affiliates WHERE user_id=$1", inviter.ID), 1e-9)
	require.Equal(t, 1, querySingleInt(t, ctx, client, "SELECT COUNT(*) FROM user_affiliate_ledger WHERE source_order_id=$1 AND action='refund_clawback'", o.ID))
}

func TestAffiliateRefundFrozenAndAmbiguous(t *testing.T) {
	ctx := context.Background()
	tx := testEntTx(t)
	ctx = dbent.NewTxContext(ctx, tx)
	client := tx.Client()
	base := NewAffiliateRepository(client, integrationDB)
	repo := base.(refundClawbackRepo)
	inviter := mustCreateAffiliateWithdrawUser(t, client, "refund-frozen-inviter")
	invitee := mustCreateAffiliateWithdrawUser(t, client, "refund-frozen-invitee")
	_, err := base.EnsureUserAffiliate(ctx, inviter.ID)
	require.NoError(t, err)

	newOrder := func() int64 {
		now := time.Now()
		id := fmt.Sprintf("frozen-%d", now.UnixNano())
		o, err := client.PaymentOrder.Create().SetUserID(invitee.ID).SetUserEmail(invitee.Email).SetUserName("refund").SetAmount(3).SetPayAmount(3).SetFeeRate(0).SetRechargeCode(id).SetOutTradeNo(id).SetPaymentType("test").SetPaymentTradeNo(id).SetOrderType("balance").SetStatus("COMPLETED").SetExpiresAt(now.Add(time.Hour)).SetClientIP("127.0.0.1").SetSrcHost("test").Save(ctx)
		require.NoError(t, err)
		return o.ID
	}
	partial := newOrder()
	full := newOrder()
	for _, id := range []int64{partial, full} {
		applied, err := base.AccrueQuota(ctx, inviter.ID, invitee.ID, 1, 24, &id)
		require.NoError(t, err)
		require.True(t, applied)
	}
	result, err := repo.ClawbackRefund(ctx, partial, invitee.ID, 3, 1)
	require.NoError(t, err)
	require.Equal(t, "recovered", result)
	result, err = repo.ClawbackRefund(ctx, full, invitee.ID, 3, 3)
	require.NoError(t, err)
	require.Equal(t, "recovered", result)
	require.InDelta(t, 0.66666667, querySingleFloat(t, ctx, client, "SELECT aff_frozen_quota::double precision FROM user_affiliates WHERE user_id=$1", inviter.ID), 1e-9)
	require.InDelta(t, 0, querySingleFloat(t, ctx, client, "SELECT aff_quota::double precision FROM user_affiliates WHERE user_id=$1", inviter.ID), 1e-9)
	_, err = client.ExecContext(ctx, "UPDATE user_affiliate_ledger SET frozen_until = NOW() - INTERVAL '1 second' WHERE source_order_id IN ($1, $2) AND action = 'accrue'", partial, full)
	require.NoError(t, err)
	thawed, err := base.ThawFrozenQuota(ctx, inviter.ID)
	require.NoError(t, err)
	require.InDelta(t, 0.66666667, thawed, 1e-9)
	require.InDelta(t, 0, querySingleFloat(t, ctx, client, "SELECT aff_frozen_quota::double precision FROM user_affiliates WHERE user_id=$1", inviter.ID), 1e-9)
	require.InDelta(t, 0.66666667, querySingleFloat(t, ctx, client, "SELECT aff_quota::double precision FROM user_affiliates WHERE user_id=$1", inviter.ID), 1e-9)
	records, total, err := base.ListAffiliateRebateRecords(ctx, service.AffiliateRecordFilter{Search: invitee.Email, Page: 1, PageSize: 20})
	require.NoError(t, err)
	require.EqualValues(t, 4, total)
	var found bool
	for _, record := range records {
		if record.OrderID != nil && *record.OrderID == partial && record.RebateAmount < 0 {
			require.InDelta(t, -0.33333333, record.RebateAmount, 1e-9)
			found = true
		}
	}
	require.True(t, found, "partial clawback must be listed against its order")
	none := newOrder()
	result, err = repo.ClawbackRefund(ctx, none, invitee.ID, 3, 1)
	require.NoError(t, err)
	require.Equal(t, "none", result)
	_, err = base.AccrueQuota(ctx, inviter.ID, invitee.ID, 1, 0, nil)
	require.NoError(t, err)
	result, err = repo.ClawbackRefund(ctx, none, invitee.ID, 3, 1)
	require.NoError(t, err)
	require.Equal(t, "ambiguous", result)
}

func TestAffiliateRefundClawback(t *testing.T) {
	ctx := context.Background()
	tx := testEntTx(t)
	ctx = dbent.NewTxContext(ctx, tx)
	client := tx.Client()
	base := NewAffiliateRepository(client, integrationDB)
	repo, ok := base.(refundClawbackRepo)
	require.True(t, ok, "affiliate repository must implement refund clawback")
	inviter := mustCreateAffiliateWithdrawUser(t, client, "refund-inviter")
	invitee := mustCreateAffiliateWithdrawUser(t, client, "refund-invitee")
	_, err := base.EnsureUserAffiliate(ctx, inviter.ID)
	require.NoError(t, err)
	_, err = base.EnsureUserAffiliate(ctx, invitee.ID)
	require.NoError(t, err)
	_, err = base.BindInviter(ctx, invitee.ID, inviter.ID)
	require.NoError(t, err)
	now := time.Now()
	order, err := client.PaymentOrder.Create().SetUserID(invitee.ID).SetUserEmail(invitee.Email).SetUserName("refund").SetAmount(100).SetPayAmount(100).SetFeeRate(0).SetRechargeCode(fmt.Sprintf("refund-%d", now.UnixNano())).SetOutTradeNo(fmt.Sprintf("refund-%d", now.UnixNano())).SetPaymentType("test").SetPaymentTradeNo(fmt.Sprintf("trade-%d", now.UnixNano())).SetOrderType("balance").SetStatus("COMPLETED").SetExpiresAt(now.Add(time.Hour)).SetClientIP("127.0.0.1").SetSrcHost("test").Save(ctx)
	require.NoError(t, err)
	applied, err := base.AccrueQuota(ctx, inviter.ID, invitee.ID, 10, 0, &order.ID)
	require.NoError(t, err)
	require.True(t, applied)
	_, _, err = base.TransferQuotaToBalance(ctx, inviter.ID)
	require.NoError(t, err)
	before := querySingleFloat(t, ctx, client, "SELECT balance::double precision FROM users WHERE id=$1", inviter.ID)
	got, err := repo.ClawbackRefund(ctx, order.ID, invitee.ID, 100, 100)
	require.NoError(t, err)
	require.Equal(t, "recovered", got)
	require.InDelta(t, -10, querySingleFloat(t, ctx, client, "SELECT aff_quota::double precision FROM user_affiliates WHERE user_id=$1", inviter.ID), 1e-8)
	require.InDelta(t, before, querySingleFloat(t, ctx, client, "SELECT balance::double precision FROM users WHERE id=$1", inviter.ID), 1e-8)
	_, _, err = base.TransferQuotaToBalance(ctx, inviter.ID)
	require.ErrorIs(t, err, service.ErrAffiliateQuotaEmpty)
	_, err = repo.ClawbackRefund(ctx, order.ID, invitee.ID, 100, 100)
	require.NoError(t, err)
	require.InDelta(t, -10, querySingleFloat(t, ctx, client, "SELECT aff_quota::double precision FROM user_affiliates WHERE user_id=$1", inviter.ID), 1e-8)
	applied, err = base.AccrueQuota(ctx, inviter.ID, invitee.ID, 3, 0, nil)
	require.NoError(t, err)
	require.True(t, applied)
	require.InDelta(t, -7, querySingleFloat(t, ctx, client, "SELECT aff_quota::double precision FROM user_affiliates WHERE user_id=$1", inviter.ID), 1e-8)
}
