//go:build integration

package repository

import (
	"context"
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type rechargeQuotaRepository interface {
	AccrueQuotaForRecharge(context.Context, int64, int64, float64, int, int64) (bool, error)
}

func manualRefundRepo(t *testing.T, client *dbent.Client) (service.ManualBalanceRefundRepository, rechargeQuotaRepository) {
	t.Helper()
	base := NewAffiliateRepository(client, integrationDB)
	repo, ok := base.(service.ManualBalanceRefundRepository)
	require.True(t, ok, "affiliate repository must implement selected-recharge balance refunds")
	linked, ok := base.(rechargeQuotaRepository)
	require.True(t, ok, "affiliate repository must persist the recharge source of new accruals")
	return repo, linked
}

func newManualRefundSource(t *testing.T, ctx context.Context, client *dbent.Client, userID int64, amount float64, state string) int64 {
	t.Helper()
	code, err := service.GenerateRedeemCode()
	require.NoError(t, err)
	rc, err := client.RedeemCode.Create().SetCode(code).SetType("admin_balance").SetValue(amount).
		SetStatus("used").SetUsedBy(userID).SetUsedAt(time.Now()).SetSource("admin").SetNotes("original recharge").Save(ctx)
	require.NoError(t, err)
	if state != "" {
		_, err = client.ExecContext(ctx, `INSERT INTO balance_recharge_records(redeem_code_id,user_id,amount,rebate_state) VALUES($1,$2,$3,$4)`, rc.ID, userID, amount, state)
		require.NoError(t, err)
	}
	return rc.ID
}

func TestManualBalanceRefundPendingRecoveryUnblocksSelectedRecharge(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	inviter := mustCreateCommittedAffiliateWithdrawUser(t, "manual-recovery-inviter", 7, 2, 9)
	invitee := mustCreateCommittedAffiliateWithdrawUser(t, "manual-recovery-invitee", 0, 0, 0)
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM redeem_codes WHERE used_by=$1`, invitee.ID)
	})
	_, err := client.ExecContext(ctx, `UPDATE user_affiliates SET inviter_id=$1 WHERE user_id=$2`, inviter.ID, invitee.ID)
	require.NoError(t, err)
	source := newManualRefundSource(t, ctx, client, invitee.ID, 2, "pending")
	repo, _ := manualRefundRepo(t, client)
	requestID := newAffiliateWithdrawOperationID("pending-recovery")
	_, err = repo.RefundBalanceRecharge(ctx, invitee.ID, source, 2, requestID, "recovered original credit")
	require.ErrorIs(t, err, service.ErrManualRefundPending)

	// With rebates disabled, recovery still resolves a confirmed zero rebate.
	// A fresh pending credit remains protected while its initial attempt runs.
	affiliateService := service.NewAffiliateService(NewAffiliateRepository(client, integrationDB), nil, nil, nil)
	require.NoError(t, affiliateService.RecoverPendingBalanceRechargeRebates(ctx, client))
	require.Equal(t, 1, querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM balance_recharge_records
		WHERE redeem_code_id=$1 AND rebate_state='pending'`, source))
	_, err = client.ExecContext(ctx, `UPDATE balance_recharge_records
		SET created_at=NOW()-INTERVAL '2 minutes', updated_at=NOW()-INTERVAL '2 minutes'
		WHERE redeem_code_id=$1`, source)
	require.NoError(t, err)
	require.NoError(t, affiliateService.RecoverPendingBalanceRechargeRebates(ctx, client))
	require.Equal(t, 1, querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM balance_recharge_records
		WHERE redeem_code_id=$1 AND rebate_state='resolved'`, source))

	result, err := repo.RefundBalanceRecharge(ctx, invitee.ID, source, 2, requestID, "recovered original credit")
	require.NoError(t, err)
	require.Equal(t, "none", result.RebateStatus)
	require.Zero(t, result.RebateAmount)
	require.InDelta(t, 3.5, querySingleFloat(t, ctx, client, `SELECT balance FROM users WHERE id=$1`, invitee.ID), 1e-10)
	require.InDelta(t, 5.5, querySingleFloat(t, ctx, client, `SELECT balance FROM users WHERE id=$1`, inviter.ID), 1e-10)
	require.InDelta(t, 7, querySingleFloat(t, ctx, client, `SELECT aff_quota FROM user_affiliates WHERE user_id=$1`, inviter.ID), 1e-10)
	require.InDelta(t, 2, querySingleFloat(t, ctx, client, `SELECT aff_frozen_quota FROM user_affiliates WHERE user_id=$1`, inviter.ID), 1e-10)
	require.Zero(t, querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM user_affiliate_ledger WHERE source_redeem_code_id=$1`, source))
}

