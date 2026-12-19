//go:build integration

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

type dashboardRollupFixture struct {
	t      *testing.T
	ctx    context.Context
	conn   *sql.Conn
	schema string
}

func newDashboardRollupFixture(t *testing.T) *dashboardRollupFixture {
	return newDashboardRollupFixtureRows(t, 5000)
}

func newDashboardRollupFixtureRows(t *testing.T, rows int) *dashboardRollupFixture {
	t.Helper()
	f := &dashboardRollupFixture{t: t, ctx: context.Background(), schema: "dashboard_probe_" + uuid.NewString()[:8]}
	var err error
	f.conn, err = integrationDB.Conn(f.ctx)
	require.NoError(t, err)
	f.exec(f.conn, `CREATE SCHEMA `+pq.QuoteIdentifier(f.schema))
	f.exec(f.conn, `SET search_path TO `+pq.QuoteIdentifier(f.schema)+`, public`)
	t.Cleanup(func() {
		_, cleanupErr := f.conn.ExecContext(f.ctx, `DROP SCHEMA `+pq.QuoteIdentifier(f.schema)+` CASCADE`)
		require.NoError(t, cleanupErr)
		_, cleanupErr = f.conn.ExecContext(f.ctx, `SET search_path TO public`)
		require.NoError(t, cleanupErr)
		require.NoError(t, f.conn.Close())
	})
	f.exec(f.conn, `CREATE TABLE usage_logs (
		id BIGINT PRIMARY KEY, user_id BIGINT NOT NULL, api_key_id BIGINT NOT NULL,
		account_id BIGINT NOT NULL, group_id BIGINT, input_tokens INT NOT NULL DEFAULT 0,
		output_tokens INT NOT NULL DEFAULT 0, cache_creation_tokens INT NOT NULL DEFAULT 0,
		cache_read_tokens INT NOT NULL DEFAULT 0, total_cost NUMERIC(20,10) NOT NULL DEFAULT 0,
		actual_cost NUMERIC(20,10) NOT NULL DEFAULT 0, compensated_cost NUMERIC(20,10) NOT NULL DEFAULT 0,
		duration_ms INT, created_at TIMESTAMPTZ NOT NULL, metadata TEXT);
		CREATE INDEX ON usage_logs(user_id, created_at);
		CREATE INDEX ON usage_logs(api_key_id, created_at);
		CREATE INDEX ON usage_logs(created_at);
		CREATE TABLE accounts (id BIGINT PRIMARY KEY, platform TEXT);
		CREATE TABLE groups (id BIGINT PRIMARY KEY, platform TEXT);
		CREATE TABLE api_keys (id BIGINT PRIMARY KEY, user_id BIGINT, status TEXT, deleted_at TIMESTAMPTZ);
		INSERT INTO accounts SELECT n, (ARRAY['gemini','openai','anthropic','antigravity'])[n % 4 + 1] FROM generate_series(1, 7) n;
		INSERT INTO groups SELECT n, CASE WHEN n % 2 = 0 THEN 'composite' ELSE '' END FROM generate_series(1, 5) n;
		INSERT INTO api_keys SELECT n, n % 3 + 1, 'active', NULL FROM generate_series(1, 4) n`)
	migration, err := os.ReadFile(filepath.Join("..", "..", "migrations", "299_user_dashboard_rollups.sql"))
	require.NoError(t, err)
	f.exec(f.conn, string(migration))
	f.exec(f.conn, `INSERT INTO usage_logs
		SELECT n, n % 3 + 1, n % 4 + 1, n % 7 + 1,
			CASE WHEN n % 13 = 0 THEN NULL ELSE n % 5 + 1 END,
			100 + n % 23, 50 + n % 11, n % 5, n % 17,
			0.0000000047 * (n % 19 + 1), CASE WHEN n % 11 = 0 THEN 0 ELSE 0.0000000013 * (n % 19 + 1) END,
			0.0000000004 * (n % 19 + 1), CASE WHEN n % 5 = 0 THEN NULL ELSE n % 2000 END,
			TIMESTAMPTZ '2026-11-02 00:00:00+00' - ((n % 61) * INTERVAL '1 day') + ((n % 86400) * INTERVAL '1 second'), ''
		FROM generate_series(1, $1::int) n`, rows)
	return f
}

func (f *dashboardRollupFixture) exec(q sqlExecutor, query string, args ...any) {
	f.t.Helper()
	_, err := q.ExecContext(f.ctx, query, args...)
	require.NoError(f.t, err)
}

