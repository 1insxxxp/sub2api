//go:build unit

package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
)

func createPaymentReconcileScheduleForTest(t *testing.T, client *dbent.Client) {
	t.Helper()
	_, err := client.ExecContext(context.Background(), `CREATE TABLE IF NOT EXISTS payment_order_reconcile_schedule (
		order_id BIGINT PRIMARY KEY REFERENCES payment_orders(id) ON DELETE CASCADE,
		last_claimed_at TIMESTAMP NOT NULL,
		next_attempt_at TIMESTAMP NOT NULL,
		lease_until TIMESTAMP NOT NULL
	)`)
	require.NoError(t, err)
}

func TestPaymentOrderReconcileRecoversLatePaymentWithoutCallback(t *testing.T) {
	for _, status := range []string{OrderStatusExpired, OrderStatusCancelled, OrderStatusFailed, OrderStatusPending} {
		t.Run(status, func(t *testing.T) {
			f := newNotificationInboxFixture(t)
			ctx := context.Background()
			createPaymentReconcileScheduleForTest(t, f.svc.entClient)
			_, err := f.order.Update().SetStatus(status).SetExpiresAt(time.Now().UTC().Add(-10 * time.Minute)).Save(ctx)
			require.NoError(t, err)

			recovered, err := f.svc.ReconcilePendingPaymentOrders(ctx)
			require.NoError(t, err)
			require.Equal(t, 1, recovered)
			stored, err := f.svc.entClient.PaymentOrder.Get(ctx, f.order.ID)
			require.NoError(t, err)
			require.Equal(t, OrderStatusCompleted, stored.Status)
			require.Equal(t, f.order.Amount, f.credited)
			require.EqualValues(t, 1, f.queries.Load())
			require.Zero(t, notificationInboxCount(t, f.svc.entClient))

			recovered, err = f.svc.ReconcilePendingPaymentOrders(ctx)
			require.NoError(t, err)
			require.Zero(t, recovered)
			require.Equal(t, f.order.Amount, f.credited)
			require.Len(t, f.redeem.useCalls, 1)
		})
	}
}

func TestPaymentOrderReconcileAcceptsOneCentAmountDifferenceOnce(t *testing.T) {
	f := newNotificationInboxFixture(t)
	ctx := context.Background()
	createPaymentReconcileScheduleForTest(t, f.svc.entClient)
	_, err := f.order.Update().SetPayAmount(18).SetStatus(OrderStatusExpired).
		SetExpiresAt(time.Now().UTC().Add(-time.Hour)).Save(ctx)
	require.NoError(t, err)
	f.response.Store(fmt.Sprintf(`{"code":1,"pid":"merchant-1","out_trade_no":%q,"trade_no":"trade-1","money":"18.01","status":1}`, f.order.OutTradeNo))

	recovered, err := f.svc.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, recovered)
	require.Equal(t, f.order.Amount, f.credited)

	recovered, err = f.svc.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	require.Zero(t, recovered)
	require.Equal(t, f.order.Amount, f.credited)
	require.Len(t, f.redeem.useCalls, 1)
}

func TestPaymentOrderReconcileRejectsUnprovenAmountButAcceptsSignedReceipt(t *testing.T) {
	f := newNotificationInboxFixture(t)
	ctx := context.Background()
	createPaymentReconcileScheduleForTest(t, f.svc.entClient)
	_, err := f.order.Update().SetPayAmount(18).SetStatus(OrderStatusExpired).SetExpiresAt(time.Now().UTC().Add(-time.Hour)).Save(ctx)
	require.NoError(t, err)
	f.response.Store(fmt.Sprintf(`{"code":1,"pid":"merchant-1","out_trade_no":%q,"trade_no":"trade-1","money":"18.02","status":1}`, f.order.OutTradeNo))

	recovered, err := f.svc.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	require.Zero(t, recovered, "an upstream paid flag is not a completed credit")
	require.Zero(t, f.credited)
	mismatches, err := f.svc.entClient.PaymentAuditLog.Query().Where(
		paymentauditlog.OrderIDEQ(strconv.FormatInt(f.order.ID, 10)),
		paymentauditlog.ActionEQ("PAYMENT_AMOUNT_MISMATCH"),
	).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, mismatches)

	f.notify.Amount = 18
	require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
	recovered, err = f.svc.ReconcilePaymentNotifications(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, recovered)
	require.Equal(t, f.order.Amount, f.credited)
	require.Len(t, f.redeem.useCalls, 1)
}

