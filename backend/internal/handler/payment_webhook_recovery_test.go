//go:build unit

package handler

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type recoveryWebhookProvider struct {
	webhookHandlerProviderStub
	confirmCalls int
}

func (p *recoveryWebhookProvider) ConfirmNotification(context.Context, *payment.PaymentNotification) error {
	p.confirmCalls++
	return errors.New("easypay query: HTTP 522")
}

func (p *recoveryWebhookProvider) MerchantIdentityMetadata() map[string]string {
	return map[string]string{"pid": "merchant-1"}
}

func (p *recoveryWebhookProvider) SupportedTypes() []payment.PaymentType {
	return []payment.PaymentType{payment.TypeAlipay}
}

type recoveryWebhookFixture struct {
	handler *PaymentWebhookHandler
	prov    *recoveryWebhookProvider
	client  *dbent.Client
	db      *sql.DB
	order   *dbent.PaymentOrder
}

func newRecoveryWebhookFixture(t *testing.T) recoveryWebhookFixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(entsql.OpenDB(dialect.SQLite, db))))
	t.Cleanup(func() { _ = client.Close() })
	migration, err := os.ReadFile("../../migrations/296_payment_notification_inbox.sql")
	require.NoError(t, err)
	_, err = db.Exec(strings.ReplaceAll(string(migration), "TIMESTAMPTZ", "TIMESTAMP"))
	require.NoError(t, err)
	user, err := client.User.Create().SetEmail("callback@example.com").SetPasswordHash("hash").Save(ctx)
	require.NoError(t, err)
	order, err := client.PaymentOrder.Create().SetUserID(user.ID).SetUserEmail(user.Email).SetUserName("callback").
		SetAmount(10).SetPayAmount(10).SetFeeRate(0).SetRechargeCode("CALLBACK").SetOutTradeNo("sub2_callback").
		SetPaymentType(payment.TypeAlipay).SetPaymentTradeNo("").SetOrderType(payment.OrderTypeBalance).SetStatus(service.OrderStatusPending).
		SetExpiresAt(time.Now().Add(time.Hour)).SetClientIP("127.0.0.1").SetSrcHost("example.com").Save(ctx)
	require.NoError(t, err)
	prov := &recoveryWebhookProvider{webhookHandlerProviderStub: webhookHandlerProviderStub{
		key: payment.TypeEasyPay,
		notification: &payment.PaymentNotification{OrderID: order.OutTradeNo, TradeNo: "trade-1", Amount: 10,
			Status: payment.NotificationStatusSuccess, Metadata: map[string]string{"pid": "merchant-1"}},
	}}
	registry := payment.NewRegistry()
	registry.Register(prov)
	svc := service.NewPaymentService(client, registry, nil, nil, nil, nil, nil, nil, nil)
	return recoveryWebhookFixture{handler: NewPaymentWebhookHandler(svc, registry), prov: prov, client: client, db: db, order: order}
}

func TestEasyPayWebhookAcknowledgesDurableNotificationBeforeQuery(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		t.Run(method, func(t *testing.T) {
			f := newRecoveryWebhookFixture(t)
			for range 2 {
				w := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(w)
				path := "/api/v1/payment/webhook/easypay"
				payload := "out_trade_no=" + f.order.OutTradeNo
				if method == http.MethodGet {
					path += "?" + payload
				}
				c.Request = httptest.NewRequest(method, path, strings.NewReader(payload))
				f.handler.EasyPayNotify(c)
				require.Equal(t, http.StatusOK, w.Code, w.Body.String())
				require.Equal(t, "success", w.Body.String())
			}
			require.Zero(t, f.prov.confirmCalls, "callback acknowledgement must not wait for the provider query")
			stored, err := f.client.PaymentOrder.Get(context.Background(), f.order.ID)
			require.NoError(t, err)
			require.Equal(t, service.OrderStatusPending, stored.Status, "unconfirmed notifications must not credit the order")
			var count int
			require.NoError(t, f.db.QueryRow(`SELECT count(*) FROM payment_notification_inbox`).Scan(&count))
			require.Equal(t, 1, count)
		})
	}
}

func TestEasyPayWebhookRejectsUndurableNotifications(t *testing.T) {
	for _, scenario := range []string{"bad signature", "database unavailable", "provider unavailable", "wrong amount", "unknown order"} {
		t.Run(scenario, func(t *testing.T) {
			f := newRecoveryWebhookFixture(t)
			expectedStatus := http.StatusInternalServerError
			switch scenario {
			case "bad signature":
				f.prov.verifyErr = errors.New("invalid signature")
				expectedStatus = http.StatusBadRequest
			case "database unavailable":
				_, err := f.db.Exec(`DROP TABLE payment_notification_inbox`)
				require.NoError(t, err)
			case "provider unavailable":
				f.handler.paymentService = service.NewPaymentService(f.client, payment.NewRegistry(), nil, nil, nil, nil, nil, nil, nil)
				expectedStatus = http.StatusServiceUnavailable
			case "wrong amount":
				f.prov.notification.Amount++
			case "unknown order":
				f.prov.notification.OrderID = "sub2_missing"
				expectedStatus = http.StatusOK
			}
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/payment/webhook/easypay?out_trade_no="+f.prov.notification.OrderID, nil)
			f.handler.EasyPayNotify(c)
			require.Equal(t, expectedStatus, w.Code, w.Body.String())
			require.Zero(t, f.prov.confirmCalls)
			if expectedStatus == http.StatusOK {
				require.Equal(t, "success", w.Body.String())
			}
		})
	}
}
