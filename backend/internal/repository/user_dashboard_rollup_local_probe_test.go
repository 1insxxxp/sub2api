//go:build localprobe && !integration

package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// This opt-in probe never runs the integration harness or migration functions.
// Persistent tables are read only. All experiment writes use session temp tables.
func TestUserDashboardRollupRestoredData(t *testing.T) {
	selection := os.Getenv("SUB2API_RESTORED_ROLLUP_USER_IDS")
	if selection == "" {
		t.Skip("requires explicitly selected local restored-data user IDs")
	}
	users, err := restoredRollupProbeUsers(selection)
	require.NoError(t, err)
	rounds := 4
	if value := os.Getenv("SUB2API_RESTORED_ROLLUP_ROUNDS"); value != "" {
		rounds, err = strconv.Atoi(value)
		require.NoError(t, err)
		require.GreaterOrEqual(t, rounds, 2)
		require.LessOrEqual(t, rounds, 8)
	}
	first := func(names ...string) string {
		for _, name := range names {
			if value := os.Getenv(name); value != "" {
				return value
			}
		}
		return ""
	}
	require.Equal(t, "127.0.0.1", os.Getenv("DATABASE_HOST"))
	require.Equal(t, "55429", os.Getenv("DATABASE_PORT"))
	user := first("DATABASE_USER", "POSTGRES_USER")
	name := first("DATABASE_DBNAME", "DATABASE_NAME", "POSTGRES_DB")
	require.NotEmpty(t, user)
	require.NotEmpty(t, name)
	dsn := url.URL{Scheme: "postgres", Host: net.JoinHostPort("127.0.0.1", "55429"),
		Path: "/" + name, User: url.UserPassword(user, first("DATABASE_PASSWORD", "POSTGRES_PASSWORD"))}
	dsn.RawQuery = url.Values{"sslmode": {"disable"}, "connect_timeout": {"3"},
		"application_name": {"sub2-restored-rollup-probe"}}.Encode()
	db, err := sql.Open("postgres", dsn.String())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	conn, err := db.Conn(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	var serverPort int
	require.NoError(t, conn.QueryRowContext(ctx, `SELECT inet_server_port()`).Scan(&serverPort))
	require.Equal(t, 55429, serverPort)
	_, err = conn.ExecContext(ctx, `SET statement_timeout = '90s'; SET lock_timeout = '100ms';
		SET max_parallel_workers_per_gather = 0;
		CREATE TEMP TABLE usage_dashboard_rollup_state
			(LIKE public.usage_dashboard_rollup_state INCLUDING INDEXES);
		CREATE TEMP TABLE usage_dashboard_hourly_rollups
			(LIKE public.usage_dashboard_hourly_rollups INCLUDING INDEXES);
		CREATE TEMP TABLE usage_dashboard_rollup_changes (id BIGINT, bucket_start TIMESTAMPTZ)`)
	require.NoError(t, err)
	// Verify name resolution before the first temporary write.
	var temporaryRelations bool
	require.NoError(t, conn.QueryRowContext(ctx, `SELECT bool_and(c.relpersistence = 't')
		FROM pg_class c WHERE c.oid IN ('usage_dashboard_rollup_state'::regclass,
		'usage_dashboard_hourly_rollups'::regclass, 'usage_dashboard_rollup_changes'::regclass)`).Scan(&temporaryRelations))
	require.True(t, temporaryRelations)
	state := func() string {
		var value string
		require.NoError(t, conn.QueryRowContext(ctx, `SELECT json_build_object(
			'enabled', s.enabled, 'ready', s.ready, 'boundary', s.closed_before,
			'capture_triggers', (SELECT COUNT(*) FROM pg_trigger t
			JOIN pg_proc p ON p.oid = t.tgfoid
			WHERE t.tgrelid = 'public.usage_logs'::regclass
			AND p.proname LIKE 'capture_dashboard_usage_%'))::text
			FROM public.usage_dashboard_rollup_state s WHERE id = 1`).Scan(&value))
		return value
	}
	before := state()
	for index, userID := range users {
		t.Run(fmt.Sprintf("target_%d", index+1), func(t *testing.T) {
			tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
			require.NoError(t, err)
			defer tx.Rollback()
			var readOnly string
			require.NoError(t, tx.QueryRowContext(ctx, `SHOW transaction_read_only`).Scan(&readOnly))
			require.Equal(t, "on", readOnly)
			var latest time.Time
			err = tx.QueryRowContext(ctx, `SELECT created_at FROM public.usage_logs
				WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`, userID).Scan(&latest)
			if err == sql.ErrNoRows {
				t.Skip("selected account has no restored usage")
			}
			require.NoError(t, err)
			// Keep the newest historical UTC day raw, even for an old snapshot.
			// Otherwise an empty current tail would overstate the measured benefit.
			cutoff := latest.UTC().Truncate(24 * time.Hour)
			require.False(t, cutoff.After(time.Now().UTC().Truncate(24*time.Hour)))
			started := time.Now()
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_dashboard_hourly_rollups
				SELECT date_bin(INTERVAL '1 hour', ul.created_at, TIMESTAMPTZ 'epoch'),
				ul.user_id, ul.api_key_id, ul.account_id, COALESCE(ul.group_id, 0), ul.actual_cost > 0,
				COUNT(*), SUM(ul.input_tokens), SUM(ul.output_tokens), SUM(ul.cache_creation_tokens),
				SUM(ul.cache_read_tokens), SUM(ul.total_cost), SUM(ul.actual_cost),
				SUM(GREATEST(ul.actual_cost - ul.compensated_cost, 0)),
				COALESCE(SUM(ul.duration_ms), 0), COUNT(ul.duration_ms)
				FROM public.usage_logs ul WHERE ul.user_id = $1 AND ul.created_at < $2
				GROUP BY 1, 2, 3, 4, 5, 6`, userID, cutoff)
			require.NoError(t, err)
			buildMS := float64(time.Since(started).Microseconds()) / 1000
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_dashboard_rollup_state
				(id, enabled, ready, closed_before, updated_at) VALUES (1, TRUE, TRUE, $1, NOW())`, cutoff)
			require.NoError(t, err)
			_, err = tx.ExecContext(ctx, `ANALYZE pg_temp.usage_dashboard_hourly_rollups`)
			require.NoError(t, err)
			var historicalRows, rollupRows, tailRows, rollupBytes int64
			require.NoError(t, tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(requests), 0), COUNT(*),
				pg_total_relation_size('pg_temp.usage_dashboard_hourly_rollups')
				FROM pg_temp.usage_dashboard_hourly_rollups`).Scan(&historicalRows, &rollupRows, &rollupBytes))
			require.NoError(t, tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM public.usage_logs
				WHERE user_id = $1 AND created_at >= $2`, userID, cutoff).Scan(&tailRows))
			t.Logf("restored_size historical_rows=%d raw_tail_rows=%d rollup_rows=%d rollup_bytes=%d build_ms=%.2f",
				historicalRows, tailRows, rollupRows, rollupBytes, buildMS)
			probeSQL := &restoredRollupPlanProbe{sqlExecutor: tx, t: t, seen: map[string]bool{}}
			snapshot, ready, err := loadDashboardRollupReadSnapshot(ctx, tx)
			require.NoError(t, err)
			require.True(t, ready)
			planRepo := newUsageLogRepositoryWithSQL(nil, probeSQL)
			planRepo.useDashboardRollups = true
			planRepo.dashboardReadSnapshot = snapshot
			repo := newUsageLogRepositoryWithSQL(nil, tx)
			var apiKeyID int64
			err = tx.QueryRowContext(ctx, `SELECT api_key_id FROM public.usage_logs
				WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`, userID).Scan(&apiKeyID)
			require.NoError(t, err)
			expected := map[string]*UserDashboardStats{}
			for _, scope := range []string{"user", "key"} {
				if scope == "user" {
					_, err = planRepo.GetUserDashboardStats(ctx, userID)
				} else {
					_, err = planRepo.GetAPIKeyDashboardStats(ctx, apiKeyID)
				}
				require.NoError(t, err)
				values := map[bool][]float64{false: {}, true: {}}
				var baseline *UserDashboardStats
				for round := range rounds {
					order := []bool{false, true}
					if round%2 == 1 {
						order = []bool{true, false}
					}
					for _, projected := range order {
						if !projected && round >= 2 {
							continue
						}
						repo.useDashboardRollups = projected
						started := time.Now()
						var result *UserDashboardStats
						if scope == "user" {
							result, err = repo.GetUserDashboardStats(ctx, userID)
						} else {
							result, err = repo.GetAPIKeyDashboardStats(ctx, apiKeyID)
						}
						elapsed := float64(time.Since(started).Microseconds()) / 1000
						t.Logf("restored_sample scope=%s projected=%t round=%d elapsed_ms=%.3f", scope, projected, round, elapsed)
						require.NoError(t, err)
						if round > 0 {
							values[projected] = append(values[projected], elapsed)
						}
						if baseline == nil {
							baseline = result
						}
						require.InDelta(t, baseline.AverageDurationMs, result.AverageDurationMs, 0.00000001)
						result.AverageDurationMs = baseline.AverageDurationMs
						sort.Slice(result.ByPlatform, func(i, j int) bool { return result.ByPlatform[i].Platform < result.ByPlatform[j].Platform })
						require.Equal(t, baseline, result, "all summary and platform metrics must agree")
					}
				}
				for _, projected := range []bool{false, true} {
					sort.Float64s(values[projected])
					middle := len(values[projected]) / 2
					median := values[projected][middle]
					if len(values[projected])%2 == 0 {
						median = (median + values[projected][middle-1]) / 2
					}
					t.Logf("restored_dashboard scope=%s projected=%t samples=%d median_ms=%.3f max_ms=%.3f total_requests=%d",
						scope, projected, len(values[projected]), median, values[projected][len(values[projected])-1], baseline.TotalRequests)
				}
				expected[scope] = baseline
			}
			probeRestoredUserTrend(t, ctx, tx, userID, latest, rounds)
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_dashboard_rollup_changes
				SELECT 1, MIN(bucket_start) FROM pg_temp.usage_dashboard_hourly_rollups HAVING COUNT(*) > 0`)
			require.NoError(t, err)
			planRepo.dashboardReadSnapshot, ready, err = loadDashboardRollupReadSnapshot(ctx, tx)
			require.NoError(t, err)
			require.True(t, ready)
			for _, scope := range []string{"user", "key"} {
				started := time.Now()
				var result *UserDashboardStats
				if scope == "user" {
					result, err = planRepo.GetUserDashboardStats(ctx, userID)
				} else {
					result, err = planRepo.GetAPIKeyDashboardStats(ctx, apiKeyID)
				}
				require.NoError(t, err)
				t.Logf("restored_dirty scope=%s elapsed_ms=%.3f", scope, float64(time.Since(started).Microseconds())/1000)
				require.InDelta(t, expected[scope].AverageDurationMs, result.AverageDurationMs, 0.00000001)
				result.AverageDurationMs = expected[scope].AverageDurationMs
				sort.Slice(result.ByPlatform, func(i, j int) bool { return result.ByPlatform[i].Platform < result.ByPlatform[j].Platform })
				require.Equal(t, expected[scope], result)
			}
			require.NoError(t, tx.Rollback())
		})
	}
	require.Equal(t, before, state(), "persistent rollup activation must remain unchanged")
}

func probeRestoredUserTrend(t *testing.T, ctx context.Context, tx *sql.Tx, userID int64, latest time.Time, rounds int) {
	t.Helper()
	_, err := tx.ExecContext(ctx, `SELECT set_config('TimeZone','Asia/Shanghai',true)`)
	require.NoError(t, err)
	for _, days := range []int{1, 30} {
		end := latest.Add(time.Microsecond)
		start := end.AddDate(0, 0, -days)
		values := map[bool][]float64{false: {}, true: {}}
		var baseline []TrendDataPoint
		for round := range rounds {
			order := []bool{false, true}
			if round%2 == 1 {
				order = []bool{true, false}
			}
			for _, projected := range order {
				if !projected && round >= 2 {
					continue
				}
				repo := newUsageLogRepositoryWithSQL(nil, tx)
				repo.useDashboardRollups = projected
				started := time.Now()
				got, err := repo.GetUserUsageTrendByUserID(ctx, userID, start, end, "day")
				require.NoError(t, err)
				elapsed := float64(time.Since(started).Microseconds()) / 1000
				t.Logf("restored_trend_sample days=%d projected=%t round=%d elapsed_ms=%.3f", days, projected, round, elapsed)
				values[projected] = append(values[projected], elapsed)
				if baseline == nil {
					baseline = got
				}
				require.Equal(t, baseline, got, "every trend metric and date must agree")
			}
		}
		for _, projected := range []bool{false, true} {
			sort.Float64s(values[projected])
			middle := len(values[projected]) / 2
			median := values[projected][middle]
			if len(values[projected])%2 == 0 {
				median = (median + values[projected][middle-1]) / 2
			}
			t.Logf("restored_trend days=%d projected=%t samples=%d median_ms=%.3f max_ms=%.3f buckets=%d",
				days, projected, len(values[projected]), median, values[projected][len(values[projected])-1], len(baseline))
		}
	}
}

type restoredRollupPlanProbe struct {
	sqlExecutor
	t    *testing.T
	seen map[string]bool
}

func (p *restoredRollupPlanProbe) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if strings.Contains(query, "dashboard_usage AS") && !p.seen[query] {
		p.seen[query] = true
		var encoded string
		if err := scanSingleRow(ctx, p.sqlExecutor, "EXPLAIN (FORMAT JSON) "+query, args, &encoded); err != nil {
			return nil, err
		}
		var plan []struct {
			Plan map[string]any
		}
		if err := json.Unmarshal([]byte(encoded), &plan); err != nil {
			return nil, err
		}
		var walk func(map[string]any)
		walk = func(node map[string]any) {
			if relation, ok := node["Relation Name"]; ok {
				p.t.Logf("restored_plan relation=%v node=%v index=%v estimated_rows=%v condition=%v filter=%v",
					relation, node["Node Type"], node["Index Name"], node["Plan Rows"], node["Index Cond"], node["Filter"])
			}
			if children, ok := node["Plans"].([]any); ok {
				for _, child := range children {
					walk(child.(map[string]any))
				}
			}
		}
		for _, item := range plan {
			walk(item.Plan)
		}
	}
	return p.sqlExecutor.QueryContext(ctx, query, args...)
}

func restoredRollupProbeUsers(value string) ([]int64, error) {
	parts := strings.Split(value, ",")
	if len(parts) > 4 {
		return nil, fmt.Errorf("select at most four local accounts")
	}
	var users []int64
	seen := map[int64]bool{}
	for _, part := range parts {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || id <= 0 || seen[id] {
			return nil, fmt.Errorf("selected local accounts must be distinct positive integers")
		}
		seen[id] = true
		users = append(users, id)
	}
	return users, nil
}

func TestRestoredRollupProbeUserSelection(t *testing.T) {
	users, err := restoredRollupProbeUsers(" 5, 9 ")
	require.NoError(t, err)
	require.Equal(t, []int64{5, 9}, users)
	for _, value := range []string{"", "0", "-1", "1,1", "1,", "1;DELETE", "1,2,3,4,5"} {
		_, err := restoredRollupProbeUsers(value)
		require.Error(t, err)
	}
}
