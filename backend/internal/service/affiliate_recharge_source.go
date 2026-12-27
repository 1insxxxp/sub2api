package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"entgo.io/ent/dialect"
	dbent "github.com/Wei-Shaw/sub2api/ent"
)

const (
	BalanceRechargeRebatePending  = "pending"
	BalanceRechargeRebateResolved = "resolved"
	BalanceRechargeRebateUnknown  = "unknown"
)

// RegisterBalanceRecharge records the original wallet credit in the caller's
// transaction. Pending sources cannot be refunded before their rebate settles.
func RegisterBalanceRecharge(ctx context.Context, client *dbent.Client, redeemID, userID int64, amount float64, rebateState string) error {
	if client == nil || redeemID <= 0 || userID <= 0 || amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) || roundTo(amount, 8) <= 0 {
		return errors.New("invalid balance recharge source")
	}
	switch rebateState {
	case BalanceRechargeRebatePending, BalanceRechargeRebateResolved, BalanceRechargeRebateUnknown:
	default:
		return errors.New("invalid balance recharge rebate state")
	}
	if tx := dbent.TxFromContext(ctx); tx != nil {
		client = tx.Client()
	}
	_, err := client.ExecContext(ctx, `INSERT INTO balance_recharge_records
		(redeem_code_id, user_id, amount, rebate_state, refunded_amount, created_at, updated_at)
		VALUES ($1, $2, $3, $4, 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`, redeemID, userID, roundTo(amount, 8), rebateState)
	if err != nil {
		return fmt.Errorf("register balance recharge source: %w", err)
	}
	return nil
}

// ResolveBalanceRecharge must share the rebate transaction, so a failed rebate
// write cannot make an unsettled source look like a confirmed zero rebate.
func ResolveBalanceRecharge(ctx context.Context, client *dbent.Client, redeemID int64) error {
	if client == nil || redeemID <= 0 {
		return errors.New("invalid balance recharge source")
	}
	if tx := dbent.TxFromContext(ctx); tx != nil {
		client = tx.Client()
	}
	result, err := client.ExecContext(ctx, `UPDATE balance_recharge_records
		SET rebate_state = 'resolved', updated_at = CURRENT_TIMESTAMP
		WHERE redeem_code_id = $1 AND rebate_state = 'pending'`, redeemID)
	if err != nil {
		return fmt.Errorf("resolve balance recharge source: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read balance recharge resolution: %w", err)
	}
	if changed == 0 {
		return errors.New("balance recharge source is not pending")
	}
	return nil
}

// ProcessBalanceRechargeRebate serializes late rebate delivery with manual
// refunds. The source row, actual rebate and resolution are committed together.
// Calling it again for a resolved source does not grant another rebate.
func (s *AffiliateService) ProcessBalanceRechargeRebate(ctx context.Context, client *dbent.Client, redeemID, userID int64, amount float64, tierAware bool) (float64, error) {
	if client == nil {
		return 0, errors.New("balance recharge database unavailable")
	}
	if tx := dbent.TxFromContext(ctx); tx != nil {
		client = tx.Client()
	}
	// Persist the first calculation decision before opening our settlement
	// transaction. A rolled-back accrual must not switch flat/tier semantics
	// when a later HTTP request or background worker retries it.
	tierAware, err := persistBalanceRechargeRebateMode(ctx, client, redeemID, userID, amount, tierAware)
	if err != nil {
		return 0, err
	}
	if tx := dbent.TxFromContext(ctx); tx != nil {
		return s.processBalanceRechargeRebate(ctx, tx.Client(), redeemID, userID, amount, tierAware)
	}
	tx, err := client.Tx(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin balance recharge rebate: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	txCtx := dbent.NewTxContext(ctx, tx)
	rebate, err := s.processBalanceRechargeRebate(txCtx, tx.Client(), redeemID, userID, amount, tierAware)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit balance recharge rebate: %w", err)
	}
	return rebate, nil
}

