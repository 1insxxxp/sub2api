//go:build unit

package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type notificationInboxFixture struct {
	svc      *PaymentService
	order    *dbent.PaymentOrder
	prov     payment.Provider
	notify   *payment.PaymentNotification
	status   atomic.Int32
	queries  atomic.Int32
	blocked  atomic.Bool
	response atomic.Value
	credited float64
	redeem   *paymentFulfillmentRedeemRepo
}

func newNotificationInboxFixture(t *testing.T) *notificationInboxFixture {
	t.Helper()
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	migration, err := os.ReadFile("../../migrations/296_payment_notification_inbox.sql")
	require.NoError(t, err)
	_, err = client.ExecContext(ctx, strings.ReplaceAll(string(migration), "TIMESTAMPTZ", "TIMESTAMP"))
	require.NoError(t, err)
	ensurePaymentAuditOrderActionUniqueIndex(t, ctx, client)
	order := createPaymentFulfillmentSubscriptionOrder(t, ctx, client, OrderStatusPending, time.Now().UTC())
	inst, err := client.PaymentProviderInstance.Create().SetProviderKey(payment.TypeEasyPay).SetConfig("unused-in-test").Save(ctx)
	require.NoError(t, err)
	order, err = order.Update().SetOrderType(payment.OrderTypeBalance).ClearPlanID().ClearSubscriptionGroupID().ClearSubscriptionDays().
		ClearPaidAt().SetPaymentTradeNo("").SetProviderKey(payment.TypeEasyPay).SetProviderInstanceID(strconv.FormatInt(inst.ID, 10)).
		SetProviderSnapshot(map[string]any{"provider_key": payment.TypeEasyPay, "provider_instance_id": strconv.FormatInt(inst.ID, 10), "merchant_id": "merchant-1"}).Save(ctx)
	require.NoError(t, err)
	f := &notificationInboxFixture{order: order, redeem: &paymentFulfillmentRedeemRepo{}}
	f.status.Store(http.StatusOK)
	f.response.Store(fmt.Sprintf(`{"code":1,"pid":"merchant-1","out_trade_no":%q,"trade_no":"trade-1","money":"80.00","status":1}`, order.OutTradeNo))
	releaseBlocked := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.queries.Add(1)
		assert.Equal(t, order.OutTradeNo, r.URL.Query().Get("out_trade_no"))
		if f.blocked.Load() {
			select {
			case <-r.Context().Done():
			case <-releaseBlocked:
			}
			return
		}
		w.WriteHeader(int(f.status.Load()))
		_, _ = fmt.Fprint(w, f.response.Load())
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(releaseBlocked) })
	config := map[string]string{"pid": "merchant-1", "pkey": "test-secret", "apiBase": server.URL,
		"notifyUrl": "https://example.com/notify", "returnUrl": "https://example.com/return"}
	f.prov, err = provider.NewEasyPay(strconv.FormatInt(inst.ID, 10), config)
	require.NoError(t, err)
	users := &mockUserRepo{getByIDUser: &User{ID: order.UserID}}
	users.updateBalanceFn = func(_ context.Context, _ int64, amount float64) error { f.credited += amount; return nil }
	f.svc = &PaymentService{entClient: client, registry: payment.NewRegistry(),
		loadBalancer: &easyPayRefundLoadBalancer{config: config}, userRepo: users,
		redeemService: NewRedeemService(f.redeem, users, nil, &paymentFulfillmentRedeemCacheStub{}, nil, client, nil, nil)}
	f.notify = &payment.PaymentNotification{OrderID: order.OutTradeNo, TradeNo: "trade-1", Amount: order.PayAmount,
		Status: payment.NotificationStatusSuccess, RawData: "sign=test-signature&pkey=test-secret",
		Metadata: map[string]string{"pid": "merchant-1", "pkey": "test-secret"}}
	return f
}

func notificationInboxCount(t *testing.T, client *dbent.Client) int {
	t.Helper()
	rows, err := client.QueryContext(context.Background(), `SELECT count(*) FROM payment_notification_inbox`)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	require.True(t, rows.Next())
	var count int
	require.NoError(t, rows.Scan(&count))
	return count
}