func (f *dashboardRollupFixture) peer() *sql.Conn {
	f.t.Helper()
	conn, err := integrationDB.Conn(f.ctx)
	require.NoError(f.t, err)
	f.exec(conn, `SET search_path TO `+pq.QuoteIdentifier(f.schema)+`, public`)
	f.t.Cleanup(func() {
		_, err := conn.ExecContext(f.ctx, `SET search_path TO public`)
		require.NoError(f.t, err)
		require.NoError(f.t, conn.Close())
	})
	return conn
}

func (f *dashboardRollupFixture) begin(conn *sql.Conn) *sql.Tx {
	f.t.Helper()
	tx, err := conn.BeginTx(f.ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	require.NoError(f.t, err)
	f.t.Cleanup(func() { _ = tx.Rollback() })
	return tx
}

func (f *dashboardRollupFixture) activate() {
	f.t.Helper()
	tx := f.begin(f.conn)
	f.exec(tx, `SET LOCAL lock_timeout = '100ms'; SELECT enable_dashboard_usage_rollups()`)
	require.NoError(f.t, tx.Commit())
}

func (f *dashboardRollupFixture) build() {
	f.t.Helper()
	tx := f.begin(f.conn)
	acquired, err := syncDashboardUsageRollups(f.ctx, tx, time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC))
	require.NoError(f.t, err)
	require.True(f.t, acquired)
	require.NoError(f.t, tx.Commit())
}

func (f *dashboardRollupFixture) stats(projected bool, scope string, id int64, today, recent time.Time) string {
	f.t.Helper()
	source := `SELECT created_at, user_id, api_key_id, account_id, group_id,
		1::bigint AS requests, input_tokens::bigint, output_tokens::bigint,
		cache_creation_tokens::bigint, cache_read_tokens::bigint, total_cost, actual_cost,
		GREATEST(actual_cost - compensated_cost, 0) AS net_actual_cost,
		COALESCE(duration_ms, 0)::bigint AS duration_sum,
		CASE WHEN duration_ms IS NULL THEN 0 ELSE 1 END::bigint AS duration_count
		FROM usage_logs WHERE ` + scope + ` = $1`
	args := []any{id, today, recent}
	if projected {
		source = dashboardUsageSource(scope, true)
		boundary := today.UTC().Truncate(time.Hour)
		if recent.Before(boundary) {
			boundary = recent.UTC().Truncate(time.Hour)
		}
		args = append(args, boundary)
	}
	query := `WITH source AS (` + source + `), dimensions AS (
		SELECT account_id, group_id, actual_cost > 0 AS billable,
			SUM(requests) AS requests, SUM(input_tokens) AS input_tokens, SUM(output_tokens) AS output_tokens,
			SUM(cache_creation_tokens) AS cache_creation, SUM(cache_read_tokens) AS cache_read,
			SUM(total_cost) AS cost, SUM(actual_cost) AS actual, SUM(net_actual_cost) AS net,
			SUM(duration_sum) AS duration_sum, SUM(duration_count) AS duration_count,
			SUM(requests) FILTER (WHERE created_at >= $2) AS today_requests,
			SUM(actual_cost) FILTER (WHERE created_at >= $2) AS today_actual,
			SUM(requests) FILTER (WHERE created_at >= $3) AS recent_requests,
			SUM(input_tokens + output_tokens) FILTER (WHERE created_at >= $3) AS recent_tokens
		FROM source GROUP BY account_id, group_id, actual_cost > 0
	) SELECT COALESCE(jsonb_agg(to_jsonb(d) ORDER BY account_id, group_id, billable), '[]'::jsonb)::text FROM dimensions d`
	var result string
	require.NoError(f.t, scanSingleRow(f.ctx, f.conn, query, args, &result))
	return result
}

