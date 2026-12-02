//go:build unit

package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// Legacy entry points remain available to the existing refund regression tests.
func (s *PaymentService) finishRefund(ctx context.Context, p *RefundPlan, resp *payment.RefundResponse) (*RefundResult, error) {
	if err := validateRefundProviderResponse(resp); err != nil {
		return s.handleGwFail(ctx, p, err)
	}
	switch strings.TrimSpace(resp.Status) {
	case payment.ProviderStatusSuccess, payment.ProviderStatusRefunded:
		return s.markRefundOk(ctx, p)
	case payment.ProviderStatusPending:
		return s.markRefundPending(ctx, p, resp)
	default:
		return s.handleGwFail(ctx, p, fmt.Errorf("payment refund returned unknown status: %s", strings.TrimSpace(resp.Status)))
	}
}

func (s *PaymentService) latestRefundPendingDetail(ctx context.Context, oid int64) (refundPendingAuditDetail, error) {
	return latestRefundPendingDetail(ctx, s.entClient, oid)
}

func (s *PaymentService) handleGwFail(ctx context.Context, p *RefundPlan, gErr error) (*RefundResult, error) {
	if s.RollbackRefund(ctx, p, gErr) {
		s.restoreStatus(ctx, p)
		s.writeAuditLog(ctx, p.OrderID, "REFUND_GATEWAY_FAILED", "admin", map[string]any{"detail": psErrMsg(gErr)})
		return &RefundResult{Success: false, Warning: "gateway failed: " + psErrMsg(gErr) + ", rolled back"}, nil
	}
	now := time.Now()
	_, _ = s.entClient.PaymentOrder.UpdateOneID(p.OrderID).SetStatus(OrderStatusRefundFailed).SetFailedAt(now).SetFailedReason(psErrMsg(gErr)).Save(ctx)
	s.writeAuditLog(ctx, p.OrderID, "REFUND_FAILED", "admin", map[string]any{"detail": psErrMsg(gErr)})
	return nil, infraerrors.InternalServer("REFUND_FAILED", psErrMsg(gErr))
}

func (s *PaymentService) markRefundOk(ctx context.Context, p *RefundPlan) (*RefundResult, error) {
	fs := OrderStatusRefunded
	if p.RefundAmount < p.Order.Amount {
		fs = OrderStatusPartiallyRefunded
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin mark refund transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	txCtx := dbent.NewTxContext(ctx, tx)
	now := time.Now()
	updated, err := tx.Client().PaymentOrder.Update().Where(
		paymentorder.IDEQ(p.OrderID),
		paymentorder.Not(paymentorder.And(
			paymentorder.StatusEQ(fs),
			paymentorder.RefundAmountEQ(p.RefundAmount),
		)),
	).SetStatus(fs).SetRefundAmount(p.RefundAmount).SetRefundReason(p.Reason).SetRefundAt(now).SetForceRefund(p.Force).Save(txCtx)
	if err != nil {
		return nil, fmt.Errorf("mark refund: %w", err)
	}
	if updated == 0 {
		_ = tx.Rollback()
		current, getErr := s.entClient.PaymentOrder.Get(ctx, p.OrderID)
		if getErr == nil && current.Status == fs && current.RefundAmount == p.RefundAmount {
			s.reconcilePendingAffiliateQualificationsBestEffort(ctx, p.OrderID, "terminal_refund_retry")
			return &RefundResult{Success: true}, nil
		}
		return nil, infraerrors.Conflict("CONFLICT", "refund status changed before finalization")
	}
	if err := s.queueRefundClawback(txCtx, tx.Client(), p); err != nil {
		return nil, err
	}
	var dirtyEvent AffiliateQualificationDirtyEvent
	dirtyErr := withPaymentSavepoint(txCtx, tx.Client(), "affiliate_refund_dirty", func() error {
		var saveErr error
		dirtyEvent, saveErr = upsertAffiliateQualificationDirtyAudit(txCtx, tx.Client(), p.OrderID, p.Order.UserID, fs, "refund_completed")
		return saveErr
	})
	markerPersisted := false
	var markerErr error
	if dirtyErr != nil && s.affiliateService != nil {
		markerErr = withPaymentSavepoint(txCtx, tx.Client(), "affiliate_refund_marker", func() error {
			_, markErr := s.affiliateService.MarkReconcileRequired(txCtx)
			return markErr
		})
		markerPersisted = markerErr == nil
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit mark refund transaction: %w", err)
	}
	if !s.hasAuditLog(ctx, p.OrderID, "REFUND_SUCCESS") {
		s.writeAuditLog(ctx, p.OrderID, "REFUND_SUCCESS", "admin", map[string]any{"refundAmount": p.RefundAmount, "reason": p.Reason, "balanceDeducted": p.BalanceToDeduct, "force": p.Force})
	}
	result := &RefundResult{Success: true, BalanceDeducted: p.BalanceToDeduct, SubDaysDeducted: p.SubDaysToDeduct}
	if dirtyErr != nil {
		if !markerPersisted && s.affiliateService != nil {
			_, postCommitMarkerErr := s.affiliateService.MarkReconcileRequired(dbent.WithoutTx(ctx))
			markerErr = errors.Join(markerErr, postCommitMarkerErr)
			markerPersisted = postCommitMarkerErr == nil
		}
		slog.Error("affiliate qualification dirty outbox degraded after successful refund",
			"orderID", p.OrderID,
			"status", fs,
			"outboxError", dirtyErr,
			"markerPersisted", markerPersisted,
			"markerError", markerErr,
		)
		s.writeAuditLog(ctx, p.OrderID, "AFFILIATE_QUALIFICATION_DIRTY_DEGRADED", "system", map[string]any{
			"status":          fs,
			"eventType":       "refund_completed",
			"outboxError":     dirtyErr.Error(),
			"markerPersisted": markerPersisted,
			"markerError":     psErrMsg(markerErr),
		})
		result.Warning = "refund completed; affiliate qualification recovery was deferred"
		return result, nil
	}
	s.reconcileAffiliateAfterTerminalEvent(ctx, p.Order, dirtyEvent, "post_refund")
	return result, nil
}

func (s *PaymentService) restoreStatus(ctx context.Context, p *RefundPlan) {
	rs := OrderStatusCompleted
	if p.Order.Status == OrderStatusRefundRequested {
		rs = OrderStatusRefundRequested
	}
	_, _ = s.entClient.PaymentOrder.UpdateOneID(p.OrderID).SetStatus(rs).Save(ctx)
}