func persistBalanceRechargeRebateMode(ctx context.Context, client *dbent.Client, redeemID, userID int64, amount float64, tierAware bool) (bool, error) {
	rows, err := client.QueryContext(ctx, `UPDATE balance_recharge_records
		SET rebate_tier_aware = COALESCE(rebate_tier_aware, $4), updated_at = CURRENT_TIMESTAMP
		WHERE redeem_code_id = $1 AND user_id = $2 AND amount = $3
		AND rebate_state = 'pending' AND refunded_amount = 0
		RETURNING rebate_tier_aware`, redeemID, userID, amount, tierAware)
	if err != nil {
		return false, fmt.Errorf("persist balance recharge rebate mode: %w", err)
	}
	defer func() { _ = rows.Close() }()
	if rows.Next() {
		if err := rows.Scan(&tierAware); err != nil {
			return false, fmt.Errorf("read balance recharge rebate mode: %w", err)
		}
	}
	return tierAware, rows.Err()
}

func (s *AffiliateService) processBalanceRechargeRebate(ctx context.Context, client *dbent.Client, redeemID, userID int64, amount float64, tierAware bool) (float64, error) {
	query := `SELECT user_id, amount, rebate_state, refunded_amount
		FROM balance_recharge_records WHERE redeem_code_id = $1`
	if client.Driver().Dialect() == dialect.Postgres {
		query += " FOR UPDATE"
	}
	rows, err := client.QueryContext(ctx, query, redeemID)
	if err != nil {
		return 0, fmt.Errorf("lock balance recharge source: %w", err)
	}
	var sourceUserID int64
	var sourceAmount, refundedAmount float64
	var state string
	if !rows.Next() {
		err := rows.Err()
		_ = rows.Close()
		if err != nil {
			return 0, fmt.Errorf("read balance recharge source: %w", err)
		}
		return 0, fmt.Errorf("balance recharge source: %w", sql.ErrNoRows)
	}
	err = rows.Scan(&sourceUserID, &sourceAmount, &state, &refundedAmount)
	err = errors.Join(err, rows.Close())
	if err != nil {
		return 0, fmt.Errorf("read balance recharge source: %w", err)
	}
	if sourceUserID != userID || sourceAmount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) || roundTo(sourceAmount, 8) != roundTo(amount, 8) {
		return 0, errors.New("balance recharge source does not match the original credit")
	}
	if state == BalanceRechargeRebateResolved {
		return 0, nil
	}
	if state != BalanceRechargeRebatePending || refundedAmount != 0 {
		return 0, errors.New("balance recharge rebate requires manual review")
	}

	var rebate float64
	if tierAware {
		if _, err := client.ExecContext(ctx, "SAVEPOINT balance_recharge_rebate"); err != nil {
			return 0, fmt.Errorf("create balance recharge rebate savepoint: %w", err)
		}
		rebate, err = s.AccrueTierAwareInviteRebateForRecharge(ctx, userID, sourceAmount, redeemID)
		if err != nil {
			if _, rollbackErr := client.ExecContext(ctx, "ROLLBACK TO SAVEPOINT balance_recharge_rebate"); rollbackErr != nil {
				return 0, fmt.Errorf("rollback tier-aware balance recharge rebate: %w", rollbackErr)
			}
			if _, releaseErr := client.ExecContext(ctx, "RELEASE SAVEPOINT balance_recharge_rebate"); releaseErr != nil {
				return 0, fmt.Errorf("release balance recharge rebate savepoint after tier failure: %w", releaseErr)
			}
			return 0, fmt.Errorf("accrue tier-aware balance recharge rebate: %w", err)
		}
		if _, err := client.ExecContext(ctx, "RELEASE SAVEPOINT balance_recharge_rebate"); err != nil {
			return 0, fmt.Errorf("release balance recharge rebate savepoint: %w", err)
		}
	}
	if !tierAware {
		rebate, err = s.AccrueInviteRebateForRecharge(ctx, userID, sourceAmount, redeemID)
	}
	if err != nil {
		return 0, fmt.Errorf("accrue balance recharge rebate: %w", err)
	}
	if err := ResolveBalanceRecharge(ctx, client, redeemID); err != nil {
		return 0, err
	}
	return rebate, nil
}
