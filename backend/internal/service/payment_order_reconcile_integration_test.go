//go:build integration

package service

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
)

func TestPaymentOrderReconcilePostgresMigrationAndConcurrentClaims(t *testing.T) {
	db := startCheckinRewardCampaignServicePostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err := db.ExecContext(ctx, `CREATE TABLE payment_orders (
		id BIGINT PRIMARY KEY, status TEXT, expires_at TIMESTAMPTZ, paid_at TIMESTAMPTZ,
		completed_at TIMESTAMPTZ, refund_at TIMESTAMPTZ, refund_requested_at TIMESTAMPTZ,
		refund_amount NUMERIC DEFAULT 0
	)`)
	require.NoError(t, err)
	migration, err := os.ReadFile("../../migrations/297_payment_order_reconcile_schedule.sql")
	require.NoError(t, err)
	for i := 0; i < 2; i++ {
		_, err = db.ExecContext(ctx, string(migration))
		require.NoError(t, err, "migration must be idempotent")
	}
	_, err = db.ExecContext(ctx, `INSERT INTO payment_orders(id) VALUES (1)`)
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	const workers = 12
	var wg sync.WaitGroup
	start := make(chan struct{})
	claims := make([]bool, workers)
	errs := make([]error, workers)
	for i := range claims {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			claims[i], errs[i] = claimPaymentOrderReconcile(ctx, client, 1, paymentOrderRecoveryRetry)
		}(i)
	}
	close(start)
	wg.Wait()
	claimed := 0
	for i := range claims {
		require.NoError(t, errs[i])
		if claims[i] {
			claimed++
		}
	}
	require.Equal(t, 1, claimed)
	_, err = db.ExecContext(ctx, `UPDATE payment_order_reconcile_schedule SET lease_until=now()-interval '1 second' WHERE order_id=1`)
	require.NoError(t, err)
	again, err := claimPaymentOrderReconcile(ctx, client, 1, paymentOrderRecoveryRetry)
	require.NoError(t, err)
	require.False(t, again)
	_, err = db.ExecContext(ctx, `UPDATE payment_order_reconcile_schedule SET next_attempt_at=now()-interval '1 second' WHERE order_id=1`)
	require.NoError(t, err)
	again, err = claimPaymentOrderReconcile(ctx, client, 1, paymentOrderRecoveryRetry)
	require.NoError(t, err)
	require.True(t, again)
	_, err = db.ExecContext(ctx, `DELETE FROM payment_orders WHERE id=1`)
	require.NoError(t, err)
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM payment_order_reconcile_schedule`).Scan(&count))
	require.Zero(t, count)
}

func TestPaymentOrderReconcilePostgresCandidateSelection(t *testing.T) {
	db := startCheckinRewardCampaignServicePostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	require.NoError(t, client.Schema.Create(ctx))
	migration, err := os.ReadFile("../../migrations/297_payment_order_reconcile_schedule.sql")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, string(migration))
	require.NoError(t, err)
	user, err := client.User.Create().SetEmail("reconcile@example.com").SetPasswordHash("hash").Save(ctx)
	require.NoError(t, err)
	now := time.Now().UTC()
	createOrder := func(reference string) *dbent.PaymentOrder {
		t.Helper()
		order, createErr := client.PaymentOrder.Create().SetUserID(user.ID).SetUserEmail(user.Email).
			SetUserName(reference).SetAmount(50).SetPayAmount(50).SetRechargeCode(reference).
			SetOutTradeNo(reference).SetPaymentType(payment.TypeAlipay).SetPaymentTradeNo("").
			SetOrderType(payment.OrderTypeBalance).SetStatus(OrderStatusPending).
			SetExpiresAt(now.Add(time.Hour)).SetClientIP("127.0.0.1").SetSrcHost("example.com").Save(ctx)
		require.NoError(t, createErr)
		return order
	}
	pending := createOrder("pending")
	nextPending := createOrder("pending-next")
	late := createOrder("late")
	_, err = late.Update().SetStatus(OrderStatusExpired).SetExpiresAt(now.Add(-time.Hour)).Save(ctx)
	require.NoError(t, err)
	paid := createOrder("paid")
	_, err = paid.Update().SetStatus(OrderStatusPaid).SetPaidAt(now.Add(-time.Minute)).
		SetPaymentType("local-only").Save(ctx)
	require.NoError(t, err)
	for _, scenario := range []string{"old", "refunded", "refund requested", "subscription", "completed", "unsupported"} {
		order := createOrder(scenario)
		update := order.Update().SetStatus(OrderStatusExpired).SetExpiresAt(now.Add(-time.Hour))
		switch scenario {
		case "old":
			update.SetExpiresAt(now.Add(-25 * time.Hour))
		case "refunded":
			update.SetRefundAmount(1)
		case "refund requested":
			update.SetRefundRequestedAt(now)
		case "subscription":
			update.SetOrderType(payment.OrderTypeSubscription)
		case "completed":
			update.SetCompletedAt(now)
		case "unsupported":
			update.SetPaymentType("unsupported")
		}
		_, err = update.Save(ctx)
		require.NoError(t, err)
	}

	svc := &PaymentService{entClient: client}
	orders, err := svc.listPaymentReconcileOrders(ctx, now, false)
	require.NoError(t, err)
	require.Len(t, orders, 2)
	require.Equal(t, pending.ID, orders[0].ID)
	require.Equal(t, nextPending.ID, orders[1].ID)
	orders, err = svc.listPaymentReconcileOrders(ctx, now, true)
	require.NoError(t, err)
	require.Len(t, orders, 2)
	require.Equal(t, late.ID, orders[0].ID)
	require.Equal(t, paid.ID, orders[1].ID)

	claimed, err := claimPaymentOrderReconcile(ctx, client, pending.ID, paymentOrderPendingRetry)
	require.NoError(t, err)
	require.True(t, claimed)
	orders, err = svc.listPaymentReconcileOrders(ctx, time.Now().UTC(), false)
	require.NoError(t, err)
	require.Len(t, orders, 1)
	require.Equal(t, nextPending.ID, orders[0].ID)
	_, err = db.ExecContext(ctx, `UPDATE payment_order_reconcile_schedule
		SET next_attempt_at=$1, lease_until=$1 WHERE order_id=$2`, now.Add(-time.Second), pending.ID)
	require.NoError(t, err)
	orders, err = svc.listPaymentReconcileOrders(ctx, time.Now().UTC(), false)
	require.NoError(t, err)
	require.Len(t, orders, 2)
	require.Equal(t, pending.ID, orders[0].ID)
}