func TestManualBalanceRefundFrozenPartialRoundingAndReplay(t *testing.T) {
	tx := testEntTx(t)
	ctx := dbent.NewTxContext(context.Background(), tx)
	client := tx.Client()
	repo, linked := manualRefundRepo(t, client)
	base := NewAffiliateRepository(client, integrationDB)
	inviter := mustCreateAffiliateWithdrawUser(t, client, "manual-frozen-inviter")
	invitee := mustCreateAffiliateWithdrawUser(t, client, "manual-frozen-invitee")
	_, err := base.EnsureUserAffiliate(ctx, inviter.ID)
	require.NoError(t, err)
	source := newManualRefundSource(t, ctx, client, invitee.ID, 3, "pending")
	applied, err := linked.AccrueQuotaForRecharge(ctx, inviter.ID, invitee.ID, 1, 24, source)
	require.NoError(t, err)
	require.True(t, applied)
	_, err = client.ExecContext(ctx, `UPDATE balance_recharge_records SET rebate_state='resolved' WHERE redeem_code_id=$1`, source)
	require.NoError(t, err)

	var firstID string
	for i, expected := range []float64{0.33333333, 0.33333334, 0.33333333} {
		requestID := newAffiliateWithdrawOperationID(fmt.Sprintf("manual-frozen-%d", i))
		if i == 0 {
			firstID = requestID
		}
		result, err := repo.RefundBalanceRecharge(ctx, invitee.ID, source, 1, requestID, "refund")
		require.NoError(t, err)
		require.Equal(t, "known", result.RebateStatus)
		require.InDelta(t, expected, result.RebateAmount, 1e-10)
	}
	replay, err := repo.RefundBalanceRecharge(ctx, invitee.ID, source, 1, firstID, "refund")
	require.NoError(t, err)
	require.InDelta(t, 0.33333333, replay.RebateAmount, 1e-10)
	_, err = repo.RefundBalanceRecharge(ctx, invitee.ID, source, 1, firstID, "changed payload")
	require.ErrorIs(t, err, service.ErrManualRefundConflict)

	require.InDelta(t, 5.5, querySingleFloat(t, ctx, client, `SELECT balance FROM users WHERE id=$1`, inviter.ID), 1e-10)
	require.InDelta(t, 2.5, querySingleFloat(t, ctx, client, `SELECT balance FROM users WHERE id=$1`, invitee.ID), 1e-10)
	require.InDelta(t, 0, querySingleFloat(t, ctx, client, `SELECT aff_frozen_quota FROM user_affiliates WHERE user_id=$1`, inviter.ID), 1e-10)
	require.Equal(t, 3, querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM manual_balance_refunds WHERE source_redeem_code_id=$1`, source))
	require.Equal(t, 3, querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM user_affiliate_ledger WHERE source_redeem_code_id=$1 AND action='manual_refund_clawback'`, source))
	_, err = client.ExecContext(ctx, `UPDATE user_affiliate_ledger SET frozen_until=NOW()-INTERVAL '1 second' WHERE source_redeem_code_id=$1 AND action='accrue'`, source)
	require.NoError(t, err)
	thawed, err := base.ThawFrozenQuota(ctx, inviter.ID)
	require.NoError(t, err)
	require.Zero(t, thawed, "fully recovered frozen rebate must never thaw")
}

