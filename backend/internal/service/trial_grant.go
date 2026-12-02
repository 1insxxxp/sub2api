package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// TrialSQLExecutor supports both SQL and Ent transactions. Callers must hold
// the target wallet row lock until the grant and its application commit.
type TrialSQLExecutor interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func trialQueryRow(ctx context.Context, q TrialSQLExecutor, query string, args []any, dest ...any) error {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	return scanRiskRow(rows, dest...)
}

// GrantSupportTrial is the shared lifetime-idempotent gift credit operation.
// It never commits, invalidates caches or produces paid-recharge eligibility.
// Existing pending applications require an explicitly authorized internal call.
func GrantSupportTrial(ctx context.Context, q TrialSQLExecutor, userID, actorID int64, amount int) (*UserSupportTrial, float64, error) {
	return grantSupportTrial(ctx, q, userID, actorID, amount, false)
}

// grantSupportTrial allows a pending application only after the caller has
// authorized automatic approval or administrator review in the same transaction.
// Callers must hold the wallet row lock before the application row is locked.
func grantSupportTrial(ctx context.Context, q TrialSQLExecutor, userID, actorID int64, amount int, reviewAuthorized bool) (*UserSupportTrial, float64, error) {
	if userID <= 0 || actorID <= 0 || amount < 1 || amount > 1000 {
		return nil, 0, ErrUserSupportInvalidAccount
	}
	result := &UserSupportTrial{Status: "already_received", Amount: amount}
	var ledgerID int64
	err := trialQueryRow(ctx, q, `SELECT amount::integer,granted_at,legacy FROM support_trial_grants WHERE user_id=$1`, []any{userID}, &result.Amount, &result.GrantedAt, &result.Legacy)
	if errors.Is(err, sql.ErrNoRows) {
		err = trialQueryRow(ctx, q, `SELECT id,COALESCE(used_at,created_at) FROM redeem_codes
            WHERE used_by=$1 AND type='admin_balance' AND status='used' AND value=15 ORDER BY id ASC LIMIT 1`, []any{userID}, &ledgerID, &result.GrantedAt)
		if err == nil {
			result.Legacy = true
			result.Amount = 15
		}
		if errors.Is(err, sql.ErrNoRows) {
			var status string
			err = trialQueryRow(ctx, q, `SELECT status,amount FROM onsite_trial_applications WHERE user_id=$1 FOR UPDATE`, []any{userID}, &status, &amount)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return nil, 0, err
			}
			if status == "rejected" {
				return nil, 0, infraerrors.Conflict("TRIAL_REJECTED", "试吃申请已被拒绝，请联系管理员复核")
			}
			if status == "pending" && !reviewAuthorized {
				return nil, 0, infraerrors.Conflict("TRIAL_REVIEW_REQUIRED", "试吃申请正在审核，请等待审核结果")
			}
			result.Amount = amount
			code, codeErr := GenerateRedeemCode()
			if codeErr != nil {
				return nil, 0, codeErr
			}
			var balance float64
			err = trialQueryRow(ctx, q, `UPDATE users SET balance=balance+$2,
                gift_balance=LEAST(gift_balance+$2,GREATEST(balance+$2,0)),updated_at=NOW()
                WHERE id=$1 AND deleted_at IS NULL AND status='active' AND gift_balance<=GREATEST(balance,0) RETURNING balance`, []any{userID, amount}, &balance)
			if err != nil {
				return nil, 0, err
			}
			err = trialQueryRow(ctx, q, `INSERT INTO redeem_codes(code,type,value,status,used_by,used_at,created_by,source,threshold_exempt,notes)
                VALUES($1,'balance',$2,'used',$3,NOW(),$4,'support_trial',TRUE,$5) RETURNING id,used_at`,
				[]any{code, amount, userID, actorID, fmt.Sprintf("测试额度-%d刀", amount)}, &ledgerID, &result.GrantedAt)
			result.Status = "granted"
		}
		if err != nil {
			return nil, 0, err
		}
		_, err = q.ExecContext(ctx, `INSERT INTO support_trial_grants(user_id,amount,operator_id,redeem_code_id,legacy,granted_at)
            VALUES($1,$2,$3,$4,$5,$6)`, userID, result.Amount, actorID, ledgerID, result.Legacy, result.GrantedAt)
	}
	if err != nil {
		return nil, 0, err
	}
	_, err = q.ExecContext(ctx, `INSERT INTO onsite_trial_applications(user_id,email,status,amount,granted_at,legacy)
        SELECT id,email,'granted',$2,$3,$4 FROM users WHERE id=$1
        ON CONFLICT(user_id) DO UPDATE SET status='granted',amount=EXCLUDED.amount,
            granted_at=EXCLUDED.granted_at,legacy=EXCLUDED.legacy,updated_at=NOW()`, userID, result.Amount, result.GrantedAt, result.Legacy)
	if err != nil {
		return nil, 0, err
	}
	var balance float64
	err = trialQueryRow(ctx, q, `SELECT balance FROM users WHERE id=$1`, []any{userID}, &balance)
	return result, balance, err
}
