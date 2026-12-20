//go:build localprobe && !integration

package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

// Never uses the integration harness, migrates a schema or writes persistent data.
func adminPerformanceProbeDB(t *testing.T) *sql.DB {
	t.Helper()
	if os.Getenv("SUB2API_ADMIN_PERFORMANCE_LOCAL_PROBE") != "1" {
		t.Skip("requires explicit opt-in for the local restored-data performance probe")
	}
	require.Equal(t, "127.0.0.1", os.Getenv("DATABASE_HOST"))
	require.Equal(t, "55429", os.Getenv("DATABASE_PORT"))
	first := func(names ...string) string {
		for _, name := range names {
			if value := os.Getenv(name); value != "" {
				return value
			}
		}
		return ""
	}
	name := first("DATABASE_DBNAME", "DATABASE_NAME", "POSTGRES_DB")
	require.NotEmpty(t, name)
	dsn := url.URL{Scheme: "postgres", Host: "127.0.0.1:55429", Path: "/" + name,
		User: url.UserPassword(first("DATABASE_USER", "POSTGRES_USER"), first("DATABASE_PASSWORD", "POSTGRES_PASSWORD"))}
	dsn.RawQuery = url.Values{"sslmode": {"disable"}, "connect_timeout": {"3"},
		"application_name": {"sub2-admin-performance-local-probe"},
		"options":          {"-c default_transaction_read_only=on -c statement_timeout=45000 -c lock_timeout=100 -c max_parallel_workers_per_gather=0"}}.Encode()
	db, err := sql.Open("postgres", dsn.String())
	require.NoError(t, err)
	db.SetMaxOpenConns(2)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	return db
}