// The callback carries the original amount while the authenticated query can
// report a higher amount chosen by the gateway. Exercise signature verification,
// durable retry after a 522, confirmation, and idempotent credit together.
func TestPaymentIncrementedAmountSignedReceiptRetriesAfterGateway522(t *testing.T) {
	for _, queryAmount := range []string{"18.01", "18.02"} {
		t.Run(queryAmount, func(t *testing.T) {
			f := newNotificationInboxFixture(t)
			ctx := context.Background()
			_, err := f.order.Update().SetPayAmount(18).Save(ctx)
			require.NoError(t, err)
			f.response.Store(fmt.Sprintf(`{"code":1,"pid":"merchant-1","out_trade_no":%q,"trade_no":"trade-1","money":%q,"status":1}`, f.order.OutTradeNo, queryAmount))

			values := url.Values{"money": {"18.00"}, "out_trade_no": {f.order.OutTradeNo}, "pid": {"merchant-1"}, "trade_no": {"trade-1"}, "trade_status": {"TRADE_SUCCESS"}}
			base := fmt.Sprintf("money=18.00&out_trade_no=%s&pid=merchant-1&trade_no=trade-1&trade_status=TRADE_SUCCESStest-secret", f.order.OutTradeNo)
			sum := md5.Sum([]byte(base))
			values.Set("sign", hex.EncodeToString(sum[:]))
			values.Set("sign_type", "MD5")
			n, err := f.prov.VerifyNotification(ctx, values.Encode(), nil)
			require.NoError(t, err)
			require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, n))
			require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, n))

			f.status.Store(522)
			completed, err := f.svc.ReconcilePaymentNotifications(ctx)
			require.Error(t, err)
			require.Zero(t, completed)
			require.Zero(t, f.credited)
			require.Equal(t, 1, notificationInboxCount(t, f.svc.entClient))

			f.status.Store(http.StatusOK)
			_, err = f.svc.entClient.ExecContext(ctx, `UPDATE payment_notification_inbox SET next_attempt_at=$1`, time.Now().UTC().Add(-time.Minute))
			require.NoError(t, err)
			completed, err = f.svc.ReconcilePaymentNotifications(ctx)
			require.NoError(t, err)
			require.Equal(t, 1, completed)
			require.Equal(t, f.order.Amount, f.credited)
			require.Len(t, f.redeem.useCalls, 1)
			require.Zero(t, notificationInboxCount(t, f.svc.entClient))
			require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, n))
			require.Zero(t, notificationInboxCount(t, f.svc.entClient))
			require.Len(t, f.redeem.useCalls, 1)
		})
	}
}

func TestPaymentOrderReconcileRetriesRecordedPaymentWithoutProvider(t *testing.T) {
	for _, status := range []string{OrderStatusPaid, OrderStatusRecharging, OrderStatusFailed} {
		t.Run(status, func(t *testing.T) {
			f := newNotificationInboxFixture(t)
			ctx := context.Background()
			createPaymentReconcileScheduleForTest(t, f.svc.entClient)
			_, err := f.order.Update().SetStatus(status).SetPaidAt(time.Now().UTC().Add(-10 * time.Minute)).
				SetPaymentTradeNo("trade-1").SetFulfillmentStartedAt(time.Now().UTC().Add(-10 * time.Minute)).Save(ctx)
			require.NoError(t, err)
			recovered, err := f.svc.ReconcilePendingPaymentOrders(ctx)
			require.NoError(t, err)
			require.Equal(t, 1, recovered)
			require.Equal(t, f.order.Amount, f.credited)
			require.Zero(t, f.queries.Load(), "recorded payments only need local fulfillment")
			recovered, err = f.svc.ReconcilePendingPaymentOrders(ctx)
			require.NoError(t, err)
			require.Zero(t, recovered)
			require.Len(t, f.redeem.useCalls, 1)
		})
	}
}

func createPaymentReconcileOrder(t *testing.T, client *dbent.Client, reference string) *dbent.PaymentOrder {
	t.Helper()
	user, err := client.User.Create().SetEmail(reference + "@example.com").SetPasswordHash("hash").Save(context.Background())
	require.NoError(t, err)
	order, err := client.PaymentOrder.Create().SetUserID(user.ID).SetUserEmail(user.Email).SetUserName(reference).
		SetAmount(50).SetPayAmount(50).SetRechargeCode(reference).SetOutTradeNo(reference).
		SetPaymentType(payment.TypeAlipay).SetPaymentTradeNo("").SetOrderType(payment.OrderTypeBalance).
		SetStatus(OrderStatusPending).SetExpiresAt(time.Now().UTC().Add(time.Hour)).
		SetClientIP("127.0.0.1").SetSrcHost("example.com").Save(context.Background())
	require.NoError(t, err)
	return order
}