func TestManualBalanceRefundTransferredRebateBecomesDebt(t *testing.T) {
	tx := testEntTx(t)
	ctx := dbent.NewTxContext(context.Background(), tx)
	client := tx.Client()
	repo, linked := manualRefundRepo(t, client)
	base := NewAffiliateRepository(client, integrationDB)
	inviter := mustCreateAffiliateWithdrawUser(t, client, "manual-debt-inviter")
	invitee := mustCreateAffiliateWithdrawUser(t, client, "manual-debt-invitee")
	_, err := base.EnsureUserAffiliate(ctx, inviter.ID)
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, `UPDATE users SET balance=100 WHERE id=$1`, invitee.ID)
	require.NoError(t, err)
	source := newManualRefundSource(t, ctx, client, invitee.ID, 100, "pending")
	_, err = linked.AccrueQuotaForRecharge(ctx, inviter.ID, invitee.ID, 10, 0, source)
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, `UPDATE balance_recharge_records SET rebate_state='resolved' WHERE redeem_code_id=$1`, source)
	require.NoError(t, err)
	_, _, err = base.TransferQuotaToBalance(ctx, inviter.ID)
	require.NoError(t, err)
	result, err := repo.RefundBalanceRecharge(ctx, invitee.ID, source, 50, newAffiliateWithdrawOperationID("manual-debt"), "refund")
	require.NoError(t, err)
	require.Equal(t, 5.0, result.RebateAmount)
	require.Equal(t, 15.5, querySingleFloat(t, ctx, client, `SELECT balance FROM users WHERE id=$1`, inviter.ID))
	require.Equal(t, -5.0, querySingleFloat(t, ctx, client, `SELECT aff_quota FROM user_affiliates WHERE user_id=$1`, inviter.ID))
	_, _, err = base.TransferQuotaToBalance(ctx, inviter.ID)
	require.ErrorIs(t, err, service.ErrAffiliateQuotaEmpty)
	_, err = base.AccrueQuota(ctx, inviter.ID, invitee.ID, 3, 0, nil)
	require.NoError(t, err)
	require.Equal(t, -2.0, querySingleFloat(t, ctx, client, `SELECT aff_quota FROM user_affiliates WHERE user_id=$1`, inviter.ID))
	require.Equal(t, 13.0, querySingleFloat(t, ctx, client, `SELECT aff_history_quota FROM user_affiliates WHERE user_id=$1`, inviter.ID))
	_, total, err := base.ListAffiliateRebateRecords(ctx, service.AffiliateRecordFilter{Search: invitee.Email, Page: 1, PageSize: 20})
	require.NoError(t, err)
	require.EqualValues(t, 3, total, "rebate list must include the manual refund recovery")
}

