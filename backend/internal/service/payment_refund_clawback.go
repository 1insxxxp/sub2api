package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
)

const refundClawbackPendingAction = "AFFILIATE_REFUND_CLAWBACK_PENDING"
const refundClawbackAmbiguousAction = "AFFILIATE_REFUND_CLAWBACK_REQUIRES_REVIEW"

type refundClawbackRepository interface {
	ClawbackRefund(context.Context, int64, int64, float64, float64) (string, error)
}

type refundClawbackEvent struct {
	UserID       int64   `json:"user_id"`
	OrderAmount  float64 `json:"order_amount"`
	RefundAmount float64 `json:"refund_amount"`
}

// A claim is committed before work starts, so another process can make progress
// even if this worker times out or crashes. All recovery work must complete
// before the lease expires.
const refundReconcileLease = 2 * time.Minute
const refundReconcileWorkTimeout = time.Minute

func claimRefundReconcile(ctx context.Context, client *dbent.Client, id int64) (bool, error) {
	now := time.Now().UTC()
	result, err := client.ExecContext(ctx, `INSERT INTO payment_refund_reconcile_schedule (audit_id, last_claimed_at, lease_until)
        VALUES ($1,$2,$3) ON CONFLICT (audit_id) DO UPDATE
        SET last_claimed_at=excluded.last_claimed_at, lease_until=excluded.lease_until
        WHERE payment_refund_reconcile_schedule.lease_until <= $2`, id, now, now.Add(refundReconcileLease))
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

// queueRefundClawback creates durable work in the same transaction as the
// terminal refund. A failed immediate attempt is rolled back to its savepoint,
// leaving the event available for a later retry without retrying the gateway.
func (s *PaymentService) queueRefundClawback(ctx context.Context, client *dbent.Client, p *RefundPlan) error {
	var repo refundClawbackRepository
	var ok bool
	if s.affiliateService != nil && s.affiliateService.repo != nil {
		repo, ok = s.affiliateService.repo.(refundClawbackRepository)
	}
	payload, err := json.Marshal(refundClawbackEvent{UserID: p.Order.UserID, OrderAmount: p.Order.Amount, RefundAmount: math.Min(p.RefundAmount, p.Order.Amount)})
	if err != nil {
		return fmt.Errorf("marshal refund clawback: %w", err)
	}
	event, err := client.PaymentAuditLog.Create().SetOrderID(strconv.FormatInt(p.OrderID, 10)).SetAction(refundClawbackPendingAction).SetDetail(string(payload)).SetOperator("system").Save(ctx)
	if err != nil {
		return fmt.Errorf("queue refund clawback: %w", err)
	}
	if !ok {
		slog.Error("refund clawback repository unavailable", "orderID", p.OrderID)
		return nil
	}
	if err := withPaymentSavepoint(ctx, client, "affiliate_refund_clawback", func() error {
		return processRefundClawback(ctx, client, repo, event)
	}); err != nil {
		slog.Error("refund clawback deferred", "orderID", p.OrderID, "error", err)
	}
	return nil
}

func processRefundClawback(ctx context.Context, client *dbent.Client, repo refundClawbackRepository, event *dbent.PaymentAuditLog) error {
	var detail refundClawbackEvent
	if err := json.Unmarshal([]byte(event.Detail), &detail); err != nil {
		return fmt.Errorf("decode clawback event: %w", err)
	}
	orderID, err := strconv.ParseInt(event.OrderID, 10, 64)
	if err != nil {
		return fmt.Errorf("decode clawback order: %w", err)
	}
	result, err := repo.ClawbackRefund(ctx, orderID, detail.UserID, detail.OrderAmount, detail.RefundAmount)
	if err != nil {
		return err
	}
	switch result {
	case "recovered", "none":
	case "ambiguous":
		if _, err := client.PaymentAuditLog.Create().SetOrderID(event.OrderID).SetAction(refundClawbackAmbiguousAction).SetDetail(event.Detail).SetOperator("system").Save(ctx); err != nil {
			return fmt.Errorf("record ambiguous clawback: %w", err)
		}
	default:
		return fmt.Errorf("unknown refund clawback result %q", result)
	}
	if err := client.PaymentAuditLog.DeleteOneID(event.ID).Exec(ctx); err != nil {
		return fmt.Errorf("finish clawback event: %w", err)
	}
	return nil
}

// ReconcilePendingRefundClawbacks retries local work only; it never invokes a
// payment provider. The repository applies the debit idempotently per order.
func (s *PaymentService) ReconcilePendingRefundClawbacks(ctx context.Context) error {
	if s == nil || s.entClient == nil {
		return nil
	}
	if s.affiliateService == nil || s.affiliateService.repo == nil {
		return errors.New("affiliate repository unavailable for refund clawback")
	}
	repo, ok := s.affiliateService.repo.(refundClawbackRepository)
	if !ok {
		return errors.New("affiliate repository does not support refund clawback")
	}
	rows, err := s.entClient.QueryContext(ctx, `SELECT a.id FROM payment_audit_logs a
        LEFT JOIN payment_refund_reconcile_schedule s ON s.audit_id=a.id
        WHERE a.action=$1 AND (s.audit_id IS NULL OR s.lease_until <= $2)
        ORDER BY COALESCE(s.last_claimed_at, a.created_at), a.id LIMIT 100`, refundClawbackPendingAction, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("list refund clawbacks: %w", err)
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	var failures error
	for _, id := range ids {
		claimed, err := claimRefundReconcile(ctx, s.entClient, id)
		if err != nil {
			failures = errors.Join(failures, err)
			continue
		}
		if !claimed {
			continue
		}
		event, err := s.entClient.PaymentAuditLog.Get(ctx, id)
		if dbent.IsNotFound(err) {
			continue
		}
		if err != nil {
			failures = errors.Join(failures, err)
			continue
		}
		workCtx, cancel := context.WithTimeout(ctx, refundReconcileWorkTimeout)
		tx, err := s.entClient.Tx(workCtx)
		if err != nil {
			cancel()
			return errors.Join(failures, err)
		}
		txCtx := dbent.NewTxContext(workCtx, tx)
		err = processRefundClawback(txCtx, tx.Client(), repo, event)
		if err != nil {
			_ = tx.Rollback()
			cancel()
			failures = errors.Join(failures, fmt.Errorf("order %s: %w", event.OrderID, err))
			if ctx.Err() != nil {
				return failures
			}
			continue
		}
		if err := tx.Commit(); err != nil {
			failures = errors.Join(failures, fmt.Errorf("order %s: %w", event.OrderID, err))
		}
		cancel()
	}
	return failures
}

// ReconcileInFlightRefunds only revisits requests durably marked before gateway
// dispatch. It never initiates another refund.
func (s *PaymentService) ReconcileInFlightRefunds(ctx context.Context) error {
	if s == nil || s.entClient == nil {
		return nil
	}
	rows, err := s.entClient.QueryContext(ctx, `SELECT a.id FROM payment_audit_logs a
        JOIN payment_orders o ON CAST(o.id AS TEXT)=a.order_id
        LEFT JOIN payment_refund_reconcile_schedule s ON s.audit_id=a.id
        WHERE a.action=$1 AND a.created_at < $2 AND o.status=$3
          AND (s.audit_id IS NULL OR s.lease_until <= $4)
          AND NOT EXISTS (SELECT 1 FROM payment_audit_logs newer WHERE newer.order_id=a.order_id AND newer.action=a.action AND newer.id>a.id)
        ORDER BY COALESCE(s.last_claimed_at, a.created_at), a.id LIMIT 100`, "REFUND_DISPATCH_PREPARED", time.Now().Add(-2*time.Minute), OrderStatusRefundPending, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("list in-flight refunds: %w", err)
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	var failures error
	for _, eventID := range ids {
		claimed, err := claimRefundReconcile(ctx, s.entClient, eventID)
		if err != nil {
			failures = errors.Join(failures, err)
			continue
		}
		if !claimed {
			continue
		}
		workCtx, cancel := context.WithTimeout(ctx, refundReconcileWorkTimeout)
		err = s.reconcileInFlightRefund(workCtx, eventID)
		cancel()
		if err != nil {
			failures = errors.Join(failures, err)
		}
		if ctx.Err() != nil {
			return failures
		}
	}
	return failures
}

func (s *PaymentService) reconcileInFlightRefund(ctx context.Context, eventID int64) error {
	event, err := s.entClient.PaymentAuditLog.Get(ctx, eventID)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil
		}
		return err
	}
	id, err := strconv.ParseInt(event.OrderID, 10, 64)
	if err != nil {
		return err
	}
	o, latest, err := s.pendingRefundSnapshot(ctx, id)
	if err != nil {
		return err
	}
	if o.Status != OrderStatusRefundPending {
		return nil
	}
	if time.Since(latest.requestedAt) < 2*time.Minute {
		return nil
	}
	confirmed := false
	confirmation, err := s.entClient.PaymentAuditLog.Query().Where(paymentauditlog.OrderIDEQ(event.OrderID), paymentauditlog.ActionEQ("REFUND_GATEWAY_CONFIRMED")).First(ctx)
	if err != nil && !dbent.IsNotFound(err) {
		return err
	}
	if err == nil && latest.DispatchID != "" {
		var detail struct {
			DispatchID string `json:"dispatchID"`
		}
		if json.Unmarshal([]byte(confirmation.Detail), &detail) == nil {
			confirmed = detail.DispatchID == latest.DispatchID
		}
	}
	if o.PaymentTradeNo == "" || confirmed {
		plan := s.refundFinalizePlan(o)
		latest.applyTo(plan)
		_, err = s.finalizePendingRefundSuccess(ctx, plan)
	} else if latest.RefundID == "" {
		err = errors.New("refund ID unavailable; verify the gateway transaction manually")
	} else {
		_, err = s.QueryAndFinalizeRefund(ctx, id)
	}
	if err != nil {
		if !s.hasAuditLog(ctx, id, "REFUND_REQUIRES_MANUAL_REVIEW") {
			s.writeAuditLog(ctx, id, "REFUND_REQUIRES_MANUAL_REVIEW", "system", map[string]any{"detail": "Refund status could not be confirmed; verify with the gateway before retrying.", "error": err.Error()})
		}
		return fmt.Errorf("order %d: %w", id, err)
	}
	return nil
}