func TestPaymentOrderReconcileRotatesPendingOrdersAcrossRestart(t *testing.T) {
	ctx := context.Background()
	client := newPaymentOrderLifecycleTestClient(t)
	createPaymentReconcileScheduleForTest(t, client)
	for i := 0; i < 21; i++ {
		createPaymentReconcileOrder(t, client, fmt.Sprintf("rotation_%02d", i))
	}
	provider := &paymentOrderLifecycleQueryProvider{resp: &payment.QueryOrderResponse{Status: payment.ProviderStatusPending}}
	registry := payment.NewRegistry()
	registry.Register(provider)
	svc := &PaymentService{entClient: client, registry: registry, providersLoaded: true}
	_, err := svc.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	require.Equal(t, 20, provider.queryCalls)

	// Persisted scheduling must survive a new service instance.
	svc = &PaymentService{entClient: client, registry: registry, providersLoaded: true}
	_, err = svc.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	require.Equal(t, 21, provider.queryCalls)
	require.Equal(t, "rotation_20", provider.lastQueryTradeNo)
	require.Zero(t, provider.cancelCalls)
}

func TestPaymentOrderReconcileKeepsClosedOrdersEligibleUnderPendingLoad(t *testing.T) {
	ctx := context.Background()
	client := newPaymentOrderLifecycleTestClient(t)
	createPaymentReconcileScheduleForTest(t, client)
	for i := 0; i < 25; i++ {
		createPaymentReconcileOrder(t, client, fmt.Sprintf("pending_%02d", i))
	}
	late := createPaymentReconcileOrder(t, client, "late")
	_, err := late.Update().SetStatus(OrderStatusExpired).SetExpiresAt(time.Now().UTC().Add(-time.Hour)).Save(ctx)
	require.NoError(t, err)
	provider := &paymentOrderLifecycleQueryProvider{resp: &payment.QueryOrderResponse{Status: payment.ProviderStatusPending}}
	registry := payment.NewRegistry()
	registry.Register(provider)
	svc := &PaymentService{entClient: client, registry: registry, providersLoaded: true}
	_, err = svc.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	rows, err := client.QueryContext(ctx, `SELECT order_id FROM payment_order_reconcile_schedule WHERE order_id=$1`, late.ID)
	require.NoError(t, err)
	defer rows.Close()
	require.True(t, rows.Next(), "the late order must receive a turn despite a full pending batch")
	require.Equal(t, 20, provider.queryCalls)
}

func TestPaymentOrderReconcileRetryDelaySurvivesRestart(t *testing.T) {
	f := newNotificationInboxFixture(t)
	ctx := context.Background()
	createPaymentReconcileScheduleForTest(t, f.svc.entClient)
	_, err := f.order.Update().SetStatus(OrderStatusExpired).SetExpiresAt(time.Now().UTC().Add(-time.Hour)).Save(ctx)
	require.NoError(t, err)
	f.status.Store(http.StatusServiceUnavailable)
	recovered, err := f.svc.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	require.Zero(t, recovered)
	queries := f.queries.Load()
	require.Positive(t, queries)
	restarted := &PaymentService{entClient: f.svc.entClient, registry: f.svc.registry,
		loadBalancer: f.svc.loadBalancer, userRepo: f.svc.userRepo, redeemService: f.svc.redeemService}
	f.status.Store(http.StatusOK)
	_, err = restarted.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	require.Equal(t, queries, f.queries.Load(), "restarts must not erase the retry delay")
	_, err = f.svc.entClient.ExecContext(ctx, `UPDATE payment_order_reconcile_schedule SET next_attempt_at=$1, lease_until=$1`, time.Now().UTC().Add(-time.Minute))
	require.NoError(t, err)
	recovered, err = restarted.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, recovered)
	require.Equal(t, f.order.Amount, f.credited)
}