func (f *dashboardRollupFixture) check() {
	f.t.Helper()
	for _, zone := range []string{"UTC", "Asia/Shanghai", "America/New_York", "Asia/Kathmandu"} {
		location, err := time.LoadLocation(zone)
		require.NoError(f.t, err)
		today := time.Date(2026, 11, 2, 0, 0, 0, 0, location)
		for _, scope := range []string{"user_id", "api_key_id"} {
			for _, id := range []int64{1, 2, 3, 4, 999} {
				require.JSONEq(f.t, f.stats(false, scope, id, today, today.Add(-3*time.Minute)),
					f.stats(true, scope, id, today, today.Add(-3*time.Minute)), "%s %s=%d", zone, scope, id)
			}
		}
	}
	// Exercise the production repository methods, including platform joins,
	// weighted duration and the different user/key throughput definitions.
	repo := newUsageLogRepositoryWithSQL(nil, f.conn)
	for _, id := range []int64{1, 2, 3, 4, 999} {
		want, err := repo.GetUserDashboardStats(f.ctx, id)
		require.NoError(f.t, err)
		wantKey, err := repo.GetAPIKeyDashboardStats(f.ctx, id)
		require.NoError(f.t, err)
		repo.useDashboardRollups = true
		got, err := repo.GetUserDashboardStats(f.ctx, id)
		require.NoError(f.t, err)
		gotKey, err := repo.GetAPIKeyDashboardStats(f.ctx, id)
		require.NoError(f.t, err)
		require.ElementsMatch(f.t, want.ByPlatform, got.ByPlatform)
		want.ByPlatform, got.ByPlatform = nil, nil
		require.Equal(f.t, want, got)
		require.Equal(f.t, wantKey, gotKey)
		repo.useDashboardRollups = false
	}
}

func TestUserDashboardRollupMutations(t *testing.T) {
	f := newDashboardRollupFixture(t)
	var count int
	require.NoError(t, scanSingleRow(f.ctx, f.conn, `SELECT COUNT(*) FROM pg_trigger WHERE tgrelid = 'usage_logs'::regclass AND NOT tgisinternal`, nil, &count))
	require.Zero(t, count, "migration alone must not install capture")
	f.check()
	f.activate()
	f.check()
	f.build()
	f.check()
	f.build()
	f.check()
	for _, change := range []string{
		`INSERT INTO usage_logs SELECT 6000, user_id, api_key_id, account_id, group_id, input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, total_cost, actual_cost, compensated_cost, duration_ms, created_at, '' FROM usage_logs WHERE id = 1`,
		`UPDATE usage_logs SET compensated_cost = actual_cost + 1, output_tokens = output_tokens + 7, duration_ms = NULL WHERE id = 1`,
		`DELETE FROM usage_logs WHERE id = 8`,
		`UPDATE usage_logs SET user_id = 2, api_key_id = 4, account_id = 20, group_id = NULL, created_at = created_at - INTERVAL '5 days' WHERE id = 15`,
		`UPDATE usage_logs SET created_at = TIMESTAMPTZ '2026-11-03 01:00:00+00' WHERE id = 6000`,
	} {
		f.exec(f.conn, change)
		f.check()
		f.build()
		f.check()
	}
	f.exec(f.conn, `UPDATE usage_logs SET metadata = 'unrelated' WHERE id = 1`)
	require.NoError(t, scanSingleRow(f.ctx, f.conn, `SELECT COUNT(*) FROM usage_dashboard_rollup_changes`, nil, &count))
	require.Zero(t, count, "unrelated metadata changes do not invalidate statistics")
	f.exec(f.conn, `UPDATE accounts SET platform = 'openai' WHERE id = 1; UPDATE groups SET platform = 'gemini' WHERE id = 2`)
	f.check()
	f.exec(f.conn, `TRUNCATE usage_logs`)
	f.check()
	f.build()
	f.check()
	f.exec(f.conn, `SELECT disable_dashboard_usage_rollups()`)
	f.check()
}

func TestUserDashboardRollupReaderKeepsSnapshotAcrossConcurrentWrites(t *testing.T) {
	f := newDashboardRollupFixture(t)
	f.activate()
	f.build()
	peer := f.peer()
	tx := f.begin(f.conn)
	defer tx.Rollback()
	snapshot, ready, err := loadDashboardRollupReadSnapshot(f.ctx, tx)
	require.NoError(t, err)
	require.True(t, ready)
	raw := newUsageLogRepositoryWithSQL(nil, tx)
	want, err := raw.GetUserDashboardStats(f.ctx, 1)
	require.NoError(t, err)
	f.exec(peer, `UPDATE usage_logs SET input_tokens = input_tokens + 17 WHERE user_id = 1`)
	reader := newUsageLogRepositoryWithSQL(nil, tx)
	reader.useDashboardRollups = true
	reader.dashboardReadSnapshot = snapshot
	got, err := reader.GetUserDashboardStats(f.ctx, 1)
	require.NoError(t, err)
	require.ElementsMatch(t, want.ByPlatform, got.ByPlatform)
	want.ByPlatform, got.ByPlatform = nil, nil
	require.Equal(t, want, got)
	require.NoError(t, tx.Rollback())
	// Fresh snapshots must include the concurrent writer through dirty-hour reads.
	f.check()
}