func TestPaymentNotificationInboxSlowQueryDoesNotBlockAnotherSameAmountOrder(t *testing.T) {
	f := newNotificationInboxFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	healthy := createPaymentFulfillmentSubscriptionOrder(t, ctx, f.svc.entClient, OrderStatusPending, time.Now().UTC())
	healthy, err := healthy.Update().SetOrderType(payment.OrderTypeBalance).ClearPlanID().ClearSubscriptionGroupID().ClearSubscriptionDays().
		ClearPaidAt().SetPaymentTradeNo("").SetProviderKey(payment.TypeEasyPay).SetProviderInstanceID(*f.order.ProviderInstanceID).
		SetProviderSnapshot(f.order.ProviderSnapshot).Save(ctx)
	require.NoError(t, err)
	require.Equal(t, f.order.PayAmount, healthy.PayAmount)
	blocked := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ref := r.URL.Query().Get("out_trade_no")
		if ref == f.order.OutTradeNo {
			close(blocked)
			select {
			case <-release:
			case <-r.Context().Done():
			}
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		assert.Equal(t, healthy.OutTradeNo, ref)
		_, _ = fmt.Fprintf(w, `{"code":1,"pid":"merchant-1","out_trade_no":%q,"trade_no":"trade-2","money":"80.00","status":1}`, ref)
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) })
	config := map[string]string{"pid": "merchant-1", "pkey": "test-secret", "apiBase": server.URL,
		"notifyUrl": "https://example.com/notify", "returnUrl": "https://example.com/return"}
	f.prov, err = provider.NewEasyPay(*f.order.ProviderInstanceID, config)
	require.NoError(t, err)
	f.svc.loadBalancer = &easyPayRefundLoadBalancer{config: config}
	require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
	n := *f.notify
	n.OrderID, n.TradeNo = healthy.OutTradeNo, "trade-2"
	require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, &n))
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = f.svc.ReconcilePaymentNotifications(ctx)
	}()
	t.Cleanup(func() { cancel(); <-done })
	select {
	case <-blocked:
	case <-ctx.Done():
		t.Fatal("first query did not start")
	}
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		stored, err := f.svc.entClient.PaymentOrder.Get(context.Background(), healthy.ID)
		require.NoError(c, err)
		require.Equal(c, OrderStatusCompleted, stored.Status, "a slow earlier receipt must not block a paid order")
	}, 2*time.Second, 20*time.Millisecond)
	stored, err := f.svc.entClient.PaymentOrder.Get(ctx, f.order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusPending, stored.Status)
}

func TestPaymentNotificationInboxBoundsConcurrentQueriesAndStopsDispatchAfterCancellation(t *testing.T) {
	f := newNotificationInboxFixture(t)
	ctx := context.Background()
	started := make(chan struct{}, 4)
	var queries atomic.Int32
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries.Add(1)
		started <- struct{}{}
		select {
		case <-release:
		case <-r.Context().Done():
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) })
	config := map[string]string{"pid": "merchant-1", "pkey": "test-secret", "apiBase": server.URL,
		"notifyUrl": "https://example.com/notify", "returnUrl": "https://example.com/return"}
	var err error
	f.prov, err = provider.NewEasyPay(*f.order.ProviderInstanceID, config)
	require.NoError(t, err)
	f.svc.loadBalancer = &easyPayRefundLoadBalancer{config: config}
	for i := range 4 {
		order := f.order
		if i > 0 {
			order = createPaymentFulfillmentSubscriptionOrder(t, ctx, f.svc.entClient, OrderStatusPending, time.Now().UTC())
			order, err = order.Update().SetOrderType(payment.OrderTypeBalance).ClearPlanID().ClearSubscriptionGroupID().ClearSubscriptionDays().
				ClearPaidAt().SetPaymentTradeNo("").SetProviderKey(payment.TypeEasyPay).SetProviderInstanceID(*f.order.ProviderInstanceID).
				SetProviderSnapshot(f.order.ProviderSnapshot).Save(ctx)
			require.NoError(t, err)
		}
		n := *f.notify
		n.OrderID, n.TradeNo = order.OutTradeNo, fmt.Sprintf("bounded-trade-%d", i)
		require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, &n))
	}
	workCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		_, err := f.svc.ReconcilePaymentNotifications(workCtx)
		done <- err
	}()
	finished := false
	t.Cleanup(func() {
		cancel()
		if !finished {
			<-done
		}
	})
	for range 2 {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("expected two concurrent confirmation queries")
		}
	}
	select {
	case <-started:
		t.Fatal("confirmation concurrency exceeded two")
	case <-time.After(100 * time.Millisecond):
	}
	cancel()
	select {
	case err := <-done:
		finished = true
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(2 * time.Second):
		t.Fatal("confirmation workers did not stop after cancellation")
	}
	require.EqualValues(t, 2, queries.Load(), "cancellation must not dispatch queued paid queries")
	require.Equal(t, 4, notificationInboxCount(t, f.svc.entClient), "interrupted receipts must remain durable")
	var leased int
	rows, err := f.svc.entClient.QueryContext(ctx, `SELECT count(*) FROM payment_notification_inbox WHERE lease_until IS NOT NULL`)
	require.NoError(t, err)
	require.True(t, rows.Next())
	require.NoError(t, rows.Scan(&leased))
	require.NoError(t, rows.Close())
	require.Zero(t, leased, "cancellation must release leases so the receipts can be retried promptly")
	require.Zero(t, f.credited)
}