func TestPaymentOrderReconcileExcludesUnsafeOrOldOrders(t *testing.T) {
	for _, scenario := range []string{"old expired", "old paid", "closed subscription", "refunded", "refund requested", "refund recorded", "completed", "wrong merchant"} {
		t.Run(scenario, func(t *testing.T) {
			f := newNotificationInboxFixture(t)
			ctx := context.Background()
			createPaymentReconcileScheduleForTest(t, f.svc.entClient)
			update := f.order.Update().SetStatus(OrderStatusExpired).SetExpiresAt(time.Now().UTC().Add(-time.Hour))
			switch scenario {
			case "old expired":
				update.SetExpiresAt(time.Now().UTC().Add(-25 * time.Hour))
			case "old paid":
				update.SetStatus(OrderStatusPaid).SetPaidAt(time.Now().UTC().Add(-25 * time.Hour))
			case "closed subscription":
				update.SetOrderType(payment.OrderTypeSubscription)
			case "refunded":
				update.SetStatus(OrderStatusRefunded)
			case "refund requested":
				update.SetRefundRequestedAt(time.Now().UTC())
			case "refund recorded":
				update.SetRefundAmount(10)
			case "completed":
				update.SetStatus(OrderStatusCompleted).SetPaidAt(time.Now().UTC()).SetCompletedAt(time.Now().UTC())
			case "wrong merchant":
				f.response.Store(fmt.Sprintf(`{"code":1,"pid":"other-merchant","out_trade_no":%q,"trade_no":"trade-1","money":"80.00","status":1}`, f.order.OutTradeNo))
			}
			_, err := update.Save(ctx)
			require.NoError(t, err)
			recovered, err := f.svc.ReconcilePendingPaymentOrders(ctx)
			require.NoError(t, err)
			require.Zero(t, recovered)
			require.Zero(t, f.credited)
			if scenario != "wrong merchant" {
				require.Zero(t, f.queries.Load())
			} else {
				require.Positive(t, f.queries.Load())
			}
		})
	}
}

type slowPaymentReconcileProvider struct {
	*paymentOrderLifecycleQueryProvider
	blockedReference string
}

func (p *slowPaymentReconcileProvider) QueryOrder(ctx context.Context, reference string) (*payment.QueryOrderResponse, error) {
	if reference == p.blockedReference {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return p.paymentOrderLifecycleQueryProvider.QueryOrder(ctx, reference)
}

func TestPaymentOrderReconcileSlowOrderDoesNotBlockFollowingCycle(t *testing.T) {
	ctx := context.Background()
	client := newPaymentOrderLifecycleTestClient(t)
	createPaymentReconcileOrder(t, client, "slow_first")
	createPaymentReconcileOrder(t, client, "next_order")
	provider := &slowPaymentReconcileProvider{
		paymentOrderLifecycleQueryProvider: &paymentOrderLifecycleQueryProvider{resp: &payment.QueryOrderResponse{Status: payment.ProviderStatusPending}},
		blockedReference:                   "slow_first",
	}
	registry := payment.NewRegistry()
	registry.Register(provider)
	svc := &PaymentService{entClient: client, registry: registry, providersLoaded: true}
	short, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	_, err := svc.ReconcilePendingPaymentOrders(short)
	cancel()
	require.True(t, errors.Is(err, context.DeadlineExceeded))
	svc = &PaymentService{entClient: client, registry: registry, providersLoaded: true}
	_, err = svc.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	require.Equal(t, "next_order", provider.lastQueryTradeNo)
	require.Equal(t, 1, provider.queryCalls)
}

func TestPaymentOrderReconcileClaimChecksLeaseAndRetryDelay(t *testing.T) {
	ctx := context.Background()
	client := newPaymentOrderLifecycleTestClient(t)
	order := createPaymentReconcileOrder(t, client, "claim")
	claimed, err := claimPaymentOrderReconcile(ctx, client, order.ID, 5*time.Minute)
	require.NoError(t, err)
	require.True(t, claimed)
	claimed, err = claimPaymentOrderReconcile(ctx, client, order.ID, time.Minute)
	require.NoError(t, err)
	require.False(t, claimed)
	_, err = client.ExecContext(ctx, `UPDATE payment_order_reconcile_schedule SET lease_until=$1`, time.Now().UTC().Add(-time.Minute))
	require.NoError(t, err)
	claimed, err = claimPaymentOrderReconcile(ctx, client, order.ID, time.Minute)
	require.NoError(t, err)
	require.False(t, claimed, "an expired lease alone cannot bypass retry backoff")
	_, err = client.ExecContext(ctx, `UPDATE payment_order_reconcile_schedule SET next_attempt_at=$1`, time.Now().UTC().Add(-time.Minute))
	require.NoError(t, err)
	claimed, err = claimPaymentOrderReconcile(ctx, client, order.ID, time.Minute)
	require.NoError(t, err)
	require.True(t, claimed)
}