func TestManualBalanceRefundSourceValidationAndUnknownReview(t *testing.T) {
	tx := testEntTx(t)
	ctx := dbent.NewTxContext(context.Background(), tx)
	client := tx.Client()
	repo, linked := manualRefundRepo(t, client)
	base := NewAffiliateRepository(client, integrationDB)
	inviter := mustCreateAffiliateWithdrawUser(t, client, "manual-legacy-inviter")
	invitee := mustCreateAffiliateWithdrawUser(t, client, "manual-legacy-invitee")
	_, err := base.EnsureUserAffiliate(ctx, inviter.ID)
	require.NoError(t, err)
	_, err = base.AccrueQuota(ctx, inviter.ID, invitee.ID, 2, 0, nil)
	require.NoError(t, err)
	legacy := newManualRefundSource(t, ctx, client, invitee.ID, 2, "")
	resolved := newManualRefundSource(t, ctx, client, invitee.ID, 1, "resolved")
	pending := newManualRefundSource(t, ctx, client, invitee.ID, 1, "pending")

	items, total, err := repo.ListRefundableRecharges(ctx, invitee.ID, 1, 20)
	require.NoError(t, err)
	require.EqualValues(t, 3, total)
	byID := make(map[int64]service.RefundableRecharge)
	for _, item := range items {
		byID[item.ID] = item
	}
	require.Equal(t, "unknown", byID[legacy].RebateStatus)
	require.Nil(t, byID[legacy].RebateAmount)
	require.True(t, byID[legacy].Refundable)
	require.Equal(t, "none", byID[resolved].RebateStatus)
	require.Equal(t, "pending", byID[pending].RebateStatus)
	require.False(t, byID[pending].Refundable)
	_, err = repo.RefundBalanceRecharge(ctx, invitee.ID, pending, 1, newAffiliateWithdrawOperationID("pending"), "")
	require.ErrorIs(t, err, service.ErrManualRefundPending)
	_, err = repo.RefundBalanceRecharge(ctx, inviter.ID, legacy, 1, newAffiliateWithdrawOperationID("wrong-owner"), "")
	require.ErrorIs(t, err, service.ErrManualRefundSourceInvalid)
	for _, variant := range []struct{ field, value string }{
		{"threshold_exempt", "true"}, {"source", "'user_balance_transfer'"}, {"status", "'unused'"}, {"type", "'checkin_reward'"},
	} {
		invalid := newManualRefundSource(t, ctx, client, invitee.ID, 1, "resolved")
		_, err = client.ExecContext(ctx, `UPDATE redeem_codes SET `+variant.field+`=`+variant.value+` WHERE id=$1`, invalid)
		require.NoError(t, err)
		_, err = repo.RefundBalanceRecharge(ctx, invitee.ID, invalid, 1, newAffiliateWithdrawOperationID("invalid-source"), "")
		require.ErrorIs(t, err, service.ErrManualRefundSourceInvalid)
	}
	for _, amount := range []float64{0, -1, math.NaN(), math.Inf(1), 0.000000001, 1e12, 3} {
		_, err = repo.RefundBalanceRecharge(ctx, invitee.ID, legacy, amount, newAffiliateWithdrawOperationID("invalid"), "")
		require.ErrorIs(t, err, service.ErrManualRefundAmountInvalid)
	}
	result, err := repo.RefundBalanceRecharge(ctx, invitee.ID, legacy, 1, newAffiliateWithdrawOperationID("unknown"), "review required")
	require.NoError(t, err)
	require.Equal(t, "unknown", result.RebateStatus)
	require.Zero(t, result.RebateAmount)
	require.Equal(t, 2.0, querySingleFloat(t, ctx, client, `SELECT aff_quota FROM user_affiliates WHERE user_id=$1`, inviter.ID))
	require.Equal(t, 1, querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM manual_balance_refunds WHERE source_redeem_code_id=$1 AND rebate_status='unknown'`, legacy))
	result, err = repo.RefundBalanceRecharge(ctx, invitee.ID, resolved, 1, newAffiliateWithdrawOperationID("none"), "")
	require.NoError(t, err)
	require.Equal(t, "none", result.RebateStatus)
	_, err = linked.AccrueQuotaForRecharge(ctx, inviter.ID, invitee.ID, 1, 0, resolved)
	require.ErrorIs(t, err, service.ErrManualRefundConflict, "a resolved/refunded source must reject delayed accrual")
}

func TestManualBalanceRefundOnlinePrincipalAndGatewayExclusion(t *testing.T) {
	tx := testEntTx(t)
	ctx := dbent.NewTxContext(context.Background(), tx)
	client := tx.Client()
	repo, _ := manualRefundRepo(t, client)
	base := NewAffiliateRepository(client, integrationDB)
	inviter := mustCreateAffiliateWithdrawUser(t, client, "manual-online-inviter")
	invitee := mustCreateAffiliateWithdrawUser(t, client, "manual-online-invitee")
	_, err := base.EnsureUserAffiliate(ctx, inviter.ID)
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, `UPDATE users SET balance=100 WHERE id=$1`, invitee.ID)
	require.NoError(t, err)
	source := newManualRefundSource(t, ctx, client, invitee.ID, 100, "")
	rc, err := client.RedeemCode.Get(ctx, source)
	require.NoError(t, err)
	now := time.Now()
	o, err := client.PaymentOrder.Create().SetUserID(invitee.ID).SetUserEmail(invitee.Email).SetUserName("refund").
		SetAmount(100).SetPayAmount(100).SetFeeRate(0).SetRechargeCode(rc.Code).SetOutTradeNo(rc.Code).
		SetPaymentType("test").SetPaymentTradeNo(rc.Code).SetOrderType("balance").SetStatus("COMPLETED").
		SetExpiresAt(now.Add(time.Hour)).SetClientIP("127.0.0.1").SetSrcHost("test").Save(ctx)
	require.NoError(t, err)
	_, err = base.AccrueQuota(ctx, inviter.ID, invitee.ID, 10, 0, &o.ID)
	require.NoError(t, err)
	err = NewUserRepository(client, integrationDB).(*userRepository).RecordOnlinePrincipal(ctx, invitee.ID, o.ID, 100)
	require.NoError(t, err)
	for i, amount := range []float64{25, 75} {
		result, err := repo.RefundBalanceRecharge(ctx, invitee.ID, source, amount, newAffiliateWithdrawOperationID(fmt.Sprint("online", i)), "offline refund")
		require.NoError(t, err)
		require.InDelta(t, amount/10, result.RebateAmount, 1e-9)
	}
	require.Zero(t, querySingleFloat(t, ctx, client, `SELECT online_principal FROM users WHERE id=$1`, invitee.ID))
	require.Equal(t, 100.0, querySingleFloat(t, ctx, client, `SELECT refund_amount FROM payment_orders WHERE id=$1`, o.ID))
	require.Equal(t, 1, querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM payment_orders WHERE id=$1 AND status='REFUNDED'`, o.ID))
	require.Equal(t, 1, querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM payment_audit_logs WHERE order_id=$1 AND action='MANUAL_BALANCE_REFUND'`, fmt.Sprint(o.ID)))

	blocked := newManualRefundSource(t, ctx, client, invitee.ID, 1, "resolved")
	blockedCode, err := client.RedeemCode.Get(ctx, blocked)
	require.NoError(t, err)
	_, err = client.PaymentOrder.UpdateOneID(o.ID).SetRechargeCode(blockedCode.Code).SetStatus("REFUND_PENDING").Save(ctx)
	require.NoError(t, err)
	_, err = repo.RefundBalanceRecharge(ctx, invitee.ID, blocked, 1, newAffiliateWithdrawOperationID("gateway-pending"), "")
	require.ErrorIs(t, err, service.ErrManualRefundPending)
}

func TestManualBalanceRefundConcurrentTransferReplayAndRollback(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := testEntClient(t)
	repo, linked := manualRefundRepo(t, client)
	base := NewAffiliateRepository(client, integrationDB)
	inviter := mustCreateCommittedAffiliateWithdrawUser(t, "manual-race-inviter", 0, 0, 0)
	invitee := mustCreateCommittedAffiliateWithdrawUser(t, "manual-race-invitee", 0, 0, 0)
	source := newManualRefundSource(t, ctx, client, invitee.ID, 3, "pending")
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(context.Background(), `DELETE FROM manual_balance_refunds WHERE user_id=$1`, invitee.ID)
		_, _ = integrationDB.ExecContext(context.Background(), `DELETE FROM redeem_codes WHERE used_by=$1`, invitee.ID)
	})
	_, err := linked.AccrueQuotaForRecharge(ctx, inviter.ID, invitee.ID, 1, 24, source)
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, `UPDATE balance_recharge_records SET rebate_state='resolved' WHERE redeem_code_id=$1`, source)
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, `UPDATE user_affiliate_ledger SET frozen_until=NOW()-INTERVAL '1 second' WHERE source_redeem_code_id=$1`, source)
	require.NoError(t, err)
	requestID := newAffiliateWithdrawOperationID("manual-race")
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make([]error, 6)
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, results[i] = repo.RefundBalanceRecharge(ctx, invitee.ID, source, 3, requestID, "same request")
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
	for _, err := range results {
		require.NoError(t, err)
	}
	if transferErr != nil {
		require.ErrorIs(t, transferErr, service.ErrAffiliateQuotaEmpty)
	}
	require.InDelta(t, 5.5+transferred, querySingleFloat(t, ctx, client, `SELECT balance FROM users WHERE id=$1`, inviter.ID), 1e-9)
	require.InDelta(t, -transferred, querySingleFloat(t, ctx, client, `SELECT aff_quota FROM user_affiliates WHERE user_id=$1`, inviter.ID), 1e-9)
	require.Equal(t, 2.5, querySingleFloat(t, ctx, client, `SELECT balance FROM users WHERE id=$1`, invitee.ID))
	require.Equal(t, 1, querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM manual_balance_refunds WHERE refund_request_id=$1`, requestID))

	// The caller's transaction owns all wallet, source and rebate changes.
	tx, err := client.Tx(ctx)
	require.NoError(t, err)
	txCtx := dbent.NewTxContext(ctx, tx)
	rollbackSource := newManualRefundSource(t, txCtx, tx.Client(), invitee.ID, 1, "resolved")
	_, err = repo.RefundBalanceRecharge(txCtx, invitee.ID, rollbackSource, 1, newAffiliateWithdrawOperationID("rollback"), "")
	require.NoError(t, err)
	require.NoError(t, tx.Rollback())
	require.Equal(t, 2.5, querySingleFloat(t, ctx, client, `SELECT balance FROM users WHERE id=$1`, invitee.ID))
}

