//go:build unit

package service

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
)

type refundClawbackRepoStub struct {
	*paymentFulfillmentAffiliateRepoStub
	err          error
	result       string
	calls        int
	orderAmount  float64
	refundAmount float64
}

func (r *refundClawbackRepoStub) ClawbackRefund(_ context.Context, _, _ int64, orderAmount, refundAmount float64) (string, error) {
	r.calls++
	r.orderAmount = orderAmount
	r.refundAmount = refundAmount
	return r.result, r.err
}

func TestRefundClawbackCapsAmountWithinCurrencyTolerance(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := createCompletedRefundableOrderForTest(t, ctx, client, "clawback-amount-tolerance")
	repo := &refundClawbackRepoStub{paymentFulfillmentAffiliateRepoStub: &paymentFulfillmentAffiliateRepoStub{}, result: "recovered"}
	svc := &PaymentService{entClient: client, affiliateService: NewAffiliateService(repo, nil, nil, nil)}
	result, err := svc.markRefundOk(ctx, &RefundPlan{OrderID: order.ID, Order: order, RefundAmount: order.Amount + paymentAmountToleranceForCurrency(PaymentOrderCurrency(order))/2})
	require.NoError(t, err)
	require.True(t, result.Success)
	require.Equal(t, 1, repo.calls)
	require.Equal(t, order.Amount, repo.orderAmount)
	require.Equal(t, order.Amount, repo.refundAmount)
}

func TestRefundClawbackFailureIsDurableAndCanBeRetried(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	user, err := client.User.Create().SetEmail("refund-clawback@example.com").SetPasswordHash("hash").SetUsername("refund-clawback").Save(ctx)
	require.NoError(t, err)
	order, err := client.PaymentOrder.Create().SetUserID(user.ID).SetUserEmail(user.Email).SetUserName(user.Username).
		SetAmount(100).SetPayAmount(100).SetFeeRate(0).SetRechargeCode("REFUND-CLAWBACK").SetOutTradeNo("sub2_refund_clawback").
		SetPaymentType(payment.TypeAlipay).SetPaymentTradeNo("trade-clawback").SetOrderType(payment.OrderTypeBalance).SetStatus(OrderStatusRefunding).
		SetExpiresAt(time.Now().Add(time.Hour)).SetClientIP("127.0.0.1").SetSrcHost("api.example.com").Save(ctx)
	require.NoError(t, err)
	repo := &refundClawbackRepoStub{paymentFulfillmentAffiliateRepoStub: &paymentFulfillmentAffiliateRepoStub{}, err: errors.New("temporary failure")}
	svc := &PaymentService{entClient: client, affiliateService: NewAffiliateService(repo, nil, nil, nil)}
	result, err := svc.markRefundOk(ctx, &RefundPlan{OrderID: order.ID, Order: order, RefundAmount: 40})
	require.NoError(t, err)
	require.True(t, result.Success)
	current, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusPartiallyRefunded, current.Status)
	count, err := client.PaymentAuditLog.Query().Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(order.ID, 10)), paymentauditlog.ActionEQ("AFFILIATE_REFUND_CLAWBACK_PENDING")).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, count)
	repo.err = nil
	repo.result = "recovered"
	require.NoError(t, svc.ReconcilePendingRefundClawbacks(ctx))
	count, err = client.PaymentAuditLog.Query().Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(order.ID, 10)), paymentauditlog.ActionEQ("AFFILIATE_REFUND_CLAWBACK_PENDING")).Count(ctx)
	require.NoError(t, err)
	require.Zero(t, count)
	require.NoError(t, svc.ReconcilePendingRefundClawbacks(ctx))
	require.Equal(t, 2, repo.calls)
}

// A recorded gateway success must be finalized after a local failure without
// dispatching another refund, even if older completed audits precede it.
func TestRefundDispatchRecoverySkipsCompletedAudits(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := createCompletedRefundableOrderForTest(t, ctx, client, "recover-dispatch")
	svc := &PaymentService{entClient: client}
	plan := &RefundPlan{OrderID: order.ID, Order: order, RefundAmount: order.Amount, GatewayAmount: order.PayAmount, Reason: "test", DeductionType: payment.DeductionTypeNone}
	for i := 0; i < 110; i++ {
		_, err := client.PaymentAuditLog.Create().SetOrderID("999999").SetAction("REFUND_DISPATCH_PREPARED").SetDetail("{}").SetOperator("system").SetCreatedAt(time.Now().Add(-time.Hour)).Save(ctx)
		require.NoError(t, err)
	}
	require.NoError(t, svc.prepareRefundDispatch(ctx, plan))
	require.NoError(t, createPaymentAuditLogTx(ctx, client, order.ID, "REFUND_GATEWAY_CONFIRMED", map[string]any{"dispatchID": plan.dispatchID}))
	pending, err := svc.latestRefundPendingDetail(ctx, order.ID)
	require.NoError(t, err)
	pending.RequestedAt = time.Now().Add(-time.Hour)
	raw, err := json.Marshal(pending)
	require.NoError(t, err)
	require.NoError(t, upsertRefundAudit(ctx, client, order.ID, "REFUND_PENDING", string(raw)))
	_, err = client.ExecContext(ctx, "UPDATE payment_audit_logs SET created_at=$1 WHERE order_id=$2 AND action IN ($3,$4)", time.Now().Add(-time.Hour), strconv.FormatInt(order.ID, 10), "REFUND_PENDING", "REFUND_DISPATCH_PREPARED")
	require.NoError(t, err)
	require.NoError(t, svc.ReconcileInFlightRefunds(ctx))
	stored, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusRefunded, stored.Status)
	require.NoError(t, svc.ReconcileInFlightRefunds(ctx))
}