func TestPaymentNotificationInboxRecoversAfterQueryFailureAndRestart(t *testing.T) {
	for _, status := range []string{OrderStatusPending, OrderStatusExpired, OrderStatusCancelled} {
		t.Run(status, func(t *testing.T) {
			for _, queryStatus := range []int{522, 525, http.StatusServiceUnavailable} {
				t.Run(strconv.Itoa(queryStatus), func(t *testing.T) {
					f := newNotificationInboxFixture(t)
					ctx := context.Background()
					_, err := f.order.Update().SetStatus(status).SetExpiresAt(time.Now().UTC().Add(-24 * time.Hour)).Save(ctx)
					require.NoError(t, err)
					f.status.Store(int32(queryStatus))
					require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
					require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
					require.Equal(t, 1, notificationInboxCount(t, f.svc.entClient))
					require.Zero(t, f.queries.Load())
					completed, err := f.svc.ReconcilePaymentNotifications(ctx)
					require.Error(t, err)
					require.Zero(t, completed)
					require.Zero(t, f.credited)
					require.EqualValues(t, 1, f.queries.Load())
					require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
					_, err = f.svc.ReconcilePaymentNotifications(ctx)
					require.NoError(t, err)
					require.EqualValues(t, 1, f.queries.Load(), "duplicate callbacks must preserve the retry delay")
					_, err = f.svc.entClient.ExecContext(ctx, `UPDATE payment_notification_inbox SET next_attempt_at=$1`, time.Now().UTC().Add(-time.Minute))
					require.NoError(t, err)
					f.status.Store(http.StatusOK)
					restarted := &PaymentService{entClient: f.svc.entClient, registry: f.svc.registry,
						loadBalancer: f.svc.loadBalancer, userRepo: f.svc.userRepo, redeemService: f.svc.redeemService}
					completed, err = restarted.ReconcilePaymentNotifications(ctx)
					require.NoError(t, err)
					require.Equal(t, 1, completed)
					require.Equal(t, f.order.Amount, f.credited)
					require.Zero(t, notificationInboxCount(t, f.svc.entClient))
					require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
					require.Zero(t, notificationInboxCount(t, f.svc.entClient))
					require.Equal(t, 1, f.redeem.createCalls)
					require.Len(t, f.redeem.useCalls, 1)
				})
			}
		})
	}
}

func TestPaymentNotificationInboxRecoversAfterConfirmationTimeout(t *testing.T) {
	f := newNotificationInboxFixture(t)
	ctx := context.Background()
	f.blocked.Store(true)
	require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
	queryCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	completed, err := f.svc.ReconcilePaymentNotifications(queryCtx)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Zero(t, completed)
	require.EqualValues(t, 1, f.queries.Load())
	require.Zero(t, f.credited)
	require.Equal(t, 1, notificationInboxCount(t, f.svc.entClient))
	stored, err := f.svc.entClient.PaymentOrder.Get(ctx, f.order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusPending, stored.Status)

	// Make the deferred receipt due immediately to simulate a worker restart.
	_, err = f.svc.entClient.ExecContext(ctx, `UPDATE payment_notification_inbox SET lease_until=$1, next_attempt_at=$2`, time.Now().UTC().Add(-time.Minute), time.Now().UTC().Add(-time.Minute))
	require.NoError(t, err)
	f.blocked.Store(false)
	restarted := &PaymentService{entClient: f.svc.entClient, registry: f.svc.registry,
		loadBalancer: f.svc.loadBalancer, userRepo: f.svc.userRepo, redeemService: f.svc.redeemService}
	completed, err = restarted.ReconcilePaymentNotifications(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, completed)
	require.Equal(t, f.order.Amount, f.credited)
	require.Equal(t, 1, f.redeem.createCalls)
	require.Len(t, f.redeem.useCalls, 1)
	require.Zero(t, notificationInboxCount(t, f.svc.entClient))
}

