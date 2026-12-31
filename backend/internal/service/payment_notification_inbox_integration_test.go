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
	"github.com/stretchr/testify/require"
)

func TestPaymentNotificationInboxPostgresMigrationAndConcurrentClaims(t *testing.T) {
	db := startCheckinRewardCampaignServicePostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err := db.ExecContext(ctx, `CREATE TABLE payment_orders (id BIGINT PRIMARY KEY)`)
	require.NoError(t, err)
	migration, err := os.ReadFile("../../migrations/296_payment_notification_inbox.sql")
	require.NoError(t, err)
	for range 2 {
		_, err = db.ExecContext(ctx, string(migration))
		require.NoError(t, err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO payment_orders(id) VALUES (1)`)
	require.NoError(t, err)
	// Use the application clock for due times, as QueueEasyPayNotification does.
	// The Postgres container clock may be ahead of the test host.
	_, err = db.ExecContext(ctx, `INSERT INTO payment_notification_inbox(order_id, trade_no, notification, next_attempt_at) VALUES (1, 'trade-1', '{}', $1)`, time.Now().UTC())
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	const workers = 12
	var wg sync.WaitGroup
	start := make(chan struct{})
	tokens := make([]string, workers)
	errs := make([]error, workers)
	for i := range tokens {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			tokens[i], errs[i] = claimPaymentNotification(ctx, client, 1, "trade-1")
		}(i)
	}
	close(start)
	wg.Wait()
	var previousToken string
	var claimed int
	for i, token := range tokens {
		require.NoError(t, errs[i])
		if token != "" {
			previousToken = token
			claimed++
		}
	}
	require.Equal(t, 1, claimed)
	_, err = db.ExecContext(ctx, `UPDATE payment_notification_inbox SET lease_until=$1`, time.Now().UTC().Add(-time.Second))
	require.NoError(t, err)
	newToken, err := claimPaymentNotification(ctx, client, 1, "trade-1")
	require.NoError(t, err)
	require.NotEmpty(t, newToken)
	require.NotEqual(t, previousToken, newToken)
	result, err := db.ExecContext(ctx, `DELETE FROM payment_notification_inbox WHERE order_id=1 AND trade_no='trade-1' AND lease_token=$1`, previousToken)
	require.NoError(t, err)
	deleted, err := result.RowsAffected()
	require.NoError(t, err)
	require.Zero(t, deleted, "a stale worker must not delete the current claim")
	_, err = db.ExecContext(ctx, `DELETE FROM payment_orders WHERE id=1`)
	require.NoError(t, err)
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM payment_notification_inbox`).Scan(&count))
	require.Zero(t, count)
}
