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

func TestRefundReconcilePostgresMigrationAndConcurrentClaims(t *testing.T) {
	db := startCheckinRewardCampaignServicePostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err := db.ExecContext(ctx, `CREATE TABLE payment_audit_logs (id BIGINT PRIMARY KEY)`)
	require.NoError(t, err)
	migration, err := os.ReadFile("../../migrations/285_payment_refund_reconcile_schedule.sql")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, string(migration))
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO payment_audit_logs(id) VALUES (1)`)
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
			claims[i], errs[i] = claimRefundReconcile(ctx, client, 1)
		}(i)
	}
	close(start)
	wg.Wait()
	var claimed int
	for i := range claims {
		require.NoError(t, errs[i])
		if claims[i] {
			claimed++
		}
	}
	require.Equal(t, 1, claimed)
	_, err = db.ExecContext(ctx, `UPDATE payment_refund_reconcile_schedule SET lease_until=now()-interval '1 second' WHERE audit_id=1`)
	require.NoError(t, err)
	claimedAgain, err := claimRefundReconcile(ctx, client, 1)
	require.NoError(t, err)
	require.True(t, claimedAgain)
	_, err = db.ExecContext(ctx, `DELETE FROM payment_audit_logs WHERE id=1`)
	require.NoError(t, err)
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM payment_refund_reconcile_schedule`).Scan(&count))
	require.Zero(t, count)
}