func TestManualBalanceRefundInsufficientWalletDoesNotChangeRebate(t *testing.T) {
	tx := testEntTx(t)
	ctx := dbent.NewTxContext(context.Background(), tx)
	client := tx.Client()
	repo, linked := manualRefundRepo(t, client)
	base := NewAffiliateRepository(client, integrationDB)
	inviter := mustCreateAffiliateWithdrawUser(t, client, "manual-insufficient-inviter")
	invitee := mustCreateAffiliateWithdrawUser(t, client, "manual-insufficient-invitee")
	_, err := base.EnsureUserAffiliate(ctx, inviter.ID)
	require.NoError(t, err)
	source := newManualRefundSource(t, ctx, client, invitee.ID, 3, "pending")
	_, err = linked.AccrueQuotaForRecharge(ctx, inviter.ID, invitee.ID, 1, 24, source)
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, `UPDATE balance_recharge_records SET rebate_state='resolved' WHERE redeem_code_id=$1`, source)
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, `UPDATE users SET balance=0 WHERE id=$1`, invitee.ID)
	require.NoError(t, err)
	_, err = repo.RefundBalanceRecharge(ctx, invitee.ID, source, 1, newAffiliateWithdrawOperationID("insufficient"), "")
	require.ErrorIs(t, err, service.ErrManualRefundAmountInvalid)
	require.Equal(t, 1.0, querySingleFloat(t, ctx, client, `SELECT aff_frozen_quota FROM user_affiliates WHERE user_id=$1`, inviter.ID))
	require.Zero(t, querySingleFloat(t, ctx, client, `SELECT refunded_frozen_quota FROM user_affiliate_ledger WHERE source_redeem_code_id=$1`, source))
	require.Zero(t, querySingleFloat(t, ctx, client, `SELECT refunded_amount FROM balance_recharge_records WHERE redeem_code_id=$1`, source))
}

