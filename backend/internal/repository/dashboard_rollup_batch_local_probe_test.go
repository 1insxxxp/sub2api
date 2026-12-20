//go:build localprobe && !integration

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestDashboardRollupBatchIsolatedLocal(t *testing.T) {
	if os.Getenv("SUB2API_ROLLUP_BATCH_LOCAL_PROBE") != "1" {
		t.Skip("requires explicit synthetic-schema write opt-in")
	}
	db := adminPerformanceProbeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	conn, err := db.Conn(ctx)
	require.NoError(t, err)
	defer conn.Close()
	schema := "dashboard_batch_probe_" + uuid.NewString()[:8]
	exec := func(q sqlExecutor, query string, args ...any) {
		t.Helper()
		_, err := q.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	exec(conn, `SET default_transaction_read_only = off`)
	exec(conn, `CREATE SCHEMA `+pq.QuoteIdentifier(schema))
	defer func() {
		_, cleanupErr := conn.ExecContext(context.Background(), `SET search_path TO public; DROP SCHEMA `+pq.QuoteIdentifier(schema)+` CASCADE; SET default_transaction_read_only = on`)
		require.NoError(t, cleanupErr)
	}()
	exec(conn, `SET search_path TO `+pq.QuoteIdentifier(schema))
	exec(conn, `CREATE TABLE usage_logs (
		id BIGINT PRIMARY KEY, user_id BIGINT NOT NULL, api_key_id BIGINT NOT NULL, account_id BIGINT NOT NULL, group_id BIGINT,
		input_tokens INT NOT NULL, output_tokens INT NOT NULL, cache_creation_tokens INT NOT NULL, cache_read_tokens INT NOT NULL,
		total_cost NUMERIC NOT NULL, actual_cost NUMERIC NOT NULL, compensated_cost NUMERIC NOT NULL, duration_ms INT,
		created_at TIMESTAMPTZ NOT NULL, model TEXT NOT NULL, requested_model TEXT, upstream_model TEXT,
		account_stats_cost NUMERIC, account_rate_multiplier NUMERIC, metadata TEXT,
		request_type SMALLINT, stream BOOLEAN, billing_type SMALLINT, billing_mode TEXT, image_count INT,
		upstream_model_mismatch BOOLEAN, native_compaction_v2 BOOLEAN);
		CREATE INDEX ON usage_logs(created_at);
		CREATE INDEX ON usage_logs(user_id, created_at);
		CREATE INDEX ON usage_logs(api_key_id, created_at)`)
	for _, name := range []string{"299_user_dashboard_rollups.sql", "300_model_dashboard_rollups.sql"} {
		migration, err := os.ReadFile(filepath.Join("..", "..", "migrations", name))
		require.NoError(t, err)
		exec(conn, string(migration))
	}
	exec(conn, `INSERT INTO usage_logs SELECT n, n%3+1, n%4+1, n%7+1, CASE WHEN n%11=0 THEN NULL ELSE n%5+1 END,
		100+n%23, 50+n%11, n%5, n%17, .0000000047*(n%19+1), .0000000013*(n%19+1), .0000000004*(n%19+1),
		CASE WHEN n%5=0 THEN NULL ELSE n%2000 END,
		TIMESTAMPTZ '2026-10-01 00:17:00+00' + n*INTERVAL '1 minute',
		'model-'||(n%5), CASE WHEN n%13=0 THEN ' ' ELSE 'req-'||(n%3) END,
		CASE WHEN n%17=0 THEN NULL ELSE 'up-'||(n%2) END, CASE WHEN n%7=0 THEN NULL ELSE .0000000019 END,
		CASE WHEN n%7=0 THEN NULL ELSE 1.25 END, '', 1, TRUE, 0, 'token', 0, FALSE, FALSE
		FROM generate_series(1, 10000) n`)
	exec(conn, `SELECT enable_dashboard_usage_rollups()`)
	cutoff := time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC)
	build := func(commit bool) time.Time {
		t.Helper()
		tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
		require.NoError(t, err)
		defer tx.Rollback()
		acquired, err := syncDashboardUsageRollupBatch(ctx, tx, cutoff)
		require.NoError(t, err)
		require.True(t, acquired)
		var boundary time.Time
		require.NoError(t, tx.QueryRowContext(ctx, `SELECT closed_before FROM usage_dashboard_rollup_state`).Scan(&boundary))
		if commit {
			require.NoError(t, tx.Commit())
		}
		return boundary
	}
	start := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	build(false)
	var ready bool
	require.NoError(t, conn.QueryRowContext(ctx, `SELECT ready FROM usage_dashboard_rollup_state`).Scan(&ready))
	require.False(t, ready, "rollback cannot publish partial aggregates")
	compare := func(stage string) {
		t.Helper()
		r := newUsageLogRepositoryWithSQL(nil, conn)
		for _, source := range []string{"requested", "upstream", "mapping"} {
			for _, filters := range []UsageLogFilters{{}, {UserID: 1}, {APIKeyID: 1}, {AccountID: 2}, {GroupID: 2}, {UserID: 1, AccountID: 2}, {Model: "req-1"}} {
				for _, offset := range []time.Duration{0, 17*time.Minute + time.Microsecond} {
					r.useDashboardRollups = false
					want, err := r.GetModelStatsWithUsageFiltersBySource(ctx, start.Add(offset), cutoff.Add(-offset), filters, source)
					require.NoError(t, err)
					r.useDashboardRollups = true
					got, err := r.GetModelStatsWithUsageFiltersBySource(ctx, start.Add(offset), cutoff.Add(-offset), filters, source)
					require.NoError(t, err)
					sort.Slice(want, func(i, j int) bool { return want[i].Model < want[j].Model })
					sort.Slice(got, func(i, j int) bool { return got[i].Model < got[j].Model })
					require.Equal(t, want, got, "%s source=%s filters=%+v offset=%s", stage, source, filters, offset)
				}
			}
		}
		t.Logf("exact_model_comparisons stage=%s count=42", stage)
	}
	for day := 1; day <= 8; day++ {
		require.True(t, start.Add(time.Duration(day)*24*time.Hour).Equal(build(true)))
		compare(fmt.Sprintf("day-%d", day))
	}
	// Changes span more dirty hours than one batch may repair.
	exec(conn, `UPDATE usage_logs SET compensated_cost=actual_cost, requested_model='changed', upstream_model='new-source', account_rate_multiplier=2.75 WHERE id%7=0;
		UPDATE usage_logs SET created_at=created_at-INTERVAL '2 days' WHERE id BETWEEN 5000 AND 5010;
		DELETE FROM usage_logs WHERE id BETWEEN 2000 AND 2020;
		INSERT INTO usage_logs SELECT 20001, user_id,api_key_id,account_id,group_id,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens,
		total_cost,actual_cost,compensated_cost,duration_ms,TIMESTAMPTZ '2026-09-30 22:00:00+00',model,requested_model,upstream_model,
		account_stats_cost,account_rate_multiplier,metadata,request_type,stream,billing_type,billing_mode,image_count,upstream_model_mismatch,native_compaction_v2 FROM usage_logs LIMIT 1`)
	compare("dirty")
	var dirty int
	require.NoError(t, conn.QueryRowContext(ctx, `SELECT COUNT(DISTINCT bucket_start) FROM usage_dashboard_rollup_changes`).Scan(&dirty))
	require.Greater(t, dirty, 24)
	for dirty > 0 {
		build(true)
		compare("repair")
		var next int
		require.NoError(t, conn.QueryRowContext(ctx, `SELECT COUNT(DISTINCT bucket_start) FROM usage_dashboard_rollup_changes`).Scan(&next))
		require.Less(t, next, dirty)
		dirty = next
	}
	// Committed lower event IDs must survive a builder that already observed a
	// higher event ID. The append-only capture cannot use MAX(id) as a watermark.
	peer, err := db.Conn(ctx)
	require.NoError(t, err)
	defer peer.Close()
	exec(peer, `SET default_transaction_read_only=off; SET search_path TO `+pq.QuoteIdentifier(schema))
	late, err := peer.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer late.Rollback()
	exec(late, `UPDATE usage_logs SET output_tokens=output_tokens+33 WHERE id=10`)
	exec(conn, `UPDATE usage_logs SET output_tokens=output_tokens+11 WHERE id=20`)
	build(true)
	require.NoError(t, late.Commit())
	compare("late-commit")
	build(true)
	compare("late-repaired")
	exec(peer, `SET search_path TO public; SET default_transaction_read_only=on`)
	// Truncation invalidates summaries and the next bounded build starts fresh.
	exec(conn, `TRUNCATE usage_logs`)
	compare("truncate")
	build(true)
	compare("empty")
}