func TestUserDashboardRollupReaderGuardsTruncateBetweenQueries(t *testing.T) {
	f := newDashboardRollupFixture(t)
	f.activate()
	f.build()
	peer := f.peer()
	tx := f.begin(f.conn)
	defer tx.Rollback()
	_, ready, err := loadDashboardRollupReadSnapshot(f.ctx, tx)
	require.NoError(t, err)
	require.True(t, ready)
	f.exec(peer, `SET lock_timeout = '100ms'`)
	_, err = peer.ExecContext(f.ctx, `TRUNCATE usage_logs`)
	var pgErr *pq.Error
	require.ErrorAs(t, err, &pgErr)
	require.Equal(t, pq.ErrorCode("55P03"), pgErr.Code)
	f.exec(peer, `SET lock_timeout = DEFAULT`)
	require.NoError(t, tx.Rollback())
	f.exec(peer, `TRUNCATE usage_logs`)
	f.check()
}

func TestUserDashboardRollupReaderWaitsForExistingTruncate(t *testing.T) {
	f := newDashboardRollupFixture(t)
	f.activate()
	f.build()
	peer := f.peer()
	var readerPID int
	require.NoError(t, scanSingleRow(f.ctx, f.conn, `SELECT pg_backend_pid()`, nil, &readerPID))
	writer := f.begin(peer)
	defer writer.Rollback()
	f.exec(writer, `TRUNCATE usage_logs`)
	type result struct {
		stats *UserDashboardStats
		err   error
	}
	done := make(chan result, 1)
	go func() {
		repo := newUsageLogRepositoryWithSQL(nil, f.conn)
		repo.useDashboardRollups = true
		stats, err := repo.GetUserDashboardStats(f.ctx, 1)
		done <- result{stats, err}
	}()
	require.Eventually(t, func() bool {
		var waiting bool
		err := scanSingleRow(f.ctx, writer, `SELECT EXISTS (SELECT 1 FROM pg_locks
			WHERE pid = $1 AND relation = 'usage_logs'::regclass AND NOT granted)`, []any{readerPID}, &waiting)
		return err == nil && waiting
	}, 2*time.Second, 10*time.Millisecond)
	require.NoError(t, writer.Commit())
	select {
	case got := <-done:
		require.NoError(t, got.err)
		require.Zero(t, got.stats.TotalRequests)
	case <-time.After(2 * time.Second):
		t.Fatal("reader did not finish after truncate committed")
	}
}

func TestUserDashboardRollupReaderPreservesCurrentUsage(t *testing.T) {
	f := newDashboardRollupFixture(t)
	f.activate()
	f.build()
	f.exec(f.conn, `UPDATE usage_logs SET created_at = NOW() - (id % 2) * INTERVAL '1 minute',
		input_tokens = 500, output_tokens = 200, cache_read_tokens = 100
		WHERE user_id = 1 AND id < 35`)
	f.check()
	repo := newUsageLogRepositoryWithSQL(nil, f.conn)
	repo.useDashboardRollups = true
	stats, err := repo.GetUserDashboardStats(f.ctx, 1)
	require.NoError(t, err)
	require.Positive(t, stats.TodayRequests)
	require.Positive(t, stats.Rpm)
	require.Positive(t, stats.Tpm)
	keyStats, err := repo.GetAPIKeyDashboardStats(f.ctx, 4)
	require.NoError(t, err)
	require.Positive(t, keyStats.TodayRequests)
	require.Positive(t, keyStats.Tpm)
}