func TestPaymentNotificationWorkerProcessesDurableReceipt(t *testing.T) {
	f := newNotificationInboxFixture(t)
	f.svc.notificationWake = make(chan struct{}, 1)
	worker := NewPaymentOrderExpiryService(f.svc, time.Hour)
	worker.wg.Add(1)
	go worker.runNotificationWorker()
	t.Cleanup(worker.Stop)
	require.NoError(t, f.svc.QueueEasyPayNotification(context.Background(), f.prov, f.notify))
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		stored, err := f.svc.entClient.PaymentOrder.Get(context.Background(), f.order.ID)
		require.NoError(c, err)
		require.Equal(c, OrderStatusCompleted, stored.Status)
	}, 3*time.Second, 20*time.Millisecond)
	worker.Stop()
	require.EqualValues(t, 1, f.queries.Load())
	require.Equal(t, f.order.Amount, f.credited)
	require.Equal(t, 1, f.redeem.createCalls)
	require.Len(t, f.redeem.useCalls, 1)
	require.Zero(t, notificationInboxCount(t, f.svc.entClient))
}

func TestPaymentNotificationInboxValidatesBeforeAcknowledging(t *testing.T) {
	for _, change := range []string{"amount", "nan", "merchant", "missing merchant", "oversized trade", "unknown order", "database"} {
		t.Run(change, func(t *testing.T) {
			f := newNotificationInboxFixture(t)
			ctx := context.Background()
			switch change {
			case "amount":
				f.notify.Amount++
			case "nan":
				f.notify.Amount = math.NaN()
			case "merchant":
				f.notify.Metadata["pid"] = "other-merchant"
			case "missing merchant":
				f.notify.Metadata = nil
			case "oversized trade":
				f.notify.TradeNo = strings.Repeat("x", 129)
			case "unknown order":
				f.notify.OrderID = "sub2_missing"
			case "database":
				_, err := f.svc.entClient.ExecContext(ctx, `DROP TABLE payment_notification_inbox`)
				require.NoError(t, err)
			}
			require.Error(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
			require.Zero(t, f.queries.Load())
			require.Zero(t, f.credited)
		})
	}
}

func TestPaymentNotificationInboxPersistsOnlyNormalizedEvidence(t *testing.T) {
	f := newNotificationInboxFixture(t)
	ctx := context.Background()
	require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
	rows, err := f.svc.entClient.QueryContext(ctx, `SELECT notification FROM payment_notification_inbox`)
	require.NoError(t, err)
	require.True(t, rows.Next())
	var payload string
	require.NoError(t, rows.Scan(&payload))
	require.NoError(t, rows.Close())
	require.Contains(t, payload, "merchant-1")
	require.NotContains(t, payload, "test-secret")
	require.NotContains(t, payload, "test-signature")
	f.notify.Amount += 0.001 // Still within currency tolerance, but a different receipt.
	require.Error(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
	require.Equal(t, 1, notificationInboxCount(t, f.svc.entClient))
}

func TestPaymentNotificationInboxReclaimsExpiredLease(t *testing.T) {
	f := newNotificationInboxFixture(t)
	ctx := context.Background()
	require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
	token, err := claimPaymentNotification(ctx, f.svc.entClient, f.order.ID, f.notify.TradeNo)
	require.NoError(t, err)
	require.NotEmpty(t, token)
	other, err := claimPaymentNotification(ctx, f.svc.entClient, f.order.ID, f.notify.TradeNo)
	require.NoError(t, err)
	require.Empty(t, other)
	_, err = f.svc.entClient.ExecContext(ctx, `UPDATE payment_notification_inbox SET lease_until=$1`, time.Now().UTC().Add(-time.Minute))
	require.NoError(t, err)
	completed, err := f.svc.ReconcilePaymentNotifications(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, completed)
	require.Equal(t, f.order.Amount, f.credited)
}

func TestPaymentNotificationInboxRecoversMissingTradeNumber(t *testing.T) {
	f := newNotificationInboxFixture(t)
	ctx := context.Background()
	f.notify.TradeNo = ""
	require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
	completed, err := f.svc.ReconcilePaymentNotifications(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, completed)
	require.Equal(t, f.order.Amount, f.credited)
	stored, err := f.svc.entClient.PaymentOrder.Get(ctx, f.order.ID)
	require.NoError(t, err)
	require.Equal(t, "trade-1", stored.PaymentTradeNo)
}

func TestPaymentNotificationInboxRetainsUnconfirmedReceipts(t *testing.T) {
	for _, change := range []string{"unpaid", "transaction mismatch", "merchant changed"} {
		t.Run(change, func(t *testing.T) {
			f := newNotificationInboxFixture(t)
			ctx := context.Background()
			require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
			response, ok := f.response.Load().(string)
			require.True(t, ok)
			switch change {
			case "unpaid":
				f.response.Store(strings.Replace(response, `"status":1`, `"status":0`, 1))
			case "transaction mismatch":
				f.response.Store(strings.Replace(response, `"trade-1"`, `"other-trade"`, 1))
			case "merchant changed":
				loadBalancer, ok := f.svc.loadBalancer.(*easyPayRefundLoadBalancer)
				require.True(t, ok)
				loadBalancer.config["pid"] = "other-merchant"
			}
			completed, err := f.svc.ReconcilePaymentNotifications(ctx)
			require.Error(t, err)
			require.Zero(t, completed)
			require.Zero(t, f.credited)
			require.Equal(t, 1, notificationInboxCount(t, f.svc.entClient))
			stored, err := f.svc.entClient.PaymentOrder.Get(ctx, f.order.ID)
			require.NoError(t, err)
			require.Equal(t, OrderStatusPending, stored.Status)
			if change == "merchant changed" {
				require.Zero(t, f.queries.Load())
			}
		})
	}
}

func TestPaymentNotificationInboxRetriesFailedFulfillment(t *testing.T) {
	f := newNotificationInboxFixture(t)
	ctx := context.Background()
	users, ok := f.svc.userRepo.(*mockUserRepo)
	require.True(t, ok)
	users.getByIDErr = errors.New("user repository temporarily unavailable")
	require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
	completed, err := f.svc.ReconcilePaymentNotifications(ctx)
	require.Error(t, err)
	require.Zero(t, completed)
	require.Zero(t, f.credited)
	require.Equal(t, 1, notificationInboxCount(t, f.svc.entClient))
	users.getByIDErr = nil
	_, err = f.svc.entClient.ExecContext(ctx, `UPDATE payment_notification_inbox SET next_attempt_at=$1`, time.Now().UTC().Add(-time.Minute))
	require.NoError(t, err)
	completed, err = f.svc.ReconcilePaymentNotifications(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, completed)
	require.Equal(t, f.order.Amount, f.credited)
	require.Equal(t, 1, f.redeem.createCalls)
	require.Len(t, f.redeem.useCalls, 1)
	require.Zero(t, notificationInboxCount(t, f.svc.entClient))
}

func TestPaymentNotificationInboxRetainsExpiredSubscriptionReceipt(t *testing.T) {
	f := newNotificationInboxFixture(t)
	ctx := context.Background()
	_, err := f.order.Update().SetOrderType(payment.OrderTypeSubscription).
		SetPlanID(100).SetSubscriptionGroupID(7).SetSubscriptionDays(30).
		SetStatus(OrderStatusExpired).SetExpiresAt(time.Now().UTC().Add(-payment.PaymentRecoveryGracePeriod - time.Hour)).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, f.svc.QueueEasyPayNotification(ctx, f.prov, f.notify))
	completed, err := f.svc.ReconcilePaymentNotifications(ctx)
	require.ErrorContains(t, err, "still requires fulfillment")
	require.Zero(t, completed)
	require.Zero(t, f.credited)
	require.Equal(t, 1, notificationInboxCount(t, f.svc.entClient))
	stored, err := f.svc.entClient.PaymentOrder.Get(ctx, f.order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusExpired, stored.Status)
}
