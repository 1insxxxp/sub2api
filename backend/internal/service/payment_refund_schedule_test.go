//go:build unit

package service

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
)

type blockingClawbackRepo struct {
	*paymentFulfillmentAffiliateRepoStub
	blocked   int64
	completed []int64
}

func (r *blockingClawbackRepo) ClawbackRefund(ctx context.Context, orderID, _ int64, _, _ float64) (string, error) {
	if orderID == r.blocked {
		<-ctx.Done()
		return "", ctx.Err()
	}
	r.completed = append(r.completed, orderID)
	return "recovered", nil
}

func TestRefundClawbackSlowItemDoesNotStarveLaterCycle(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	first := createCompletedRefundableOrderForTest(t, ctx, client, "schedule-slow-first")
	second := createCompletedRefundableOrderForTest(t, ctx, client, "schedule-slow-second")
	for _, order := range []int64{first.ID, second.ID} {
		payload, err := json.Marshal(refundClawbackEvent{UserID: 1, OrderAmount: 10, RefundAmount: 10})
		require.NoError(t, err)
		_, err = client.PaymentAuditLog.Create().SetOrderID(strconv.FormatInt(order, 10)).SetAction(refundClawbackPendingAction).SetDetail(string(payload)).SetOperator("system").Save(ctx)
		require.NoError(t, err)
	}
	repo := &blockingClawbackRepo{paymentFulfillmentAffiliateRepoStub: &paymentFulfillmentAffiliateRepoStub{}, blocked: first.ID}
	svc := &PaymentService{entClient: client, affiliateService: NewAffiliateService(repo, nil, nil, nil)}
	firstCycle, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
	err := svc.ReconcilePendingRefundClawbacks(firstCycle)
	cancel()
	require.Error(t, err)
	secondCycle, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	// Simulate a new process: scheduling state must survive service recreation.
	svc = &PaymentService{entClient: client, affiliateService: NewAffiliateService(repo, nil, nil, nil)}
	_ = svc.ReconcilePendingRefundClawbacks(secondCycle)
	require.Contains(t, repo.completed, second.ID)
	pending, err := client.PaymentAuditLog.Query().Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(second.ID, 10)), paymentauditlog.ActionEQ(refundClawbackPendingAction)).Exist(ctx)
	require.NoError(t, err)
	require.False(t, pending)
}

func TestRefundClawbackRetryDoesNotStarveBehindNewEvents(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	first := createCompletedRefundableOrderForTest(t, ctx, client, "schedule-old-retry")
	second := createCompletedRefundableOrderForTest(t, ctx, client, "schedule-new-event")
	payload, err := json.Marshal(refundClawbackEvent{UserID: 1, OrderAmount: 10, RefundAmount: 10})
	require.NoError(t, err)
	oldEvent, err := client.PaymentAuditLog.Create().SetOrderID(strconv.FormatInt(first.ID, 10)).SetAction(refundClawbackPendingAction).SetDetail(string(payload)).SetOperator("system").Save(ctx)
	require.NoError(t, err)
	claimed, err := claimRefundReconcile(ctx, client, oldEvent.ID)
	require.NoError(t, err)
	require.True(t, claimed)
	old := time.Now().UTC().Add(-5 * time.Minute)
	_, err = client.ExecContext(ctx, `UPDATE payment_refund_reconcile_schedule SET last_claimed_at=$1, lease_until=$1 WHERE audit_id=$2`, old, oldEvent.ID)
	require.NoError(t, err)
	_, err = client.PaymentAuditLog.Create().SetOrderID(strconv.FormatInt(second.ID, 10)).SetAction(refundClawbackPendingAction).SetDetail(string(payload)).SetOperator("system").Save(ctx)
	require.NoError(t, err)
	repo := &blockingClawbackRepo{paymentFulfillmentAffiliateRepoStub: &paymentFulfillmentAffiliateRepoStub{}, blocked: second.ID}
	svc := &PaymentService{entClient: client, affiliateService: NewAffiliateService(repo, nil, nil, nil)}
	cycle, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
	defer cancel()
	_ = svc.ReconcilePendingRefundClawbacks(cycle)
	require.Contains(t, repo.completed, first.ID, "an overdue retry must precede newer events")
}

func TestRefundDispatchRecoveryPreservesAuditCreatedAt(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := createCompletedRefundableOrderForTest(t, ctx, client, "schedule-audit-time")
	svc := &PaymentService{entClient: client}
	plan := &RefundPlan{OrderID: order.ID, Order: order, RefundAmount: order.Amount, DeductionType: payment.DeductionTypeNone}
	require.NoError(t, svc.prepareRefundDispatch(ctx, plan))
	old := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	_, err := client.ExecContext(ctx, "UPDATE payment_audit_logs SET created_at=$1 WHERE order_id=$2 AND action IN ($3,$4)", old, strconv.FormatInt(order.ID, 10), "REFUND_PENDING", "REFUND_DISPATCH_PREPARED")
	require.NoError(t, err)
	pending, err := client.PaymentAuditLog.Query().Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(order.ID, 10)), paymentauditlog.ActionEQ("REFUND_PENDING")).Only(ctx)
	require.NoError(t, err)
	var detail map[string]any
	require.NoError(t, json.Unmarshal([]byte(pending.Detail), &detail))
	detail["requestedAt"] = old.Format(time.RFC3339)
	data, err := json.Marshal(detail)
	require.NoError(t, err)
	require.NoError(t, client.PaymentAuditLog.UpdateOneID(pending.ID).SetDetail(string(data)).Exec(ctx))
	_ = svc.ReconcileInFlightRefunds(ctx)
	audit, err := client.PaymentAuditLog.Query().Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(order.ID, 10)), paymentauditlog.ActionEQ("REFUND_DISPATCH_PREPARED")).Only(ctx)
	require.NoError(t, err)
	require.WithinDuration(t, old, audit.CreatedAt, time.Millisecond)
	rows, err := client.QueryContext(ctx, `SELECT audit_id FROM payment_refund_reconcile_schedule WHERE audit_id=$1`, audit.ID)
	require.NoError(t, err)
	defer rows.Close()
	require.True(t, rows.Next(), "recovery must claim the dispatch")
}

func TestRefundReconcileClaimRequiresExpiredLease(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	event, err := client.PaymentAuditLog.Create().SetOrderID("1").SetAction("CLAIM_TEST").SetDetail("{}").SetOperator("system").Save(ctx)
	require.NoError(t, err)
	claimed, err := claimRefundReconcile(ctx, client, event.ID)
	require.NoError(t, err)
	require.True(t, claimed)
	claimed, err = claimRefundReconcile(ctx, client, event.ID)
	require.NoError(t, err)
	require.False(t, claimed)
	_, err = client.ExecContext(ctx, `UPDATE payment_refund_reconcile_schedule SET lease_until=$1 WHERE audit_id=$2`, time.Now().Add(-time.Minute), event.ID)
	require.NoError(t, err)
	claimed, err = claimRefundReconcile(ctx, client, event.ID)
	require.NoError(t, err)
	require.True(t, claimed)
}
