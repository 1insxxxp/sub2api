package repository

import (
	"context"
	"database/sql"
	"fmt"
	"math"

	dbent "github.com/Wei-Shaw/sub2api/ent"
)

// ClawbackRefund applies one successful order refund to its original rebate.
// The payment flow currently allows at most one successful refund per order.
// Both the ledger and balance changes participate in the caller's transaction.
func (r *affiliateRepository) ClawbackRefund(ctx context.Context, orderID, inviteeID int64, orderAmount, refundAmount float64) (string, error) {
	if orderID <= 0 || inviteeID <= 0 || math.IsNaN(orderAmount) || math.IsInf(orderAmount, 0) || math.IsNaN(refundAmount) || math.IsInf(refundAmount, 0) || orderAmount <= 0 || refundAmount <= 0 || refundAmount > orderAmount {
		return "", fmt.Errorf("invalid affiliate refund amount or order")
	}
	result := "none"
	err := r.withTx(ctx, func(ctx context.Context, client *dbent.Client) error {
		// Match the existing thaw and transfer lock order: accrual rows first,
		// then the affiliate account. ORDER BY avoids competing clawbacks
		// acquiring multiple accrual rows in different orders.
		rows, err := client.QueryContext(ctx, `SELECT user_id, source_user_id FROM user_affiliate_ledger
WHERE action = 'accrue' AND source_order_id = $1 ORDER BY id FOR UPDATE`, orderID)
		if err != nil {
			return fmt.Errorf("lock original affiliate accrual: %w", err)
		}
		var inviterID int64
		var count int
		ambiguous := false
		for rows.Next() {
			var userID int64
			var source sql.NullInt64
			if err := rows.Scan(&userID, &source); err != nil {
				_ = rows.Close()
				return err
			}
			if !source.Valid || source.Int64 != inviteeID || (count > 0 && inviterID != userID) {
				ambiguous = true
			}
			inviterID = userID
			count++
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
		if ambiguous {
			result = "ambiguous"
			return nil
		}
		if count == 0 {
			rows, err = client.QueryContext(ctx, `SELECT EXISTS (
                SELECT 1 FROM user_affiliate_ledger
                WHERE action = 'accrue' AND source_user_id = $1 AND source_order_id IS NULL
            ) OR EXISTS (
                SELECT 1 FROM payment_audit_logs WHERE order_id = $2 AND action = 'AFFILIATE_REBATE_APPLIED'
            )`, inviteeID, fmt.Sprint(orderID))
			if err != nil {
				return fmt.Errorf("inspect unidentified affiliate accrual: %w", err)
			}
			var unknown bool
			if rows.Next() {
				err = rows.Scan(&unknown)
			} else if rows.Err() != nil {
				err = rows.Err()
			} else {
				err = sql.ErrNoRows
			}
			_ = rows.Close()
			if err != nil {
				return err
			}
			if unknown {
				result = "ambiguous"
			}
			return nil
		}
		rows, err = client.QueryContext(ctx, `SELECT EXISTS (SELECT 1 FROM user_affiliate_ledger WHERE action = 'refund_clawback' AND source_order_id = $1)`, orderID)
		if err != nil {
			return err
		}
		var already bool
		if rows.Next() {
			err = rows.Scan(&already)
		} else if rows.Err() != nil {
			err = rows.Err()
		} else {
			err = sql.ErrNoRows
		}
		_ = rows.Close()
		if err != nil {
			return err
		}
		if already {
			result = "recovered"
			return nil
		}

		// PostgreSQL numeric arithmetic keeps money at eight decimal places;
		// full refunds recover the exact persisted accrual amount.
		rows, err = client.QueryContext(ctx, `SELECT LEAST(SUM(amount), ROUND(SUM(amount) * $2::numeric / $3::numeric, 8))::text
FROM user_affiliate_ledger WHERE action = 'accrue' AND source_order_id = $1`, orderID, refundAmount, orderAmount)
		if err != nil {
			return fmt.Errorf("calculate affiliate refund: %w", err)
		}
		var target string
		if rows.Next() {
			err = rows.Scan(&target)
		} else if rows.Err() != nil {
			err = rows.Err()
		} else {
			err = sql.ErrNoRows
		}
		_ = rows.Close()
		if err != nil {
			return err
		}

		// Allocate the refund across original still-frozen rows, retaining the
		// original amount for audit. Any remainder comes from available quota.
		rows, err = client.QueryContext(ctx, `WITH allocations AS (
    SELECT id, LEAST(amount - refunded_frozen_quota,
        GREATEST($2::numeric - COALESCE(SUM(amount - refunded_frozen_quota) OVER
            (ORDER BY id ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING), 0), 0)) AS recovered
    FROM user_affiliate_ledger
    WHERE action = 'accrue' AND source_order_id = $1 AND frozen_until IS NOT NULL
), updated AS (
    UPDATE user_affiliate_ledger l SET refunded_frozen_quota = l.refunded_frozen_quota + a.recovered, updated_at = NOW()
    FROM allocations a WHERE l.id = a.id RETURNING a.recovered
)
SELECT COALESCE(SUM(recovered), 0)::text FROM updated`, orderID, target)
		if err != nil {
			return fmt.Errorf("recover frozen affiliate quota: %w", err)
		}
		var frozen string
		if rows.Next() {
			err = rows.Scan(&frozen)
		} else if rows.Err() != nil {
			err = rows.Err()
		} else {
			err = sql.ErrNoRows
		}
		_ = rows.Close()
		if err != nil {
			return err
		}
		updated, err := client.ExecContext(ctx, `UPDATE user_affiliates SET
    aff_quota = aff_quota - ($2::numeric - $3::numeric),
    aff_frozen_quota = aff_frozen_quota - $3::numeric,
    updated_at = NOW()
WHERE user_id = $1 AND aff_frozen_quota >= $3::numeric`, inviterID, target, frozen)
		if err != nil {
			return fmt.Errorf("recover affiliate quota: %w", err)
		}
		n, err := updated.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return fmt.Errorf("affiliate frozen quota inconsistent for order %d", orderID)
		}
		_, err = client.ExecContext(ctx, `INSERT INTO user_affiliate_ledger
(user_id, action, amount, source_user_id, source_order_id, balance_after, aff_quota_after, aff_frozen_quota_after, aff_history_quota_after, created_at, updated_at)
SELECT ua.user_id, 'refund_clawback', -$3::numeric, $2, $1, u.balance, ua.aff_quota, ua.aff_frozen_quota, ua.aff_history_quota, NOW(), NOW()
FROM user_affiliates ua JOIN users u ON u.id = ua.user_id WHERE ua.user_id = $4`, orderID, inviteeID, target, inviterID)
		if err != nil {
			return fmt.Errorf("record affiliate refund: %w", err)
		}
		result = "recovered"
		return nil
	})
	return result, err
}