func TestAdminPagesRestoredPerformanceLocal(t *testing.T) {
	db := adminPerformanceProbeDB(t)
	require.NoError(t, timezone.Init("Asia/Shanghai"))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	usage := newUsageLogRepositoryWithSQL(client, &adminPerformanceSQLProbe{sqlExecutor: db, t: t, seen: map[string]bool{}})
	groups := NewGroupRepository(client, db)
	accounts := NewAccountRepository(client, db, nil)
	ops := &opsRepository{db: db}
	var latest time.Time
	require.NoError(t, db.QueryRowContext(ctx, `SELECT MAX(created_at) FROM usage_logs`).Scan(&latest))
	end := latest.Add(time.Microsecond)
	start := end.AddDate(0, 0, -30)
	if os.Getenv("SUB2API_ADMIN_PERFORMANCE_WINDOW") == "1d" {
		start = end.Add(-24 * time.Hour)
	}
	var userID int64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT user_id FROM usage_logs
		WHERE created_at >= $1 AND created_at < $2 GROUP BY user_id ORDER BY COUNT(*) DESC LIMIT 1`, end.Add(-24*time.Hour), end).Scan(&userID))
	var ids []int64
	rows, err := db.QueryContext(ctx, `SELECT id FROM accounts WHERE deleted_at IS NULL ORDER BY id LIMIT 50`)
	require.NoError(t, err)
	for rows.Next() {
		var id int64
		require.NoError(t, rows.Scan(&id))
		ids = append(ids, id)
	}
	require.NoError(t, rows.Err())
	require.NoError(t, rows.Close())
	filter := &service.OpsDashboardFilter{StartTime: end.Add(-time.Hour), EndTime: end, QueryMode: service.OpsQueryModeRaw}
	cases := []struct {
		name string
		run  func() error
	}{
		{"groups_list", func() error {
			_, _, err := groups.List(ctx, pagination.PaginationParams{Page: 1, PageSize: 50})
			return err
		}},
		{"groups_usage_summary", func() error { _, err := usage.GetAllGroupUsageSummary(ctx, end.Truncate(24*time.Hour)); return err }},
		{"accounts_list", func() error {
			_, _, err := accounts.List(ctx, pagination.PaginationParams{Page: 1, PageSize: 50})
			return err
		}},
		{"accounts_window_stats", func() error { _, err := usage.GetAccountWindowStatsBatch(ctx, ids, end.Add(-24*time.Hour)); return err }},
		{"admin_dashboard_stats", func() error { _, err := usage.GetDashboardStats(ctx); return err }},
		{"admin_dashboard_trend", func() error {
			_, err := usage.GetUsageTrendWithUsageFilters(ctx, start, end, "day", usagestats.UsageLogFilters{})
			return err
		}},
		{"admin_dashboard_models", func() error {
			_, err := usage.GetModelStatsWithUsageFiltersBySource(ctx, start, end, usagestats.UsageLogFilters{}, "requested")
			return err
		}},
		{"admin_users_trend", func() error { _, err := usage.GetUserUsageTrend(ctx, start, end, "day", 12, "tokens"); return err }},
		{"admin_users_ranking", func() error { _, err := usage.GetUserSpendingRanking(ctx, start, end, 12); return err }},
		{"user_dashboard_stats", func() error { _, err := usage.GetUserDashboardStats(ctx, userID); return err }},
		{"user_dashboard_trend", func() error { _, err := usage.GetUserUsageTrendByUserID(ctx, userID, start, end, "day"); return err }},
		{"user_dashboard_activity", func() error {
			_, err := usage.GetUserActivityHeatmap(ctx, start, end, usagestats.UsageLogFilters{UserID: userID})
			return err
		}},
		{"ops_overview_1h", func() error { _, err := ops.GetDashboardOverview(ctx, filter); return err }},
		{"ops_throughput_1h", func() error { _, err := ops.GetThroughputTrend(ctx, filter, 60); return err }},
		{"ops_errors_1h", func() error { _, err := ops.GetErrorTrend(ctx, filter, 60); return err }},
	}
	for _, tc := range cases {
		if selected := os.Getenv("SUB2API_ADMIN_PERFORMANCE_CASE"); selected != "" && tc.name != selected {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			for round := 0; round < 2; round++ {
				started := time.Now()
				err := tc.run()
				t.Logf("admin_page_probe endpoint=%s round=%d elapsed_ms=%.3f", tc.name, round, float64(time.Since(started).Microseconds())/1000)
				require.NoError(t, err)
			}
		})
	}
	if os.Getenv("SUB2API_ADMIN_PERFORMANCE_COMPARE") == "1" {
		now := timezone.Now()
		want := rawDashboardReferenceLocal(t, ctx, db, userID, timezone.StartOfDay(now), now.Add(-5*time.Minute))
		got, err := usage.GetUserDashboardStats(ctx, userID)
		require.NoError(t, err)
		require.ElementsMatch(t, want.ByPlatform, got.ByPlatform)
		want.ByPlatform, got.ByPlatform = nil, nil
		require.Equal(t, want, got)
		if os.Getenv("SUB2API_ADMIN_PERFORMANCE_WINDOW") == "1d" {
			for _, metric := range []string{"tokens", "actual_cost"} {
				want := rawUserTrendReferenceLocal(t, ctx, db, start, end, "hour", 12, metric)
				got, err := usage.GetUserUsageTrend(ctx, start, end, "hour", 12, metric)
				require.NoError(t, err)
				require.ElementsMatch(t, want, got)
			}
		}
	}
}

type adminPerformanceSQLProbe struct {
	sqlExecutor
	t    *testing.T
	seen map[string]bool
}

func (p *adminPerformanceSQLProbe) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if os.Getenv("SUB2API_ADMIN_PERFORMANCE_EXPLAIN") == "1" && !p.seen[query] {
		p.seen[query] = true
		rows, err := p.sqlExecutor.QueryContext(ctx, "EXPLAIN (FORMAT JSON) "+query, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var raw string
			if err := rows.Scan(&raw); err != nil {
				_ = rows.Close()
				return nil, err
			}
			var plans []struct{ Plan map[string]any }
			if err := json.Unmarshal([]byte(raw), &plans); err != nil {
				_ = rows.Close()
				return nil, err
			}
			var walk func(map[string]any)
			walk = func(node map[string]any) {
				if node["Relation Name"] != nil || strings.Contains(node["Node Type"].(string), "Join") {
					p.t.Logf("admin_page_plan type=%v relation=%v index=%v rows=%v", node["Node Type"], node["Relation Name"], node["Index Name"], node["Plan Rows"])
				}
				if children, ok := node["Plans"].([]any); ok {
					for _, child := range children {
						walk(child.(map[string]any))
					}
				}
			}
			for _, plan := range plans {
				walk(plan.Plan)
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		if err := rows.Close(); err != nil {
			return nil, err
		}
	}
	return p.sqlExecutor.QueryContext(ctx, query, args...)
}