func TestManualBalanceRefundRecordsActualPrincipalAndLongRequestKey(t *testing.T) {
	tx := testEntTx(t)
	ctx := dbent.NewTxContext(context.Background(), tx)
	client := tx.Client()
	repo, linked := manualRefundRepo(t, client)
	base := NewAffiliateRepository(client, integrationDB)
	inviter := mustCreateAffiliateWithdrawUser(t, client, "manual-principal-inviter")
	invitee := mustCreateAffiliateWithdrawUser(t, client, "manual-principal-invitee")
	_, err := base.EnsureUserAffiliate(ctx, inviter.ID)
	require.NoError(t, err)
	source := newManualRefundSource(t, ctx, client, invitee.ID, 3, "pending")
	_, err = linked.AccrueQuotaForRecharge(ctx, inviter.ID, invitee.ID, 1, 0, source)
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, `UPDATE balance_recharge_records SET rebate_state='resolved' WHERE redeem_code_id=$1`, source)
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, `UPDATE users SET balance=3,online_principal=3 WHERE id=$1`, invitee.ID)
	require.NoError(t, err)
	requestID := strings.Repeat("r", 128)
	_, err = repo.RefundBalanceRecharge(ctx, invitee.ID, source, 1, requestID, "")
	require.NoError(t, err)
	require.Equal(t, 2.0, querySingleFloat(t, ctx, client, `SELECT online_principal FROM users WHERE id=$1`, invitee.ID))
	require.Equal(t, 1.0, querySingleFloat(t, ctx, client, `SELECT online_principal_deducted FROM manual_balance_refunds WHERE refund_request_id=$1`, requestID))
	require.Equal(t, 64, querySingleInt(t, ctx, client, `SELECT LENGTH(operation_id) FROM user_affiliate_ledger WHERE source_redeem_code_id=$1 AND action='manual_refund_clawback'`, source))
}