func TestRefundClawbackAmbiguousLeavesReviewRecord(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := createCompletedRefundableOrderForTest(t, ctx, client, "clawback-ambiguous")
	repo := &refundClawbackRepoStub{paymentFulfillmentAffiliateRepoStub: &paymentFulfillmentAffiliateRepoStub{}, result: "ambiguous"}
	svc := &PaymentService{entClient: client, affiliateService: NewAffiliateService(repo, nil, nil, nil)}
	result, err := svc.markRefundOk(ctx, &RefundPlan{OrderID: order.ID, Order: order, RefundAmount: order.Amount})
	require.NoError(t, err)
	require.True(t, result.Success)
	reviews, err := client.PaymentAuditLog.Query().Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(order.ID, 10)), paymentauditlog.ActionEQ(refundClawbackAmbiguousAction)).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, reviews)
	pending, err := client.PaymentAuditLog.Query().Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(order.ID, 10)), paymentauditlog.ActionEQ(refundClawbackPendingAction)).Count(ctx)
	require.NoError(t, err)
	require.Zero(t, pending)
}

func TestRefundDispatchPendingRespectsUniqueAuditIndex(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	_, err := client.ExecContext(ctx, "CREATE UNIQUE INDEX test_order_action_unique ON payment_audit_logs(order_id, action)")
	require.NoError(t, err)
	order := createCompletedRefundableOrderForTest(t, ctx, client, "unique-pending")
	svc := &PaymentService{entClient: client}
	plan := &RefundPlan{OrderID: order.ID, Order: order, RefundAmount: order.Amount, DeductionType: payment.DeductionTypeNone}
	require.NoError(t, svc.prepareRefundDispatch(ctx, plan))
	_, err = svc.markRefundPending(ctx, plan, &payment.RefundResponse{Status: payment.ProviderStatusPending})
	require.NoError(t, err)
}

func TestRefundClawbackPersistsWhenRepositoryUnavailable(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := createCompletedRefundableOrderForTest(t, ctx, client, "clawback-missing-repo")
	svc := &PaymentService{entClient: client}
	_, err := svc.markRefundOk(ctx, &RefundPlan{OrderID: order.ID, Order: order, RefundAmount: order.Amount})
	require.NoError(t, err)
	count, err := client.PaymentAuditLog.Query().Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(order.ID, 10)), paymentauditlog.ActionEQ(refundClawbackPendingAction)).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestStaleRefundAttemptCannotModifyNewAttempt(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := createCompletedRefundableOrderForTest(t, ctx, client, "stale-attempt")
	svc := &PaymentService{entClient: client}
	current := &RefundPlan{OrderID: order.ID, Order: order, RefundAmount: order.Amount, DeductionType: payment.DeductionTypeNone}
	require.NoError(t, svc.prepareRefundDispatch(ctx, current))
	for _, staleID := range []string{"older-attempt", ""} {
		stale := *current
		stale.dispatchID = staleID
		_, err := svc.markRefundPending(ctx, &stale, &payment.RefundResponse{RefundID: "old", Status: payment.ProviderStatusPending})
		require.Error(t, err)
		_, err = svc.finalizeRejectedRefund(ctx, &stale, errors.New("old rejection"))
		require.Error(t, err)
		_, err = svc.finalizePendingRefundSuccess(ctx, &stale)
		require.Error(t, err)
		_, err = svc.finalizeRefundFailed(ctx, &stale, errors.New("old query failure"))
		require.Error(t, err)
		err = svc.recordRefundConfirmation(ctx, &stale, &payment.RefundResponse{RefundID: "old"})
		require.Error(t, err)
		actual, err := client.PaymentOrder.Get(ctx, order.ID)
		require.NoError(t, err)
		require.Equal(t, OrderStatusRefundPending, actual.Status)
	}
}

func TestLegacyPendingSnapshotCannotFinalizeChangedAttempt(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := createPendingRefundOrderWithDetailForTest(t, ctx, client, "legacy-snapshot", `{"refundID":"old","deductionHeld":true}`)
	svc := &PaymentService{entClient: client}
	old, err := svc.latestRefundPendingDetail(ctx, order.ID)
	require.NoError(t, err)
	plan := svc.refundFinalizePlan(order)
	old.applyTo(plan)
	require.NoError(t, upsertRefundAudit(ctx, client, order.ID, "REFUND_PENDING", `{"refundID":"new","deductionHeld":true}`))
	_, err = svc.finalizePendingRefundSuccess(ctx, plan)
	require.Error(t, err)
	stored, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusRefundPending, stored.Status)
}
