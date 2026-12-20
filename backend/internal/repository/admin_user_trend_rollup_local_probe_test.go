//go:build localprobe && !integration

package repository

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The projection is intentionally limited to these probes' requested windows.
// No persistent rollup, capture trigger or production configuration is changed.
func TestAdminUserTrendRollupRestoredDataLocal(t *testing.T) {
	if os.Getenv("SUB2API_ADMIN_TREND_ROLLUP_LOCAL_PROBE") != "1" {
		t.Skip("requires explicit opt-in for the full-window temporary projection")
	}
	db := adminPerformanceProbeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	conn, err := db.Conn(ctx)
	require.NoError(t, err)
	defer conn.Close()
	state := func() string {
		var value string
		require.NoError(t, conn.QueryRowContext(ctx, `SELECT json_build_array(s.enabled,s.ready,s.closed_before,
			(SELECT COUNT(*) FROM pg_trigger t JOIN pg_proc p ON p.oid=t.tgfoid
			WHERE t.tgrelid='public.usage_logs'::regclass AND p.proname LIKE 'capture_dashboard_usage_%'))::text
			FROM public.usage_dashboard_rollup_state s WHERE id=1`).Scan(&value))
		return value
	}
	before := state()
	_, err = conn.ExecContext(ctx, `SET default_transaction_read_only=off`)
	require.NoError(t, err)
	_, err = conn.ExecContext(ctx, `CREATE TEMP TABLE usage_dashboard_rollup_state (LIKE public.usage_dashboard_rollup_state INCLUDING INDEXES);
		CREATE TEMP TABLE usage_dashboard_hourly_rollups (LIKE public.usage_dashboard_hourly_rollups INCLUDING INDEXES);
		CREATE TEMP TABLE usage_dashboard_rollup_changes (id BIGINT,bucket_start TIMESTAMPTZ)`)
	require.NoError(t, err)
	_, err = conn.ExecContext(ctx, `SET default_transaction_read_only=on`)
	require.NoError(t, err)
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	require.NoError(t, err)
	defer tx.Rollback()
	var temporary bool
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT bool_and(c.relpersistence='t') FROM pg_class c
		WHERE c.oid IN ('usage_dashboard_rollup_state'::regclass,'usage_dashboard_hourly_rollups'::regclass,
		'usage_dashboard_rollup_changes'::regclass)`).Scan(&temporary))
	require.True(t, temporary)
	_, err = tx.ExecContext(ctx, `SELECT set_config('TimeZone','Asia/Shanghai',true)`)
	require.NoError(t, err)
	var latest time.Time
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT MAX(created_at) FROM public.usage_logs`).Scan(&latest))
	end := latest.Add(time.Microsecond)
	from := end.AddDate(0, 0, -30).UTC().Truncate(time.Hour)
	boundary := latest.UTC().Truncate(24 * time.Hour)
	require.True(t, from.Before(boundary))
	started := time.Now()
	_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_dashboard_hourly_rollups
		SELECT date_bin(INTERVAL '1 hour',ul.created_at,TIMESTAMPTZ 'epoch'),
			ul.user_id,ul.api_key_id,ul.account_id,COALESCE(ul.group_id,0),ul.actual_cost>0,
			COUNT(*),SUM(input_tokens),SUM(output_tokens),SUM(cache_creation_tokens),SUM(cache_read_tokens),
			SUM(total_cost),SUM(actual_cost),SUM(GREATEST(actual_cost-compensated_cost,0)),
			COALESCE(SUM(duration_ms),0),COUNT(duration_ms)
		FROM public.usage_logs ul WHERE created_at >= $1 AND created_at < $2 GROUP BY 1,2,3,4,5,6`, from, boundary)
	require.NoError(t, err)
	buildMS := float64(time.Since(started).Microseconds()) / 1000
	_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_dashboard_rollup_state
		(id,enabled,ready,closed_before,updated_at) VALUES (1,TRUE,TRUE,$1,NOW())`, boundary)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `ANALYZE pg_temp.usage_dashboard_hourly_rollups`)
	require.NoError(t, err)
	var rows, requests, tailRows int64
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(SUM(requests),0) FROM pg_temp.usage_dashboard_hourly_rollups`).Scan(&rows, &requests))
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM public.usage_logs WHERE created_at >= $1 AND created_at < $2`, boundary, end).Scan(&tailRows))
	require.Positive(t, requests)
	require.Positive(t, tailRows)
	t.Logf("admin_trend_projection source_requests=%d rollup_rows=%d raw_tail_rows=%d build_ms=%.3f", requests, rows, tailRows, buildMS)
	var baseline30 []UserUsageTrendPoint
	for _, days := range []int{1, 30} {
		start := end.AddDate(0, 0, -days)
		require.False(t, start.Before(from), "the temporary projection is only complete inside this window")
		for _, metric := range []string{"tokens", "actual_cost"} {
			var baseline []UserUsageTrendPoint
			for round := range 3 {
				order := []bool{false, true}
				if round%2 == 1 {
					order = []bool{true, false}
				}
				for _, rollupEnabled := range order {
					if !rollupEnabled && round >= 2 {
						continue
					}
					repo := newUsageLogRepositoryWithSQL(nil, tx)
					repo.useDashboardRollups = rollupEnabled
					started := time.Now()
					got, err := repo.GetUserUsageTrend(ctx, start, end, "day", 12, metric)
					require.NoError(t, err)
					t.Logf("admin_trend_sample days=%d metric=%s rollup_enabled=%t round=%d elapsed_ms=%.3f buckets=%d",
						days, metric, rollupEnabled, round, float64(time.Since(started).Microseconds())/1000, len(got))
					require.NotEmpty(t, got)
					if baseline == nil {
						baseline = got
					}
					require.ElementsMatch(t, baseline, got, "all selected users, dates and metrics must agree")
				}
			}
			if days == 30 && metric == "tokens" {
				baseline30 = baseline
			}
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_dashboard_rollup_changes
		SELECT i,bucket_start FROM (SELECT MIN(bucket_start) AS bucket_start FROM pg_temp.usage_dashboard_hourly_rollups) h
		CROSS JOIN generate_series(1,2) i`)
	require.NoError(t, err)
	repo := newUsageLogRepositoryWithSQL(nil, tx)
	repo.useDashboardRollups = true
	started = time.Now()
	got, err := repo.GetUserUsageTrend(ctx, end.AddDate(0, 0, -30), end, "day", 12, "tokens")
	require.NoError(t, err)
	t.Logf("admin_trend_dirty elapsed_ms=%.3f", float64(time.Since(started).Microseconds())/1000)
	require.ElementsMatch(t, baseline30, got)
	require.NoError(t, tx.Rollback())
	require.Equal(t, before, state(), "persistent rollup activation must remain unchanged")
}
