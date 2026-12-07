//go:build unit

package service

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
)

type paymentConfirmTestProvider struct {
	paymentFulfillmentTestProvider
	err   error
	calls *int
}

func TestCompletedEasyPayCallbackUsesOnlyMatchingLocalReceipt(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := createPaymentFulfillmentSubscriptionOrder(t, ctx, client, OrderStatusCompleted, time.Now())
	order, err := order.Update().SetProviderKey(payment.TypeEasyPay).SetCompletedAt(time.Now()).
		SetProviderSnapshot(map[string]any{"provider_key": payment.TypeEasyPay, "merchant_id": "merchant-1"}).Save(ctx)
	require.NoError(t, err)
	svc := &PaymentService{entClient: client}
	calls := 0
	prov := paymentConfirmTestProvider{paymentFulfillmentTestProvider: paymentFulfillmentTestProvider{key: payment.TypeEasyPay}, calls: &calls, err: errors.New("query unavailable")}
	for _, tc := range []struct {
		name, trade, pid string
		amount           float64
		match            bool
	}{
		{"exact", order.PaymentTradeNo, "merchant-1", order.PayAmount, true},
		{"other transaction", "different", "merchant-1", order.PayAmount, false},
		{"empty transaction", "", "merchant-1", order.PayAmount, false},
		{"other merchant", order.PaymentTradeNo, "other", order.PayAmount, false},
		{"missing merchant", order.PaymentTradeNo, "", order.PayAmount, false},
		{"other amount", order.PaymentTradeNo, "merchant-1", order.PayAmount + 0.01, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := calls
			n := &payment.PaymentNotification{OrderID: order.OutTradeNo, TradeNo: tc.trade, Amount: tc.amount, Status: payment.NotificationStatusSuccess, Metadata: map[string]string{"pid": tc.pid}}
			err := svc.ConfirmNotificationUpstream(ctx, prov, n)
			if tc.match {
				require.NoError(t, err)
				require.Equal(t, before, calls)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestDuplicateCallbackWaitsForCommittedFulfillment(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := createPaymentFulfillmentSubscriptionOrder(t, ctx, client, OrderStatusRecharging, time.Now())
	svc := &PaymentService{entClient: client}
	n := &payment.PaymentNotification{OrderID: order.OutTradeNo, TradeNo: order.PaymentTradeNo, Amount: order.PayAmount, Status: payment.NotificationStatusSuccess}
	done := make(chan error, 1)
	go func() { done <- svc.HandlePaymentNotification(ctx, n, payment.TypeAlipay) }()
	select {
	case err := <-done:
		t.Fatalf("callback returned before fulfillment committed: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	_, err := order.Update().SetStatus(OrderStatusCompleted).SetCompletedAt(time.Now()).Save(ctx)
	require.NoError(t, err)
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("callback did not observe the completed order")
	}
}

func TestFulfillmentLeaseSurvivesIndependentOrderUpdate(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := createPaymentFulfillmentSubscriptionOrder(t, ctx, client, OrderStatusPaid, time.Now())
	svc := &PaymentService{entClient: client}
	lease, err := svc.acquirePaymentFulfillmentLease(ctx, order)
	require.NoError(t, err)
	_, err = order.Update().SetUserNotes("support note").Save(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.markCompleted(ctx, order, lease, "SUBSCRIPTION_SUCCESS"))
}

func TestBalanceCallbackRecoversOnlyMatchingCredit(t *testing.T) {
	for _, tc := range []string{"legacy credited", "credited", "unused", "other user", "wrong trade"} {
		t.Run(tc, func(t *testing.T) {
			ctx := context.Background()
			client := newPaymentConfigServiceTestClient(t)
			ensurePaymentAuditOrderActionUniqueIndex(t, ctx, client)
			order := createPaymentFulfillmentSubscriptionOrder(t, ctx, client, OrderStatusRecharging, time.Now())
			update := order.Update().SetOrderType(payment.OrderTypeBalance).SetProviderKey(payment.TypeEasyPay)
			if tc != "legacy credited" {
				update.SetFulfillmentStartedAt(time.Now().UTC().Truncate(time.Microsecond))
			}
			order, err := update.Save(ctx)
			require.NoError(t, err)
			code := &RedeemCode{Code: order.RechargeCode, Value: order.Amount, Type: RedeemTypeBalance, Status: StatusUsed, UsedBy: &order.UserID}
			switch tc {
			case "unused":
				code.Status, code.UsedBy = StatusUnused, nil
			case "other user":
				other := order.UserID + 1
				code.UsedBy = &other
			}
			repo := &redeemCodeRepoStub{codesByCode: map[string]*RedeemCode{code.Code: code}}
			svc := &PaymentService{entClient: client, redeemService: &RedeemService{redeemRepo: repo}}
			n := &payment.PaymentNotification{OrderID: order.OutTradeNo, TradeNo: order.PaymentTradeNo, Amount: order.PayAmount, Status: payment.NotificationStatusSuccess}
			if tc == "wrong trade" {
				n.TradeNo = "another-trade"
			}
			err = svc.HandlePaymentNotification(ctx, n, payment.TypeEasyPay)
			got, reloadErr := client.PaymentOrder.Get(ctx, order.ID)
			require.NoError(t, reloadErr)
			if tc == "credited" || tc == "legacy credited" {
				require.NoError(t, err)
				require.Equal(t, OrderStatusCompleted, got.Status)
				require.NoError(t, svc.HandlePaymentNotification(ctx, n, payment.TypeEasyPay))
			} else {
				require.Error(t, err)
				require.Equal(t, OrderStatusRecharging, got.Status)
			}
			require.Empty(t, repo.useCalls)
		})
	}
}

func (p paymentConfirmTestProvider) ConfirmNotification(_ context.Context, n *payment.PaymentNotification) error {
	*p.calls++
	if p.err == nil && n.TradeNo == "" {
		n.TradeNo = "upstream-trade"
	}
	return p.err
}

func TestConfirmNotificationUpstreamRecordsAuditOnFailure(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	user, err := client.User.Create().
		SetEmail("confirm-upstream@example.com").
		SetPasswordHash("hash").
		SetUsername("confirm-upstream-user").
		Save(ctx)
	require.NoError(t, err)
	order, err := client.PaymentOrder.Create().
		SetUserID(user.ID).
		SetUserEmail(user.Email).
		SetUserName(user.Username).
		SetAmount(10).
		SetPayAmount(10).
		SetFeeRate(0).
		SetRechargeCode("PAY-CONFIRM-UPSTREAM").
		SetOutTradeNo("sub2_confirm_upstream").
		SetPaymentType(payment.TypeAlipay).
		SetPaymentTradeNo("").
		SetOrderType(payment.OrderTypeBalance).
		SetStatus(OrderStatusPending).
		SetExpiresAt(time.Now().Add(time.Hour)).
		SetClientIP("127.0.0.1").
		SetSrcHost("api.example.com").
		Save(ctx)
	require.NoError(t, err)

	svc := &PaymentService{entClient: client}
	calls := 0
	prov := paymentConfirmTestProvider{
		paymentFulfillmentTestProvider: paymentFulfillmentTestProvider{key: payment.TypeEasyPay},
		err:                            errors.New("easypay confirm: upstream reports order sub2_confirm_upstream as not paid"),
		calls:                          &calls,
	}
	n := &payment.PaymentNotification{OrderID: order.OutTradeNo, TradeNo: "T-unconfirmed", Amount: 10, Status: payment.NotificationStatusSuccess}

	err = svc.ConfirmNotificationUpstream(ctx, prov, n)
	require.Error(t, err)
	require.Equal(t, 1, calls)

	count, err := client.PaymentAuditLog.Query().
		Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(order.ID, 10)), paymentauditlog.ActionEQ("PAYMENT_UPSTREAM_UNCONFIRMED")).
		Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, count)

	reloaded, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusPending, reloaded.Status)
}

func TestConfirmNotificationUpstreamPassThrough(t *testing.T) {
	svc := &PaymentService{}
	n := &payment.PaymentNotification{OrderID: "sub2_x", Amount: 10, Status: payment.NotificationStatusSuccess}

	// Providers without the confirmer capability keep their existing flow.
	require.NoError(t, svc.ConfirmNotificationUpstream(context.Background(), paymentFulfillmentTestProvider{key: payment.TypeStripe}, n))

	calls := 0
	prov := paymentConfirmTestProvider{paymentFulfillmentTestProvider: paymentFulfillmentTestProvider{key: payment.TypeEasyPay}, calls: &calls}

	// Non-success notifications are never fulfilled, so they are not queried.
	failed := &payment.PaymentNotification{OrderID: "sub2_x", Status: payment.ProviderStatusFailed}
	require.NoError(t, svc.ConfirmNotificationUpstream(context.Background(), prov, failed))
	require.Equal(t, 0, calls)

	require.NoError(t, svc.ConfirmNotificationUpstream(context.Background(), prov, n))
	require.Equal(t, 1, calls)
	require.Equal(t, "upstream-trade", n.TradeNo)
}
