package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"entgo.io/ent/dialect"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

const (
	balanceRechargeRecoveryBatchSize = 50
	balanceRechargeRecoveryMinAge    = time.Minute
	balanceRechargeRecoveryTimeout   = 3 * time.Second
)

type pendingBalanceRecharge struct {
	id, userID int64
	amount     float64
	tierAware  sql.NullBool
	kind       string
}

// RecoverPendingBalanceRechargeRebates retries only credits registered by this
// feature. Unknown historical sources never acquire a guessed rebate here.
func (s *AffiliateService) RecoverPendingBalanceRechargeRebates(ctx context.Context, client *dbent.Client) error {
	if client == nil {
		return errors.New("balance recharge recovery database unavailable")
	}
	query := `SELECT br.redeem_code_id,br.user_id,br.amount,br.rebate_tier_aware,rc.type
		FROM balance_recharge_records br JOIN redeem_codes rc ON rc.id=br.redeem_code_id
		WHERE br.rebate_state='pending' AND br.created_at <= $1
		ORDER BY br.updated_at,br.redeem_code_id LIMIT $2`
	if client.Driver().Dialect() == dialect.Postgres {
		query += " FOR UPDATE OF br SKIP LOCKED"
	}
	rows, err := client.QueryContext(ctx, query, time.Now().UTC().Add(-balanceRechargeRecoveryMinAge), balanceRechargeRecoveryBatchSize)
	if err != nil {
		return fmt.Errorf("list pending balance recharge rebates: %w", err)
	}
	var sources []pendingBalanceRecharge
	for rows.Next() {
		var source pendingBalanceRecharge
		if err := rows.Scan(&source.id, &source.userID, &source.amount, &source.tierAware, &source.kind); err != nil {
			_ = rows.Close()
			return fmt.Errorf("read pending balance recharge rebate: %w", err)
		}
		sources = append(sources, source)
	}
	readErr := rows.Err()
	closeErr := rows.Close()
	if readErr != nil {
		return readErr
	}
	if closeErr != nil {
		return closeErr
	}

	var failures []error
	for _, source := range sources {
		if err := ctx.Err(); err != nil {
			return errors.Join(append(failures, err)...)
		}
		sourceCtx, cancel := context.WithTimeout(ctx, balanceRechargeRecoveryTimeout)
		// Rotate failures before any optional qualification work. A broken source
		// must not repeatedly occupy the front of every bounded batch.
		_, attemptErr := client.ExecContext(sourceCtx, `UPDATE balance_recharge_records
			SET updated_at=CURRENT_TIMESTAMP WHERE redeem_code_id=$1 AND rebate_state='pending'`, source.id)
		if attemptErr == nil {
			tierAware := source.tierAware.Bool
			if !source.tierAware.Valid {
				if source.kind == AdjustmentTypeAdminBalance {
					tierAware = true
				} else {
					tierAware = s.prepareRecoveredRedeemRebate(sourceCtx, source.userID)
				}
			}
			_, attemptErr = s.ProcessBalanceRechargeRebate(sourceCtx, client, source.id, source.userID, source.amount, tierAware)
		}
		cancel()
		if attemptErr != nil {
			failures = append(failures, fmt.Errorf("recover balance recharge %d: %w", source.id, attemptErr))
		}
	}
	return errors.Join(failures...)
}

// Match the ordinary redemption path when a process stopped before it could
// persist its first tier/flat decision. Admin recharge always requests tier.
func (s *AffiliateService) prepareRecoveredRedeemRebate(ctx context.Context, userID int64) bool {
	if s == nil || !s.IsEnabled(ctx) {
		return false
	}
	if err := s.ReconcilePendingAffiliateQualifications(ctx); err != nil {
		logger.LegacyPrintf("service.affiliate", "pending recharge qualification reconcile failed for user %d: %v", userID, err)
		return false
	}
	if err := s.ReconcileInviteeQualification(ctx, userID); err != nil {
		logger.LegacyPrintf("service.affiliate", "pending recharge invitee qualification reconcile failed for user %d: %v", userID, err)
		return false
	}
	return true
}
