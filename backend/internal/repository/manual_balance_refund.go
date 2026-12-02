package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

const manualRefundEligibleSourceSQL = `rc.used_by = $1 AND rc.status = 'used'
AND rc.type IN ('balance', 'admin_balance') AND rc.value > 0
AND NOT rc.threshold_exempt AND rc.source = 'admin'`

// ListRefundableRecharges shows exact original credits and the state of their
// rebate settlement. An absent historical link is an explicit unknown state.
func (r *affiliateRepository) ListRefundableRecharges(ctx context.Context, userID int64, page, pageSize int) ([]service.RefundableRecharge, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	client := clientFromContext(ctx, r.client)
	var total int64
	if err := scanSingleRow(ctx, client, `SELECT COUNT(*) FROM redeem_codes rc WHERE `+manualRefundEligibleSourceSQL, []any{userID}, &total); err != nil {
		return nil, 0, err
	}
	rows, err := client.QueryContext(ctx, `SELECT rc.id, rc.type, rc.value::double precision,
COALESCE(br.refunded_amount,0)::double precision,
GREATEST(rc.value-COALESCE(br.refunded_amount,0),0)::double precision,
rc.used_at, COALESCE(rc.notes,''), po.id, COALESCE(po.status,''), po.matches, po.owner, COALESCE(po.kind,''),
COALESCE(br.rebate_state,'unknown'),
ac.cnt, ac.amount::double precision, ac.valid,
EXISTS(SELECT 1 FROM payment_audit_logs pa WHERE pa.order_id=po.id::text AND pa.action='AFFILIATE_REBATE_SKIPPED'),
EXISTS(SELECT 1 FROM manual_balance_refunds mf WHERE mf.source_redeem_code_id=rc.id AND mf.payment_order_id=po.id)
FROM redeem_codes rc
LEFT JOIN balance_recharge_records br ON br.redeem_code_id=rc.id
LEFT JOIN LATERAL (
    SELECT MIN(id) AS id, MAX(status) AS status, COUNT(*) AS matches, MIN(user_id) AS owner, MAX(order_type) AS kind
    FROM payment_orders WHERE recharge_code=rc.code
) po ON TRUE
LEFT JOIN LATERAL (
    SELECT COUNT(*) AS cnt, COALESCE(SUM(amount),0) AS amount,
        COUNT(DISTINCT user_id)=1 AND BOOL_AND(source_user_id IS NOT NULL AND source_user_id=rc.used_by AND amount>0) AS valid
    FROM user_affiliate_ledger WHERE action='accrue'
      AND (source_redeem_code_id=rc.id OR (po.matches=1 AND source_order_id=po.id))
) ac ON TRUE
WHERE `+manualRefundEligibleSourceSQL+`
ORDER BY rc.used_at DESC NULLS LAST, rc.id DESC LIMIT $2 OFFSET $3`, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("list original balance recharges: %w", err)
	}
	defer func() { _ = rows.Close() }()
	items := make([]service.RefundableRecharge, 0)
	for rows.Next() {
		var item service.RefundableRecharge
		var usedAt sql.NullTime
		var orderID sql.NullInt64
		var orderStatus, orderKind, state string
		var orderOwner sql.NullInt64
		var matches, count int64
		var originalRebate float64
		var valid sql.NullBool
		var skipped, manualOrderRefund bool
		if err := rows.Scan(&item.ID, &item.Type, &item.Amount, &item.RefundedAmount, &item.RefundableAmount,
			&usedAt, &item.Notes, &orderID, &orderStatus, &matches, &orderOwner, &orderKind, &state, &count, &originalRebate, &valid, &skipped, &manualOrderRefund); err != nil {
			return nil, 0, err
		}
		if usedAt.Valid {
			item.UsedAt = &usedAt.Time
		}
		if orderID.Valid && matches == 1 {
			item.PaymentOrderID = &orderID.Int64
		}
		item.RebateStatus = manualRefundRebateStatus(state, count, valid.Bool, skipped)
		if item.RebateStatus == "known" || item.RebateStatus == "none" {
			item.RebateAmount = &originalRebate
		}
		item.Refundable = item.RefundableAmount > 0
		switch {
		case state == "pending":
			item.Refundable, item.BlockedReason = false, "rebate_pending"
		case matches > 1:
			item.Refundable, item.BlockedReason = false, "payment_source_ambiguous"
		case orderID.Valid && (!orderOwner.Valid || orderOwner.Int64 != userID || orderKind != "balance"):
			item.Refundable, item.BlockedReason = false, "payment_source_conflict"
		case orderID.Valid && orderStatus != "COMPLETED" && (orderStatus != "PARTIALLY_REFUNDED" || !manualOrderRefund):
			item.Refundable, item.BlockedReason = false, "payment_refund_conflict"
		case !item.Refundable:
			item.BlockedReason = "fully_refunded"
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func manualRefundRebateStatus(state string, accrualCount int64, valid, skipped bool) string {
	if state == "pending" {
		return "pending"
	}
	if accrualCount > 0 {
		if valid {
			return "known"
		}
		return "unknown"
	}
	if state == "resolved" || skipped {
		return "none"
	}
	return "unknown"
}

// RefundBalanceRecharge has a durable idempotency key independent of HTTP cache
// expiry. Its lock order is request, payment order, source, accruals, affiliate,
// then wallet, matching gateway settlement and affiliate thaw/transfer.
func (r *affiliateRepository) RefundBalanceRecharge(ctx context.Context, userID, sourceID int64, amount float64, requestID, notes string) (*service.ManualBalanceRefundResult, error) {
	if sourceID <= 0 {
		return nil, service.ErrManualRefundSourceRequired
	}
	if amount <= 0 || amount >= 1e12 || math.IsNaN(amount) || math.IsInf(amount, 0) || service.QuantizeUsageBillingAmount(amount) != amount {
		return nil, service.ErrManualRefundAmountInvalid
	}
	requestID = strings.TrimSpace(requestID)
	if requestID == "" || len(requestID) > 128 {
		return nil, service.ErrManualRefundRequestInvalid
	}
	result := &service.ManualBalanceRefundResult{}
	err := r.withTx(ctx, func(txCtx context.Context, client *dbent.Client) error {
		if _, err := client.ExecContext(txCtx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "manual-balance-refund:"+requestID); err != nil {
			return err
		}
		var existingUser, existingSource int64
		var existingAmount float64
		var existingNotes string
		err := scanSingleRow(txCtx, client, `SELECT user_id,source_redeem_code_id,amount::double precision,notes,rebate_status,rebate_amount::double precision
FROM manual_balance_refunds WHERE refund_request_id=$1`, []any{requestID}, &existingUser, &existingSource, &existingAmount, &existingNotes, &result.RebateStatus, &result.RebateAmount)
		if err == nil {
			if existingUser != userID || existingSource != sourceID || existingAmount != amount || existingNotes != notes {
				return service.ErrManualRefundConflict
			}
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		var code string
		if err := scanSingleRow(txCtx, client, `SELECT rc.code FROM redeem_codes rc WHERE rc.id=$2 AND `+manualRefundEligibleSourceSQL,
			[]any{userID, sourceID}, &code); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return service.ErrManualRefundSourceInvalid
			}
			return err
		}
		orderID, err := lockManualRefundPaymentOrder(txCtx, client, userID, sourceID, code)
		if err != nil {
			return err
		}
		var sourceAmount string
		// NO KEY UPDATE protects source fields while allowing settlement's
		// ledger foreign key to acquire KEY SHARE before releasing its source
		// snapshot lock. FOR UPDATE here would reverse those two locks.
		err = scanSingleRow(txCtx, client, `SELECT rc.value::text FROM redeem_codes rc WHERE rc.id=$2 AND rc.code=$3 AND `+manualRefundEligibleSourceSQL+` FOR NO KEY UPDATE`,
			[]any{userID, sourceID, code}, &sourceAmount)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return service.ErrManualRefundSourceInvalid
			}
			return err
		}
		if _, err := client.ExecContext(txCtx, `INSERT INTO balance_recharge_records(redeem_code_id,user_id,amount,rebate_state)
VALUES($1,$2,$3::numeric,'unknown') ON CONFLICT(redeem_code_id) DO NOTHING`, sourceID, userID, sourceAmount); err != nil {
			return err
		}
		var state, refunded, cumulative string
		var sourceValid, withinSource bool
		err = scanSingleRow(txCtx, client, `SELECT rebate_state,refunded_amount::text,(refunded_amount+$3::numeric)::text,
user_id=$2 AND amount=$4::numeric,refunded_amount+$3::numeric<=amount
FROM balance_recharge_records WHERE redeem_code_id=$1 FOR UPDATE`, []any{sourceID, userID, amount, sourceAmount}, &state, &refunded, &cumulative, &sourceValid, &withinSource)
		if err != nil {
			return err
		}
		if !sourceValid {
			return service.ErrManualRefundSourceInvalid
		}
		if state == "pending" {
			return service.ErrManualRefundPending
		}
		if !withinSource {
			return service.ErrManualRefundAmountInvalid
		}

		accrualIDs, inviterID, valid, err := lockManualRefundAccruals(txCtx, client, sourceID, orderID, userID)
		if err != nil {
			return err
		}
		var skipped bool
		if orderID != nil {
			if err := scanSingleRow(txCtx, client, `SELECT EXISTS(SELECT 1 FROM payment_audit_logs WHERE order_id=$1 AND action='AFFILIATE_REBATE_SKIPPED')`, []any{fmt.Sprint(*orderID)}, &skipped); err != nil {
				return err
			}
		}
		result.RebateStatus = manualRefundRebateStatus(state, int64(len(accrualIDs)), valid, skipped)
		var target = "0"
		var frozen = "0"
		if result.RebateStatus == "known" {
			// Round the cumulative target, then subtract earlier recoveries. This
			// retains all rounding residue for the final full refund.
			err := scanSingleRow(txCtx, client, `SELECT GREATEST(
LEAST(SUM(amount),ROUND(SUM(amount)*$2::numeric/$3::numeric,8))-
COALESCE((SELECT SUM(rebate_amount) FROM manual_balance_refunds WHERE source_redeem_code_id=$4 AND rebate_status='known'),0),0)::text
FROM user_affiliate_ledger WHERE id=ANY($1::bigint[])`, []any{pq.Array(accrualIDs), cumulative, sourceAmount, sourceID}, &target)
			if err != nil {
				return err
			}
			// Lock the account before the wallet, while the original ledger rows
			// remain locked against concurrent thaw and transfer.
			var lockedID int64
			if err := scanSingleRow(txCtx, client, `SELECT user_id FROM user_affiliates WHERE user_id=$1 FOR UPDATE`, []any{inviterID}, &lockedID); err != nil {
				return fmt.Errorf("lock manual refund affiliate: %w", err)
			}
		}
		// Validate and retain the wallet lock before mutating either account.
		// This also keeps a rejected refund harmless inside a caller-owned tx.
		var walletSufficient bool
		err = scanSingleRow(txCtx, client, `SELECT balance >= $2::numeric FROM users WHERE id=$1 AND deleted_at IS NULL FOR UPDATE`, []any{userID, amount}, &walletSufficient)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && !walletSufficient) {
			return service.ErrManualRefundAmountInvalid
		}
		if err != nil {
			return err
		}
		if result.RebateStatus == "known" {
			if err := scanSingleRow(txCtx, client, `WITH allocations AS (
SELECT id, LEAST(amount-refunded_frozen_quota,
GREATEST($2::numeric-COALESCE(SUM(amount-refunded_frozen_quota) OVER(ORDER BY id ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING),0),0)) AS recovered
FROM user_affiliate_ledger WHERE id=ANY($1::bigint[]) AND frozen_until IS NOT NULL
), updated AS (
UPDATE user_affiliate_ledger l SET refunded_frozen_quota=l.refunded_frozen_quota+a.recovered,updated_at=NOW()
FROM allocations a WHERE l.id=a.id RETURNING a.recovered)
SELECT COALESCE(SUM(recovered),0)::text FROM updated`, []any{pq.Array(accrualIDs), target}, &frozen); err != nil {
				return fmt.Errorf("recover original frozen rebate: %w", err)
			}
			updated, err := client.ExecContext(txCtx, `UPDATE user_affiliates SET
aff_quota=aff_quota-($2::numeric-$3::numeric),aff_frozen_quota=aff_frozen_quota-$3::numeric,updated_at=NOW()
WHERE user_id=$1 AND aff_frozen_quota >= $3::numeric`, inviterID, target, frozen)
			if err != nil {
				return err
			}
			n, err := updated.RowsAffected()
			if err != nil {
				return err
			}
			if n != 1 {
				return fmt.Errorf("original frozen rebate is inconsistent for recharge %d", sourceID)
			}
			result.RebateAmount, err = strconv.ParseFloat(target, 64)
			if err != nil {
				return err
			}
		}

		principal, err := debitManualRefundWallet(txCtx, client, userID, orderID, amount, refunded, cumulative)
		if err != nil {
			return err
		}
		adjustment, err := service.GenerateRedeemCode()
		if err != nil {
			return err
		}
		var adjustmentID int64
		if err := scanSingleRow(txCtx, client, `INSERT INTO redeem_codes(code,type,value,status,used_by,used_at,notes,source)
VALUES($1,'admin_balance',-$2::numeric,'used',$3,NOW(),$4,'admin') RETURNING id`, []any{adjustment, amount, userID, notes}, &adjustmentID); err != nil {
			return fmt.Errorf("record manual balance adjustment: %w", err)
		}
		if _, err := client.ExecContext(txCtx, `INSERT INTO manual_balance_refunds
(refund_request_id,source_redeem_code_id,user_id,amount,rebate_amount,rebate_status,notes,adjustment_code_id,payment_order_id,online_principal_deducted)
VALUES($1,$2,$3,$4,$5::numeric,$6,$7,$8,$9,$10::numeric)`, requestID, sourceID, userID, amount, target, result.RebateStatus, notes, adjustmentID, nullableInt64Arg(orderID), principal); err != nil {
			return fmt.Errorf("record original recharge refund: %w", err)
		}
		if result.RebateStatus == "known" {
			operationID := fmt.Sprintf("%x", sha256.Sum256([]byte("manual-balance-refund:"+requestID)))
			if _, err := client.ExecContext(txCtx, `INSERT INTO user_affiliate_ledger
(user_id,action,amount,source_user_id,source_order_id,source_redeem_code_id,operation_id,balance_after,aff_quota_after,aff_frozen_quota_after,aff_history_quota_after,created_at,updated_at)
SELECT ua.user_id,'manual_refund_clawback',-$3::numeric,$2,$4,$5,$6,u.balance,ua.aff_quota,ua.aff_frozen_quota,ua.aff_history_quota,NOW(),NOW()
FROM user_affiliates ua JOIN users u ON u.id=ua.user_id WHERE ua.user_id=$1`, inviterID, userID, target, nullableInt64Arg(orderID), sourceID, operationID); err != nil {
				return fmt.Errorf("record manual affiliate recovery: %w", err)
			}
		}
		if _, err := client.ExecContext(txCtx, `UPDATE balance_recharge_records SET refunded_amount=$2::numeric,updated_at=NOW() WHERE redeem_code_id=$1`, sourceID, cumulative); err != nil {
			return err
		}
		if orderID != nil {
			if _, err := client.ExecContext(txCtx, `UPDATE payment_orders SET
status=CASE WHEN $2::numeric>=$3::numeric THEN 'REFUNDED' ELSE 'PARTIALLY_REFUNDED' END,
refund_amount=$2::numeric,refund_at=NOW(),refund_reason=$4,updated_at=NOW() WHERE id=$1`, *orderID, cumulative, sourceAmount, notes); err != nil {
				return err
			}
			if _, err := client.ExecContext(txCtx, `INSERT INTO payment_audit_logs(order_id,action,detail,operator)
VALUES($1,'MANUAL_BALANCE_REFUND',$2,'admin') ON CONFLICT(order_id,action) DO UPDATE SET detail=EXCLUDED.detail`,
				fmt.Sprint(*orderID), fmt.Sprintf("source_redeem_code_id=%d; refunded_amount=%s; rebate_status=%s; latest_request_id=%s", sourceID, cumulative, result.RebateStatus, requestID)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func lockManualRefundPaymentOrder(ctx context.Context, client *dbent.Client, userID, sourceID int64, code string) (*int64, error) {
	rows, err := client.QueryContext(ctx, `SELECT id,user_id,order_type,status FROM payment_orders WHERE recharge_code=$1 ORDER BY id FOR UPDATE`, code)
	if err != nil {
		return nil, err
	}
	var orderID *int64
	var owner int64
	var kind, status string
	ambiguous := false
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id, &owner, &kind, &status); err != nil {
			_ = rows.Close()
			return nil, err
		}
		if orderID != nil {
			ambiguous = true
		}
		orderID = &id
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if orderID == nil {
		return nil, nil
	}
	if ambiguous || owner != userID || kind != "balance" {
		return nil, service.ErrManualRefundConflict
	}
	if status == "COMPLETED" {
		return orderID, nil
	}
	if status == "PARTIALLY_REFUNDED" {
		var own bool
		if err := scanSingleRow(ctx, client, `SELECT EXISTS(SELECT 1 FROM manual_balance_refunds WHERE source_redeem_code_id=$1 AND payment_order_id=$2)`, []any{sourceID, *orderID}, &own); err != nil {
			return nil, err
		}
		if own {
			return orderID, nil
		}
	}
	return nil, service.ErrManualRefundPending
}

func lockManualRefundAccruals(ctx context.Context, client *dbent.Client, sourceID int64, orderID *int64, userID int64) ([]int64, int64, bool, error) {
	rows, err := client.QueryContext(ctx, `SELECT id,user_id,source_user_id,amount>0 FROM user_affiliate_ledger
WHERE action='accrue' AND (source_redeem_code_id=$1 OR ($2::bigint IS NOT NULL AND source_order_id=$2)) ORDER BY id FOR UPDATE`, sourceID, nullableInt64Arg(orderID))
	if err != nil {
		return nil, 0, false, err
	}
	defer func() { _ = rows.Close() }()
	ids := make([]int64, 0)
	var inviterID int64
	valid := true
	for rows.Next() {
		var id, inviter int64
		var invitee sql.NullInt64
		var positive bool
		if err := rows.Scan(&id, &inviter, &invitee, &positive); err != nil {
			return nil, 0, false, err
		}
		if !invitee.Valid || invitee.Int64 != userID || !positive || (len(ids) > 0 && inviterID != inviter) {
			valid = false
		}
		ids = append(ids, id)
		inviterID = inviter
	}
	return ids, inviterID, valid, rows.Err()
}

func debitManualRefundWallet(ctx context.Context, client *dbent.Client, userID int64, orderID *int64, amount float64, previous, cumulative string) (string, error) {
	var principal string
	err := scanSingleRow(ctx, client, `WITH wallet AS (
SELECT id,balance,gift_balance,online_principal,
LEAST(online_principal,GREATEST(
LEAST(COALESCE((SELECT principal FROM online_principal_recharges WHERE order_id=$2 AND user_id=$1),0),$5::numeric)-
LEAST(COALESCE((SELECT principal FROM online_principal_recharges WHERE order_id=$2 AND user_id=$1),0),$4::numeric),0)) AS paid
FROM users WHERE id=$1 AND deleted_at IS NULL AND balance >= $3::numeric FOR UPDATE
), updated AS (
UPDATE users u SET balance=w.balance-$3::numeric,
gift_balance=LEAST(w.gift_balance,GREATEST(w.balance-$3::numeric,0)),
online_principal=w.online_principal-w.paid,updated_at=NOW()
FROM wallet w WHERE u.id=w.id RETURNING w.online_principal-u.online_principal AS paid)
SELECT paid::text FROM updated`, []any{userID, nullableInt64Arg(orderID), amount, previous, cumulative}, &principal)
	if errors.Is(err, sql.ErrNoRows) {
		return "", service.ErrManualRefundAmountInvalid
	}
	return principal, err
}

// AccrueQuotaForRecharge persists the exact source before the settlement is
// marked resolved by the caller. Holding that source row excludes late issuance
// after a refund or another settlement attempt.
func (r *affiliateRepository) AccrueQuotaForRecharge(ctx context.Context, inviterID, inviteeID int64, amount float64, freezeHours int, sourceID int64) (bool, error) {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) || amount >= 1e12 || service.QuantizeUsageBillingAmount(amount) != amount {
		return false, service.ErrManualRefundAmountInvalid
	}
	var applied bool
	err := r.withTx(ctx, func(txCtx context.Context, client *dbent.Client) error {
		var state string
		var owner int64
		var refunded bool
		err := scanSingleRow(txCtx, client, `SELECT user_id,rebate_state,refunded_amount>0 FROM balance_recharge_records WHERE redeem_code_id=$1 FOR UPDATE`, []any{sourceID}, &owner, &state, &refunded)
		if errors.Is(err, sql.ErrNoRows) {
			return service.ErrManualRefundSourceInvalid
		}
		if err != nil {
			return err
		}
		if owner != inviteeID || state != "pending" || refunded {
			return service.ErrManualRefundConflict
		}
		var duplicate bool
		if err := scanSingleRow(txCtx, client, `SELECT EXISTS(SELECT 1 FROM user_affiliate_ledger WHERE source_redeem_code_id=$1 AND action='accrue')`, []any{sourceID}, &duplicate); err != nil {
			return err
		}
		if duplicate {
			return nil
		}
		updated, err := client.ExecContext(txCtx, `UPDATE user_affiliates SET
aff_quota=aff_quota+CASE WHEN $3>0 THEN 0 ELSE $2::numeric END,
aff_frozen_quota=aff_frozen_quota+CASE WHEN $3>0 THEN $2::numeric ELSE 0 END,
aff_history_quota=aff_history_quota+$2::numeric,updated_at=NOW() WHERE user_id=$1`, inviterID, amount, freezeHours)
		if err != nil {
			return err
		}
		n, err := updated.RowsAffected()
		if err != nil || n == 0 {
			return err
		}
		_, err = client.ExecContext(txCtx, `INSERT INTO user_affiliate_ledger(user_id,action,amount,source_user_id,source_redeem_code_id,frozen_until,created_at,updated_at)
VALUES($1,'accrue',$2,$3,$4,CASE WHEN $5>0 THEN NOW()+make_interval(hours=>$5) ELSE NULL END,NOW(),NOW())`, inviterID, amount, inviteeID, sourceID, freezeHours)
		if err != nil {
			return err
		}
		applied = true
		return nil
	})
	return applied, err
}