func TestManualBalanceRefundConcurrentSourceSettlement(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client := testEntClient(t)
	repo, linked := manualRefundRepo(t, client)
	inviter := mustCreateCommittedAffiliateWithdrawUser(t, "manual-settle-inviter", 0, 0, 0)
	invitee := mustCreateCommittedAffiliateWithdrawUser(t, "manual-settle-invitee", 0, 0, 0)
	source := newManualRefundSource(t, ctx, client, invitee.ID, 3, "pending")
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(context.Background(), `DELETE FROM redeem_codes WHERE used_by=$1`, invitee.ID)
	})
	tx, err := client.Tx(ctx)
	require.NoError(t, err)
	defer tx.Rollback()
	txCtx := dbent.NewTxContext(ctx, tx)
	var locked int64
	require.NoError(t, scanSingleRow(txCtx, tx.Client(), `SELECT redeem_code_id FROM balance_recharge_records WHERE redeem_code_id=$1 FOR UPDATE`, []any{source}, &locked))
	refundDone := make(chan error, 1)
	go func() {
		_, err := repo.RefundBalanceRecharge(ctx, invitee.ID, source, 3, newAffiliateWithdrawOperationID("source-settlement-race"), "")
		refundDone <- err
	}()
	// Observe the competing refund waiting on the source before settlement
	// inserts its linked ledger. The foreign key must not reverse the locks.
	require.Eventually(t, func() bool {
		return querySingleInt(t, ctx, client, `SELECT COUNT(*) FROM pg_stat_activity WHERE datname=current_database()
AND wait_event_type='Lock' AND query LIKE '%balance_recharge_records%'`) > 0
	}, 3*time.Second, 10*time.Millisecond)
	_, err = linked.AccrueQuotaForRecharge(txCtx, inviter.ID, invitee.ID, 1, 24, source)
	require.NoError(t, err)
	_, err = tx.Client().ExecContext(txCtx, `UPDATE balance_recharge_records SET rebate_state='resolved' WHERE redeem_code_id=$1`, source)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	require.NoError(t, <-refundDone)
	require.Zero(t, querySingleFloat(t, ctx, client, `SELECT aff_frozen_quota FROM user_affiliates WHERE user_id=$1`, inviter.ID))
	require.Equal(t, 2.5, querySingleFloat(t, ctx, client, `SELECT balance FROM users WHERE id=$1`, invitee.ID))
}
