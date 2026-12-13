package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/ent/predicate"
	"github.com/Wei-Shaw/sub2api/internal/payment"
)

const (
	pendingPaymentReconcileLimit = 20
	paymentOrderRecoveryWindow   = 24 * time.Hour
	paymentOrderPendingRetry     = time.Minute
	paymentOrderRecoveryRetry    = 5 * time.Minute
	paymentOrderReconcileLease   = time.Minute
	paymentOrderReconcileTimeout = 20 * time.Second
)

// ReconcilePendingPaymentOrders checks live orders and recent unfulfilled balance
// orders. Persisted claims rotate slow orders and survive process restarts.
func (s *PaymentService) ReconcilePendingPaymentOrders(ctx context.Context) (int, error) {
	now := time.Now().UTC()
	pending, err := s.listPaymentReconcileOrders(ctx, now, false)
	if err != nil {
		return 0, err
	}
	recovery, err := s.listPaymentReconcileOrders(ctx, now, true)
	if err != nil {
		return 0, err
	}

	// Reserve one turn in four for recovery, including the first turn so a
	// slow pending gateway cannot consume the entire worker deadline.
	var completed int
	var failures error
	for turn := 0; turn < pendingPaymentReconcileLimit && (len(pending) > 0 || len(recovery) > 0); turn++ {
		if err := ctx.Err(); err != nil {
			return completed, errors.Join(failures, err)
		}
		isRecovery := len(recovery) > 0 && (turn%4 == 0 || len(pending) == 0)
		var order *dbent.PaymentOrder
		retry := paymentOrderPendingRetry
		if isRecovery {
			order, recovery = recovery[0], recovery[1:]
			retry = paymentOrderRecoveryRetry
		} else {
			order, pending = pending[0], pending[1:]
		}
		claimed, err := claimPaymentOrderReconcile(ctx, s.entClient, order.ID, retry)
		if err != nil {
			return completed, errors.Join(failures, fmt.Errorf("claim payment order %d: %w", order.ID, err))
		}
		if !claimed {
			continue
		}
		// A callback, cancellation or refund can race with candidate selection.
		order, err = s.entClient.PaymentOrder.Query().Where(
			paymentorder.IDEQ(order.ID), paymentReconcileEligible(time.Now().UTC(), isRecovery),
		).Only(ctx)
		if dbent.IsNotFound(err) {
			continue
		}
		if err != nil {
			return completed, errors.Join(failures, err)
		}
		workCtx, cancel := context.WithTimeout(ctx, paymentOrderReconcileTimeout)
		if order.PaidAt != nil {
			// The original payment is already recorded. Retry only local crediting,
			// using the existing fulfillment lease and per-order redeem code.
			err = s.executeFulfillment(workCtx, order.ID)
		} else {
			s.reconcilePaid(workCtx, order)
		}
		failures = errors.Join(failures, err, workCtx.Err())
		cancel()
		stored, err := s.entClient.PaymentOrder.Get(ctx, order.ID)
		if err != nil {
			return completed, errors.Join(failures, err)
		}
		if stored.Status == OrderStatusCompleted && stored.PaidAt != nil && stored.CompletedAt != nil {
			completed++
		}
	}
	return completed, failures
}

func paymentReconcileEligible(now time.Time, recovery bool) predicate.PaymentOrder {
	eligible := paymentorder.And(
		paymentorder.CompletedAtIsNil(), paymentorder.RefundAtIsNil(),
		paymentorder.RefundRequestedAtIsNil(), paymentorder.RefundAmountEQ(0),
		paymentorder.Or(
			paymentorder.PaidAtNotNil(),
			paymentorder.PaymentTypeIn(payment.TypeAlipay, payment.TypeWxpay, payment.TypeEasyPay),
			paymentorder.ProviderKeyIn(payment.TypeAlipay, payment.TypeWxpay, payment.TypeEasyPay),
			paymentorder.PaymentTypeHasPrefix(payment.TypeAlipay+"_"),
			paymentorder.PaymentTypeHasPrefix(payment.TypeWxpay+"_"),
			paymentorder.PaymentTypeHasPrefix(payment.TypeEasyPay+"_"),
			paymentorder.ProviderKeyHasPrefix(payment.TypeAlipay+"_"),
			paymentorder.ProviderKeyHasPrefix(payment.TypeWxpay+"_"),
			paymentorder.ProviderKeyHasPrefix(payment.TypeEasyPay+"_"),
		),
	)
	if !recovery {
		return paymentorder.And(eligible, paymentorder.StatusEQ(OrderStatusPending),
			paymentorder.PaidAtIsNil(), paymentorder.ExpiresAtGT(now))
	}
	return paymentorder.And(eligible, paymentorder.OrderTypeEQ(payment.OrderTypeBalance), paymentorder.Or(
		paymentorder.And(paymentorder.PaidAtIsNil(), paymentorder.ExpiresAtGTE(now.Add(-paymentOrderRecoveryWindow)),
			paymentorder.Or(paymentorder.StatusIn(OrderStatusExpired, OrderStatusCancelled, OrderStatusFailed),
				paymentorder.And(paymentorder.StatusEQ(OrderStatusPending), paymentorder.ExpiresAtLTE(now)))),
		paymentorder.And(paymentorder.PaidAtGTE(now.Add(-paymentOrderRecoveryWindow)),
			paymentorder.StatusIn(OrderStatusPaid, OrderStatusRecharging, OrderStatusFailed)),
	))
}

func (s *PaymentService) listPaymentReconcileOrders(ctx context.Context, now time.Time, recovery bool) ([]*dbent.PaymentOrder, error) {
	orders, err := s.entClient.PaymentOrder.Query().Unique(false).
		Where(paymentReconcileEligible(now, recovery), func(selector *sql.Selector) {
			schedule := sql.Table("payment_order_reconcile_schedule")
			selector.LeftJoin(schedule).On(selector.C(paymentorder.FieldID), schedule.C("order_id"))
			selector.Where(sql.Or(sql.IsNull(schedule.C("order_id")), sql.And(
				sql.LTE(schedule.C("next_attempt_at"), now), sql.LTE(schedule.C("lease_until"), now),
			)))
			selector.OrderExprFunc(func(builder *sql.Builder) {
				builder.WriteString("COALESCE(").Ident(schedule.C("next_attempt_at")).Comma().
					Ident(selector.C(paymentorder.FieldCreatedAt)).WriteByte(')')
			})
			selector.OrderBy(selector.C(paymentorder.FieldID))
		}).Limit(pendingPaymentReconcileLimit).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list payment reconciliation orders: %w", err)
	}
	return orders, nil
}

// No post-request update is needed: both the lease and next attempt are committed
// before external work. A crash cannot erase backoff or overwrite a newer claim.
func claimPaymentOrderReconcile(ctx context.Context, client *dbent.Client, id int64, retry time.Duration) (bool, error) {
	now := time.Now().UTC()
	result, err := client.ExecContext(ctx, `INSERT INTO payment_order_reconcile_schedule
		(order_id, last_claimed_at, next_attempt_at, lease_until) VALUES ($1,$2,$3,$4)
		ON CONFLICT (order_id) DO UPDATE SET last_claimed_at=excluded.last_claimed_at,
		next_attempt_at=excluded.next_attempt_at, lease_until=excluded.lease_until
		WHERE payment_order_reconcile_schedule.next_attempt_at <= $2
		AND payment_order_reconcile_schedule.lease_until <= $2`,
		id, now, now.Add(retry), now.Add(paymentOrderReconcileLease))
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count == 1, err
}
