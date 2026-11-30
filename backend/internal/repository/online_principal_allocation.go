package repository

import (
	"context"
	"database/sql"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/shopspring/decimal"
)

// onlinePrincipalSpent attributes a debit against the pre-debit wallet.
// Unverified funds are spent first; overdraft never creates paid principal.
func onlinePrincipalSpent(balance, principal, debit decimal.Decimal) decimal.Decimal {
	available := decimal.Max(balance, decimal.Zero)
	paid := decimal.Min(decimal.Max(principal, decimal.Zero), available)
	return decimal.Min(paid, decimal.Max(decimal.Zero, debit.Sub(available.Sub(paid))))
}

func recordPrincipalAllocation(ctx context.Context, tx *sql.Tx, userID, keyID int64, requestID string, amount decimal.Decimal) error {
	if !amount.IsPositive() {
		return nil
	}
	_, err := tx.ExecContext(ctx, "INSERT INTO online_principal_allocations(user_id,api_key_id,request_id,amount) VALUES($1,$2,$3,$4)", userID, keyID, requestID, amount)
	return err
}

func allocateLockedPrincipal(ctx context.Context, tx *sql.Tx, userID, keyID int64, requestID string, debit float64) error {
	var balance, principal decimal.Decimal
	if err := tx.QueryRowContext(ctx, "SELECT balance,online_principal FROM users WHERE id=$1 AND deleted_at IS NULL FOR UPDATE", userID).Scan(&balance, &principal); err != nil {
		if err == sql.ErrNoRows {
			return service.ErrUserNotFound
		}
		return err
	}
	return recordPrincipalAllocation(ctx, tx, userID, keyID, requestID, onlinePrincipalSpent(balance, principal, usageBillingAmount(debit)))
}

// Legacy holds have no proven principal. Restores and captures run within the
// same idempotent billing transaction as unfreezing the wallet.
func settlePrincipalHold(ctx context.Context, tx *sql.Tx, userID, keyID int64, holdID, captureID string, held, actual float64) error {
	var principal decimal.Decimal
	err := tx.QueryRowContext(ctx, "SELECT amount FROM online_principal_allocations WHERE user_id=$1 AND api_key_id=$2 AND request_id=$3", userID, keyID, holdID).Scan(&principal)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	spent := onlinePrincipalSpent(decimal.NewFromFloat(held), principal, decimal.NewFromFloat(actual))
	if err := recordPrincipalAllocation(ctx, tx, userID, keyID, captureID, spent); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE users SET online_principal=online_principal+$1 WHERE id=$2", principal.Sub(spent), userID)
	return err
}