func TestUserDashboardRollupOutOfOrderCommit(t *testing.T) {
	f := newDashboardRollupFixture(t)
	f.activate()
	f.build()
	late := f.begin(f.peer())
	f.exec(late, `INSERT INTO usage_logs (id, user_id, api_key_id, account_id, input_tokens, created_at) VALUES (9001, 1, 1, 1, 111, TIMESTAMPTZ '2026-11-01 01:00:00+00')`)
	f.exec(f.peer(), `INSERT INTO usage_logs (id, user_id, api_key_id, account_id, input_tokens, created_at) VALUES (9002, 1, 1, 1, 222, TIMESTAMPTZ '2026-11-01 01:00:00+00')`)
	build := f.begin(f.conn)
	acquired, err := syncDashboardUsageRollups(f.ctx, build, time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.True(t, acquired)
	// The builder is holding the state publication row. Capture must still let
	// the earlier writer commit, leaving its invisible event for the next pass.
	require.NoError(t, late.Commit())
	require.NoError(t, build.Commit())
	var events int
	require.NoError(t, scanSingleRow(f.ctx, f.conn, `SELECT COUNT(*) FROM usage_dashboard_rollup_changes`, nil, &events))
	require.Equal(t, 1, events)
	f.check()
	f.build()
	f.check()
}

func TestUserDashboardRollupAtomicFailureAndBuilderLock(t *testing.T) {
	f := newDashboardRollupFixture(t)
	f.activate()
	f.build()
	f.exec(f.conn, `UPDATE usage_logs SET input_tokens = input_tokens + 100 WHERE id = 1`)
	f.exec(f.conn, `ALTER TABLE usage_dashboard_hourly_rollups ADD CONSTRAINT fail_rebuild CHECK (requests < 0) NOT VALID`)
	tx := f.begin(f.conn)
	_, err := syncDashboardUsageRollups(f.ctx, tx, time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC))
	require.Error(t, err)
	require.NoError(t, tx.Rollback())
	f.check()
	f.exec(f.conn, `ALTER TABLE usage_dashboard_hourly_rollups DROP CONSTRAINT fail_rebuild`)
	first := f.begin(f.conn)
	acquired, err := syncDashboardUsageRollups(f.ctx, first, time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.True(t, acquired)
	second := f.begin(f.peer())
	acquired, err = syncDashboardUsageRollups(f.ctx, second, time.Now())
	require.NoError(t, err)
	require.False(t, acquired, "only one instance may build at a time")
	require.NoError(t, second.Rollback())
	require.NoError(t, first.Commit())
	f.check()
}

func TestUserDashboardRollupActivationLockBound(t *testing.T) {
	f := newDashboardRollupFixture(t)
	writer := f.begin(f.peer())
	f.exec(writer, `UPDATE usage_logs SET metadata = 'writer' WHERE id = 1`)
	activation := f.begin(f.conn)
	f.exec(activation, `SET LOCAL lock_timeout = '20ms'`)
	_, err := activation.ExecContext(f.ctx, `SELECT enable_dashboard_usage_rollups()`)
	var pgError *pq.Error
	require.ErrorAs(t, err, &pgError)
	require.Equal(t, "55P03", string(pgError.Code), fmt.Sprint(err))
	require.NoError(t, activation.Rollback())
	require.NoError(t, writer.Commit())
	f.activate()
	f.build()
	f.check()
}

func TestUserDashboardRollupReadPerformance(t *testing.T) {
	text := os.Getenv("SUB2API_USER_ROLLUP_BENCH_ROWS")
	if text == "" {
		t.Skip("opt-in isolated repository benchmark")
	}
	rows, err := strconv.Atoi(text)
	require.NoError(t, err)
	require.GreaterOrEqual(t, rows, 1000)
	require.LessOrEqual(t, rows, 2000000)
	f := newDashboardRollupFixtureRows(t, rows)
	today := time.Now().UTC().Truncate(24 * time.Hour)
	f.exec(f.conn, `UPDATE usage_logs SET created_at = date_trunc('day', created_at)
		+ ($1::timestamptz - TIMESTAMPTZ '2026-11-02 00:00:00+00') + (id % 3600) * INTERVAL '1 second'`, today)
	f.activate()
	start := time.Now()
	tx := f.begin(f.conn)
	_, err = syncDashboardUsageRollups(f.ctx, tx, today)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	buildMS := float64(time.Since(start).Microseconds()) / 1000
	var sourceBytes, rollupBytes, rollupRows int64
	require.NoError(t, scanSingleRow(f.ctx, f.conn, `SELECT pg_total_relation_size('usage_logs'),
		pg_total_relation_size('usage_dashboard_hourly_rollups'),
		(SELECT COUNT(*) FROM usage_dashboard_hourly_rollups)`, nil, &sourceBytes, &rollupBytes, &rollupRows))
	t.Logf("repository_rollup_size source_bytes=%d rollup_bytes=%d rollup_rows=%d", sourceBytes, rollupBytes, rollupRows)
	f.exec(f.conn, `ANALYZE usage_logs; ANALYZE usage_dashboard_hourly_rollups; ANALYZE usage_dashboard_rollup_changes`)
	repo := newUsageLogRepositoryWithSQL(nil, f.conn)
	for _, scope := range []string{"user", "key"} {
		values := map[bool][]float64{false: {}, true: {}}
		for round := range 8 {
			order := []bool{false, true}
			if round%2 == 1 {
				order = []bool{true, false}
			}
			for _, projected := range order {
				repo.useDashboardRollups = projected
				start := time.Now()
				if scope == "user" {
					_, err = repo.GetUserDashboardStats(f.ctx, 1)
				} else {
					_, err = repo.GetAPIKeyDashboardStats(f.ctx, 1)
				}
				require.NoError(t, err)
				if round >= 2 {
					values[projected] = append(values[projected], float64(time.Since(start).Microseconds())/1000)
				}
			}
		}
		for _, projected := range []bool{false, true} {
			sort.Float64s(values[projected])
			t.Logf("repository_rollup rows=%d scope=%s projected=%t build_ms=%.2f median_ms=%.3f max_ms=%.3f", rows, scope, projected, buildMS,
				(values[projected][2]+values[projected][3])/2, values[projected][5])
		}
	}
	f.check()
}

func TestUserDashboardRollupCaptureWritePerformance(t *testing.T) {
	text := os.Getenv("SUB2API_USER_ROLLUP_WRITE_BENCH_ROWS")
	if text == "" {
		t.Skip("opt-in isolated concurrent capture benchmark")
	}
	rows, err := strconv.Atoi(text)
	require.NoError(t, err)
	require.GreaterOrEqual(t, rows, 1000)
	require.LessOrEqual(t, rows, 20000)
	f := newDashboardRollupFixture(t)
	workers := 8
	if max := integrationDB.Stats().MaxOpenConnections; max > 0 && max-3 < workers {
		workers = max - 3
	}
	require.GreaterOrEqual(t, workers, 2)
	rows = rows / workers * workers
	statements := make([]*sql.Stmt, workers)
	for i := range workers {
		statements[i], err = f.peer().PrepareContext(f.ctx, `INSERT INTO usage_logs
			(id, user_id, api_key_id, account_id, input_tokens, output_tokens, total_cost, actual_cost, created_at)
			VALUES ($1, 1, 1, 1, 100, 50, 0.01, 0.005, NOW())`)
		require.NoError(t, err)
		statement := statements[i]
		t.Cleanup(func() { _ = statement.Close() })
	}
	for round, enabled := range []bool{false, true, true, false} {
		f.exec(f.conn, `SELECT disable_dashboard_usage_rollups(); TRUNCATE usage_logs`)
		if enabled {
			f.activate()
		}
		var wg sync.WaitGroup
		times := make([][]float64, workers)
		failures := make(chan error, workers)
		start := time.Now()
		for worker := range workers {
			wg.Add(1)
			go func(worker int) {
				defer wg.Done()
				for i := range rows / workers {
					begin := time.Now()
					_, err := statements[worker].ExecContext(f.ctx, int64(round*rows+worker*(rows/workers)+i+100000))
					if err != nil {
						failures <- err
						return
					}
					times[worker] = append(times[worker], float64(time.Since(begin).Microseconds())/1000)
				}
			}(worker)
		}
		wg.Wait()
		elapsed := time.Since(start)
		close(failures)
		for err := range failures {
			require.NoError(t, err)
		}
		var values []float64
		for _, batch := range times {
			values = append(values, batch...)
		}
		require.Len(t, values, rows)
		sort.Float64s(values)
		var events, writes int
		require.NoError(t, scanSingleRow(f.ctx, f.conn, `SELECT COUNT(*),
			(SELECT COUNT(*) FROM usage_dashboard_rollup_changes) FROM usage_logs`, nil, &writes, &events))
		require.Equal(t, rows, writes)
		if enabled {
			require.Equal(t, rows, events)
		} else {
			require.Zero(t, events)
		}
		t.Logf("capture_write round=%d enabled=%t rows=%d workers=%d requests_per_second=%.1f median_ms=%.3f p95_ms=%.3f", round,
			enabled, rows, workers, float64(rows)/elapsed.Seconds(), (values[rows/2-1]+values[rows/2])/2, values[(rows-1)*95/100])
	}
}
