package repository

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

// Run against a local scratch transaction; nothing is committed.
func TestOnlinePrincipalPostgresReport(t *testing.T) {
	dsn := os.Getenv("SUB2_PRINCIPAL_TEST_DSN")
	if dsn == "" {
		t.Skip("local PostgreSQL DSN not configured")
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	_, err = tx.Exec(`CREATE SCHEMA principal_wallet_test; SET LOCAL search_path TO principal_wallet_test;
	CREATE TABLE users(id bigint primary key, balance numeric, gift_balance numeric, deleted_at timestamptz, updated_at timestamptz);
	CREATE TABLE usage_logs(api_key_id bigint,user_id bigint,request_id text,created_at timestamptz,actual_cost numeric);
	INSERT INTO users VALUES(1,50,0,NULL,now()); INSERT INTO usage_logs VALUES(2,1,'old',now()-interval '1 hour',18);`)
	require.NoError(t, err)
	migration, err := os.ReadFile("../../migrations/279_online_principal_consumption.sql")
	require.NoError(t, err)
	_, err = tx.Exec(string(migration))
	require.NoError(t, err)
	_, err = tx.Exec("UPDATE users SET balance=balance+110,online_principal=online_principal+100 WHERE id=1")
	require.NoError(t, err)
	require.NoError(t, allocateLockedPrincipal(ctx, tx, 1, 2, "new", 70))
	_, _, _, err = deductUsageBillingBalance(ctx, tx, 1, 70)
	require.NoError(t, err)
	_, err = tx.Exec("INSERT INTO usage_logs VALUES(2,1,'new',clock_timestamp(),70)")
	require.NoError(t, err)
	var historic, newSpend, principal, balance float64
	err = tx.QueryRow(`SELECT (SELECT funded_cost FROM commission_funded_usage WHERE request_id='old'),
	(SELECT funded_cost FROM commission_funded_usage WHERE request_id='new'), online_principal,balance FROM users WHERE id=1`).Scan(&historic, &newSpend, &principal, &balance)
	require.NoError(t, err)
	require.Equal(t, 18.0, historic)
	require.Equal(t, 10.0, newSpend)
	require.Equal(t, 90.0, principal)
	require.Equal(t, 90.0, balance)
	_, err = tx.Exec("UPDATE users SET balance=balance+20 WHERE id=1")
	require.NoError(t, err)
	cmds := []*service.UsageBillingCommand{{UserID: 1, APIKeyID: 2, RequestID: "batch-a", BalanceCost: 15}, {UserID: 1, APIKeyID: 2, RequestID: "batch-b", BalanceCost: 15}}
	out := make([]service.UsageBillingBatchOutcome, 2)
	for i := range out {
		out[i].Result = &service.UsageBillingApplyResult{}
	}
	require.NoError(t, applyUsageBillingBatchBalance(ctx, tx, 1, cmds, []bool{true, true}, out))
	var batchCost float64
	require.NoError(t, tx.QueryRow("SELECT amount FROM online_principal_allocations WHERE request_id='batch-b'").Scan(&batchCost))
	require.Equal(t, 10.0, batchCost)
}
