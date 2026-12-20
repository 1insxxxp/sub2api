//go:build localprobe && !integration

package repository

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"sort"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/stretchr/testify/require"
)

// This explicitly opted-in probe migrates only rollup storage in the local
// restored clone. It never changes usage rows or production configuration.
func TestModelRollupsRestoredPersistentLocal(t *testing.T) {
	if os.Getenv("SUB2API_MODEL_ROLLUP_RESTORED_WRITE_PROBE") != "1" {
		t.Skip("requires explicit local restored-database write opt-in")
	}
	require.Equal(t, "127.0.0.1", os.Getenv("DATABASE_HOST"))
	require.Equal(t, "55429", os.Getenv("DATABASE_PORT"))
	name := os.Getenv("DATABASE_DBNAME")
	require.Equal(t, "sub2_production_dev_20261203", name)
	dsn := url.URL{Scheme: "postgres", Host: "127.0.0.1:55429", Path: "/" + name,
		User: url.UserPassword(os.Getenv("DATABASE_USER"), os.Getenv("DATABASE_PASSWORD"))}
	dsn.RawQuery = url.Values{"sslmode": {"disable"}, "connect_timeout": {"3"}, "application_name": {"sub2-model-rollup-local-write-probe"},
		"options": {"-c statement_timeout=120000 -c lock_timeout=1000 -c max_parallel_workers_per_gather=0"}}.Encode()
	db, err := sql.Open("postgres", dsn.String())
	require.NoError(t, err)
	db.SetMaxOpenConns(3)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	require.NoError(t, timezone.Init("Asia/Shanghai"))
	var usageRows int64
	var first, latest time.Time
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*), MIN(created_at), MAX(created_at) FROM usage_logs`).Scan(&usageRows, &first, &latest))
	require.Greater(t, usageRows, int64(1_000_000))
	require.True(t, latest.After(first))
	migration, err := os.ReadFile("../../migrations/300_model_dashboard_rollups.sql")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, string(migration))
	require.NoError(t, err)
	state := func() string {
		var value string
		require.NoError(t, db.QueryRowContext(ctx, `SELECT json_build_array(enabled, ready, closed_before, model_ready)::text FROM usage_dashboard_rollup_state WHERE id=1`).Scan(&value))
		return value
	}
	var triggerCount int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pg_trigger WHERE tgrelid='usage_logs'::regclass AND NOT tgisinternal AND tgname LIKE 'dashboard_usage_%_capture'`).Scan(&triggerCount))
	initialState := state()
	initialTriggers := triggerCount
	var initialEnabled, initialReady, initialModelReady bool
	var initialBoundary time.Time
	require.NoError(t, db.QueryRowContext(ctx, `SELECT enabled,ready,model_ready,closed_before FROM usage_dashboard_rollup_state WHERE id=1`).Scan(&initialEnabled, &initialReady, &initialModelReady, &initialBoundary))
	var initiallyEnabled bool
	require.NoError(t, db.QueryRowContext(ctx, `SELECT enabled FROM usage_dashboard_rollup_state WHERE id=1`).Scan(&initiallyEnabled))
	require.False(t, initiallyEnabled, "local restored database must start with rollups disabled")
	require.Zero(t, triggerCount, "local restored database must start without capture triggers")
	defer func() {
		// Do not leave a test-only capture trigger on the local developer API.
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_, cleanupErr := db.ExecContext(cleanup, `SELECT disable_dashboard_usage_rollups()`)
		require.NoError(t, cleanupErr)
		var remaining int
		require.NoError(t, db.QueryRowContext(cleanup, `SELECT COUNT(*) FROM pg_trigger WHERE tgrelid='usage_logs'::regclass AND NOT tgisinternal AND tgname LIKE 'dashboard_usage_%_capture'`).Scan(&remaining))
		require.Zero(t, remaining)
		_, err := db.ExecContext(cleanup, `UPDATE usage_dashboard_rollup_state SET ready=FALSE, model_ready=FALSE WHERE id=1`)
		require.NoError(t, err)
	}()

	runner := newDashboardAggregationRepositoryWithSQL(db)

	// Measure a rolled-back 1,000-row write before and after capture. The
	// transaction leaves no usage row or capture event behind.
	var sampleIDBase int64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COALESCE(MAX(id),0)+1000000 FROM usage_logs`).Scan(&sampleIDBase))
	writeSample := func() float64 {
		t.Helper()
		started := time.Now()
		tx, err := db.BeginTx(ctx, nil)
		require.NoError(t, err)
		_, err = tx.ExecContext(ctx, `
			INSERT INTO usage_logs SELECT (jsonb_populate_record(NULL::usage_logs,
				to_jsonb(s) || jsonb_build_object('id', $1::bigint+s.rn, 'request_id', 'rollup-probe-'||$1::text||'-'||s.rn::text))).*
			FROM (SELECT u.*, row_number() OVER () AS rn FROM usage_logs u LIMIT 1000) s`, sampleIDBase)
		require.NoError(t, err)
		require.NoError(t, tx.Rollback())
		return float64(time.Since(started).Microseconds()) / 1000
	}
	cutoff := latest.UTC().Truncate(time.Hour)
	reuseCompletedBuild := !initialEnabled && !initialReady && !initialModelReady && !initialBoundary.Before(cutoff)
	if reuseCompletedBuild {
		_, err := db.ExecContext(ctx, `UPDATE usage_dashboard_rollup_state SET enabled=TRUE,ready=TRUE,model_ready=TRUE WHERE id=1`)
		require.NoError(t, err)
		t.Log("reusing the prior completed local data build for query verification")
	} else {
		baseline := []float64{writeSample(), writeSample(), writeSample()}
		activation, err := db.BeginTx(ctx, nil)
		require.NoError(t, err)
		_, err = activation.ExecContext(ctx, `SET LOCAL lock_timeout='100ms'; SELECT enable_dashboard_usage_rollups()`)
		require.NoError(t, err)
		require.NoError(t, activation.Commit())
		withCapture := []float64{writeSample(), writeSample(), writeSample()}
		sort.Float64s(baseline)
		sort.Float64s(withCapture)
		t.Logf("rollback_write_1000_rows baseline_median_ms=%.3f capture_median_ms=%.3f delta_ms=%.3f", baseline[1], withCapture[1], withCapture[1]-baseline[1])

		started := time.Now()
		for batch := 0; batch < 200; batch++ {
			if err := runner.SyncUserDashboardRollups(ctx, cutoff); err != nil {
				t.Fatalf("rollup batch %d: %v", batch, err)
			}
			var enabled, ready, modelReady bool
			var boundary time.Time
			require.NoError(t, db.QueryRowContext(ctx, `SELECT enabled,ready,model_ready,closed_before FROM usage_dashboard_rollup_state WHERE id=1`).Scan(&enabled, &ready, &modelReady, &boundary))
			require.True(t, enabled)
			if ready && modelReady && !boundary.Before(cutoff) {
				t.Logf("persistent_rollup_batches=%d elapsed_s=%.2f", batch+1, time.Since(started).Seconds())
				break
			}
			if batch%10 == 9 {
				t.Logf("persistent_rollup_progress batches=%d closed_before=%s", batch+1, boundary.Format(time.RFC3339))
			}
			if batch == 199 {
				t.Fatal("rollup builder did not reach cutoff in 200 batches")
			}
		}
	}
	if reuseCompletedBuild {
		baseline := []float64{writeSample(), writeSample(), writeSample()}
		// No capture trigger is left installed by the previous completed probe.
		sort.Float64s(baseline)
		t.Logf("rollback_write_1000_rows capture_disabled_median_ms=%.3f", baseline[1])
	}
	var modelBytes, userBytes int64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT pg_total_relation_size('usage_model_hourly_rollups'),pg_total_relation_size('usage_dashboard_hourly_rollups')`).Scan(&modelBytes, &userBytes))
	t.Logf("persistent_rollup_storage model_bytes=%d dashboard_bytes=%d", modelBytes, userBytes)
	end := latest.Add(time.Microsecond)
	start := end.AddDate(0, 0, -30)
	repo := newUsageLogRepositoryWithSQL(nil, db)
	repo.useDashboardRollups = true
	var userID, accountID, groupID int64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT user_id FROM usage_logs WHERE created_at >= $1 AND created_at < $2
		GROUP BY user_id ORDER BY SUM(input_tokens+output_tokens+cache_creation_tokens+cache_read_tokens) DESC,user_id LIMIT 1`, start, end).Scan(&userID))
	require.NoError(t, db.QueryRowContext(ctx, `SELECT account_id FROM usage_logs WHERE created_at >= $1 AND created_at < $2
		GROUP BY account_id ORDER BY SUM(input_tokens+output_tokens+cache_creation_tokens+cache_read_tokens) DESC,account_id LIMIT 1`, start, end).Scan(&accountID))
	require.NoError(t, db.QueryRowContext(ctx, `SELECT group_id FROM usage_logs WHERE created_at >= $1 AND created_at < $2 AND group_id IS NOT NULL
		GROUP BY group_id ORDER BY SUM(input_tokens+output_tokens+cache_creation_tokens+cache_read_tokens) DESC,group_id LIMIT 1`, start, end).Scan(&groupID))
	for _, tc := range []struct {
		source  string
		filters UsageLogFilters
	}{
		{usagestats.ModelSourceRequested, UsageLogFilters{}},
		{usagestats.ModelSourceUpstream, UsageLogFilters{}},
		{usagestats.ModelSourceMapping, UsageLogFilters{}},
		{usagestats.ModelSourceRequested, UsageLogFilters{UserID: userID}},
		{usagestats.ModelSourceRequested, UsageLogFilters{AccountID: accountID}},
		{usagestats.ModelSourceRequested, UsageLogFilters{GroupID: groupID}},
	} {
		repo.useDashboardRollups = false
		rawStart := time.Now()
		want, e := repo.GetModelStatsWithUsageFiltersBySource(ctx, start, end, tc.filters, tc.source)
		require.NoError(t, e)
		rawMS := float64(time.Since(rawStart).Microseconds()) / 1000
		repo.useDashboardRollups = true
		projectedStart := time.Now()
		got, e := repo.GetModelStatsWithUsageFiltersBySource(ctx, start, end, tc.filters, tc.source)
		require.NoError(t, e)
		projectedMS := float64(time.Since(projectedStart).Microseconds()) / 1000
		require.Equal(t, want, got, "source=%s filters=%+v", tc.source, tc.filters)
		t.Logf("restored_model_query source=%s filters=%+v raw_ms=%.2f projected_ms=%.2f models=%d", tc.source, tc.filters, rawMS, projectedMS, len(got))
	}
	var finalState string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT json_build_array(enabled,ready,closed_before,model_ready)::text FROM usage_dashboard_rollup_state WHERE id=1`).Scan(&finalState))
	require.NotEqual(t, initialState, finalState)
	_ = finalState
	_ = initialTriggers
}
