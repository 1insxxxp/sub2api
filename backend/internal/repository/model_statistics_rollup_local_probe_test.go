//go:build localprobe && !integration

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/stretchr/testify/require"
)

// This experiment covers only the tested time range and unfiltered/user model
// statistics. It never creates persistent summaries or capture triggers.
func TestModelStatisticsRollupRestoredDataLocal(t *testing.T) {
	if os.Getenv("SUB2API_MODEL_STATS_ROLLUP_LOCAL_PROBE") != "1" {
		t.Skip("requires explicit opt-in for a temporary model-statistics projection")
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
	_, err = conn.ExecContext(ctx, `CREATE TEMP TABLE model_statistics_projection (
		bucket_start TIMESTAMPTZ, user_id BIGINT, requested_label TEXT, upstream_label TEXT, mapping_label TEXT,
		requests BIGINT, input_tokens BIGINT, output_tokens BIGINT, cache_creation_tokens BIGINT,
		cache_read_tokens BIGINT, total_tokens BIGINT, cost NUMERIC, actual_cost NUMERIC,
		net_actual_cost NUMERIC, account_cost NUMERIC);
		CREATE INDEX ON pg_temp.model_statistics_projection (bucket_start,user_id)`)
	require.NoError(t, err)
	_, err = conn.ExecContext(ctx, `SET default_transaction_read_only=on`)
	require.NoError(t, err)
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	require.NoError(t, err)
	defer tx.Rollback()
	var temporary bool
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT relpersistence='t' FROM pg_class
		WHERE oid='pg_temp.model_statistics_projection'::regclass`).Scan(&temporary))
	require.True(t, temporary)
	var readOnly string
	require.NoError(t, tx.QueryRowContext(ctx, `SHOW transaction_read_only`).Scan(&readOnly))
	require.Equal(t, "on", readOnly)
	var latest time.Time
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT MAX(created_at) FROM public.usage_logs`).Scan(&latest))
	end := latest.Add(time.Microsecond)
	start := end.AddDate(0, 0, -30)
	from := start.UTC().Truncate(time.Hour)
	first := from
	if first.Before(start) {
		first = first.Add(time.Hour)
	}
	boundary := latest.UTC().Truncate(24 * time.Hour)
	require.True(t, first.Before(boundary))
	requested := resolveModelDimensionExpression(usagestats.ModelSourceRequested)
	upstream := resolveModelDimensionExpression(usagestats.ModelSourceUpstream)
	mapping := resolveModelDimensionExpression(usagestats.ModelSourceMapping)
	started := time.Now()
	_, err = tx.ExecContext(ctx, fmt.Sprintf(`INSERT INTO pg_temp.model_statistics_projection
		SELECT date_bin(INTERVAL '1 hour',created_at,TIMESTAMPTZ 'epoch'), user_id, %s, %s, %s,
			COUNT(*), SUM(input_tokens), SUM(output_tokens), SUM(cache_creation_tokens), SUM(cache_read_tokens),
			SUM(input_tokens+output_tokens+cache_creation_tokens+cache_read_tokens),
			SUM(total_cost), SUM(actual_cost), SUM(GREATEST(actual_cost-compensated_cost,0)),
			SUM(COALESCE(account_stats_cost,total_cost)*COALESCE(account_rate_multiplier,1))
		FROM public.usage_logs WHERE created_at >= $1 AND created_at < $2 GROUP BY 1,2,3,4,5`,
		requested, upstream, mapping), from, boundary)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `ANALYZE pg_temp.model_statistics_projection`)
	require.NoError(t, err)
	buildMS := float64(time.Since(started).Microseconds()) / 1000
	var rowCount, requests, tailRows, userID int64
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(SUM(requests),0)
		FROM pg_temp.model_statistics_projection`).Scan(&rowCount, &requests))
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM public.usage_logs
		WHERE created_at >= $1 AND created_at < $2`, boundary, end).Scan(&tailRows))
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT user_id FROM pg_temp.model_statistics_projection
		GROUP BY user_id ORDER BY SUM(requests) DESC,user_id LIMIT 1`).Scan(&userID))
	require.Positive(t, requests)
	require.Positive(t, tailRows)
	t.Logf("model_projection source_requests=%d rollup_rows=%d raw_tail_rows=%d build_ms=%.3f",
		requests, rowCount, tailRows, buildMS)
	for _, tc := range []struct {
		source, label, expression string
		userID                    int64
	}{
		{usagestats.ModelSourceRequested, "requested_label", requested, 0},
		{usagestats.ModelSourceUpstream, "upstream_label", upstream, 0},
		{usagestats.ModelSourceMapping, "mapping_label", mapping, 0},
		{usagestats.ModelSourceRequested, "requested_label", requested, userID},
	} {
		repo := newUsageLogRepositoryWithSQL(nil, tx)
		started := time.Now()
		want, err := repo.GetModelStatsWithUsageFiltersBySource(ctx, start, end,
			usagestats.UsageLogFilters{UserID: tc.userID}, tc.source)
		require.NoError(t, err)
		t.Logf("model_sample source=%s selected_user=%t projected=false elapsed_ms=%.3f models=%d",
			tc.source, tc.userID != 0, float64(time.Since(started).Microseconds())/1000, len(want))
		query := fmt.Sprintf(`WITH measures AS (
			SELECT %s AS model, requests, input_tokens, output_tokens, cache_creation_tokens,
				cache_read_tokens, total_tokens, cost, actual_cost, net_actual_cost, account_cost
			FROM pg_temp.model_statistics_projection WHERE bucket_start >= $2 AND bucket_start < $3
				AND ($5::bigint=0 OR user_id=$5)
			UNION ALL SELECT %s,1::bigint,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens,
				input_tokens+output_tokens+cache_creation_tokens+cache_read_tokens,total_cost,actual_cost,
				GREATEST(actual_cost-compensated_cost,0),COALESCE(account_stats_cost,total_cost)*COALESCE(account_rate_multiplier,1)
			FROM public.usage_logs WHERE created_at >= $1 AND created_at < $2 AND ($5::bigint=0 OR user_id=$5)
			UNION ALL SELECT %s,1::bigint,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens,
				input_tokens+output_tokens+cache_creation_tokens+cache_read_tokens,total_cost,actual_cost,
				GREATEST(actual_cost-compensated_cost,0),COALESCE(account_stats_cost,total_cost)*COALESCE(account_rate_multiplier,1)
			FROM public.usage_logs WHERE created_at >= $3 AND created_at < $4 AND ($5::bigint=0 OR user_id=$5)
		) SELECT model,SUM(requests),COALESCE(SUM(input_tokens),0),COALESCE(SUM(output_tokens),0),
			COALESCE(SUM(cache_creation_tokens),0),COALESCE(SUM(cache_read_tokens),0),COALESCE(SUM(total_tokens),0),
			COALESCE(SUM(cost),0),COALESCE(SUM(actual_cost),0),COALESCE(SUM(net_actual_cost),0),COALESCE(SUM(account_cost),0)
		FROM measures GROUP BY model ORDER BY COALESCE(SUM(total_tokens),0) DESC`, tc.label, tc.expression, tc.expression)
		for round := range 3 {
			started := time.Now()
			rows, err := tx.QueryContext(ctx, query, start, first, boundary, end, tc.userID)
			require.NoError(t, err)
			got, err := scanModelStatsRows(rows)
			require.NoError(t, err)
			require.NoError(t, rows.Close())
			t.Logf("model_sample source=%s selected_user=%t projected=true round=%d elapsed_ms=%.3f models=%d",
				tc.source, tc.userID != 0, round, float64(time.Since(started).Microseconds())/1000, len(got))
			require.NotEmpty(t, got)
			require.ElementsMatch(t, want, got, "all model labels, token fields and four cost fields must agree")
			for i := 1; i < len(got); i++ {
				require.GreaterOrEqual(t, got[i-1].TotalTokens, got[i].TotalTokens)
			}
		}
	}
	require.NoError(t, tx.Rollback())
	require.Equal(t, before, state(), "persistent activation must remain unchanged")
}
