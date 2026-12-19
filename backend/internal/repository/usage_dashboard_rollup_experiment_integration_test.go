//go:build integration

package repository

import (
	"database/sql"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
)

// This shadow experiment only creates transaction-local temporary tables. It
// measures a possible history projection without enabling it in the gateway.
const dashboardProjectionSourceSQL = `
	SELECT (created_at AT TIME ZONE $3)::date AS bucket_date,
		user_id, api_key_id, account_id, group_id, actual_cost > 0 AS billable,
		1::bigint AS requests, input_tokens::bigint AS input_tokens,
		output_tokens::bigint AS output_tokens, cache_creation_tokens::bigint AS cache_creation_tokens,
		cache_read_tokens::bigint AS cache_read_tokens, total_cost, actual_cost,
		GREATEST(actual_cost - compensated_cost, 0) AS net_cost,
		COALESCE(duration_ms, 0)::bigint AS duration_sum,
		CASE WHEN duration_ms IS NULL THEN 0 ELSE 1 END::bigint AS duration_count
	FROM dashboard_projection_probe
`

const dashboardProjectionMetricsSQL = `
	SELECT jsonb_build_object(
		'requests', COALESCE(SUM(requests), 0),
		'input', COALESCE(SUM(input_tokens), 0),
		'output', COALESCE(SUM(output_tokens), 0),
		'cache_creation', COALESCE(SUM(cache_creation_tokens), 0),
		'cache_read', COALESCE(SUM(cache_read_tokens), 0),
		'cost', COALESCE(SUM(total_cost), 0),
		'actual', COALESCE(SUM(actual_cost), 0),
		'net', COALESCE(SUM(net_cost), 0),
		'average_duration', COALESCE(SUM(duration_sum)::numeric / NULLIF(SUM(duration_count), 0), 0),
		'today_requests', COALESCE(SUM(requests) FILTER (WHERE bucket_date >= $2::date), 0),
		'today_input', COALESCE(SUM(input_tokens) FILTER (WHERE bucket_date >= $2::date), 0),
		'today_output', COALESCE(SUM(output_tokens) FILTER (WHERE bucket_date >= $2::date), 0),
		'today_cache_creation', COALESCE(SUM(cache_creation_tokens) FILTER (WHERE bucket_date >= $2::date), 0),
		'today_cache_read', COALESCE(SUM(cache_read_tokens) FILTER (WHERE bucket_date >= $2::date), 0),
		'today_cost', COALESCE(SUM(total_cost) FILTER (WHERE bucket_date >= $2::date), 0),
		'today_actual', COALESCE(SUM(actual_cost) FILTER (WHERE bucket_date >= $2::date), 0),
		'today_net', COALESCE(SUM(net_cost) FILTER (WHERE bucket_date >= $2::date), 0))::text
	FROM source
`

func (s *UsageLogRepoSuite) setupDashboardProjectionProbe(rows int, today time.Time) {
	s.T().Helper()
	_, err := s.tx.ExecContext(s.ctx, `CREATE TEMP TABLE dashboard_projection_probe (
		id bigint PRIMARY KEY, user_id bigint NOT NULL, api_key_id bigint NOT NULL,
		account_id bigint NOT NULL, group_id bigint,
		input_tokens int NOT NULL, output_tokens int NOT NULL,
		cache_creation_tokens int NOT NULL, cache_read_tokens int NOT NULL,
		total_cost numeric(20,10) NOT NULL, actual_cost numeric(20,10) NOT NULL,
		compensated_cost numeric(20,10) NOT NULL, duration_ms int, created_at timestamptz NOT NULL
	) ON COMMIT DROP;
	CREATE INDEX ON dashboard_projection_probe(user_id, created_at);
	CREATE INDEX ON dashboard_projection_probe(api_key_id, created_at);`)
	s.Require().NoError(err)
	_, err = s.tx.ExecContext(s.ctx, `INSERT INTO dashboard_projection_probe
		SELECT n, CASE WHEN n % 7 = 0 THEN 2 ELSE 1 END, n % 4 + 1,
			n % 12 + 1, CASE WHEN n % 13 = 0 THEN NULL ELSE n % 3 + 1 END,
			100 + n % 23, 50 + n % 11, n % 5, n % 17,
			0.0000000047 * (n % 19 + 1),
			CASE WHEN n % 11 = 0 THEN 0 ELSE 0.0000000013 * (n % 19 + 1) END,
			CASE WHEN n % 11 = 0 THEN 0 ELSE 0.0000000004 * (n % 19 + 1) END,
			CASE WHEN n % 5 = 0 THEN NULL ELSE n % 2000 END,
			$2::timestamptz - ((n % 61) * INTERVAL '1 day') + ((n % 3600) * INTERVAL '1 second')
		FROM generate_series(1, $1::int) n`, rows, today)
	s.Require().NoError(err)
	_, err = s.tx.ExecContext(s.ctx, `CREATE TEMP TABLE dashboard_projection_days (
		bucket_date date NOT NULL, user_id bigint NOT NULL, api_key_id bigint NOT NULL,
		account_id bigint NOT NULL, group_id bigint, billable boolean NOT NULL,
		requests bigint NOT NULL, input_tokens bigint NOT NULL, output_tokens bigint NOT NULL,
		cache_creation_tokens bigint NOT NULL, cache_read_tokens bigint NOT NULL,
		total_cost numeric NOT NULL, actual_cost numeric NOT NULL, net_cost numeric NOT NULL,
		duration_sum bigint NOT NULL, duration_count bigint NOT NULL
	) ON COMMIT DROP;
	CREATE INDEX ON dashboard_projection_days(user_id, bucket_date);
	CREATE INDEX ON dashboard_projection_days(api_key_id, bucket_date);`)
	s.Require().NoError(err)
}

func (s *UsageLogRepoSuite) rebuildDashboardProjection(today time.Time, zone string) {
	s.T().Helper()
	_, err := s.tx.ExecContext(s.ctx, `TRUNCATE dashboard_projection_days`)
	s.Require().NoError(err)
	_, err = s.tx.ExecContext(s.ctx, `INSERT INTO dashboard_projection_days
		SELECT (created_at AT TIME ZONE $2)::date, user_id, api_key_id, account_id, group_id,
			actual_cost > 0, COUNT(*), SUM(input_tokens), SUM(output_tokens),
			SUM(cache_creation_tokens), SUM(cache_read_tokens), SUM(total_cost), SUM(actual_cost),
			SUM(GREATEST(actual_cost - compensated_cost, 0)), COALESCE(SUM(duration_ms), 0), COUNT(duration_ms)
		FROM dashboard_projection_probe WHERE created_at < $1
		GROUP BY 1, 2, 3, 4, 5, 6`, today, zone)
	s.Require().NoError(err)
}

func dashboardProjectionQuery(projected, byKey bool) string {
	column := "user_id"
	if byKey {
		column = "api_key_id"
	}
	if !projected {
		return `WITH source AS (` + dashboardProjectionSourceSQL + ` WHERE ` + column + ` = $1) ` + dashboardProjectionMetricsSQL
	}
	return `WITH source AS (
		SELECT * FROM dashboard_projection_days WHERE ` + column + ` = $1 AND bucket_date < $2::date
		UNION ALL ` + dashboardProjectionSourceSQL + ` WHERE ` + column + ` = $1 AND created_at >= $4
	) ` + dashboardProjectionMetricsSQL
}

func (s *UsageLogRepoSuite) dashboardProjectionStats(projected, byKey bool, id int64, today time.Time, zone string) string {
	s.T().Helper()
	args := []any{id, today.In(timezone.Location()).Format("2006-01-02"), zone}
	if projected {
		args = append(args, today)
	}
	var result string
	s.Require().NoError(scanSingleRow(s.ctx, s.tx, dashboardProjectionQuery(projected, byKey), args, &result))
	return result
}

func (s *UsageLogRepoSuite) TestDashboardProjectionShadowEquivalence() {
	originalZone := timezone.Name()
	defer func() { s.Require().NoError(timezone.Init(originalZone)) }()
	// A fixed date keeps midnight and DST cases reproducible.
	for _, zone := range []string{"UTC", "Asia/Shanghai", "America/New_York", "Asia/Kathmandu"} {
		s.Require().NoError(timezone.Init(zone))
		today := timezone.StartOfDay(time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC))
		s.setupDashboardProjectionProbe(5000, today)
		s.rebuildDashboardProjection(today, zone)
		check := func() {
			for _, byKey := range []bool{false, true} {
				for _, id := range []int64{1, 2, 3, 4, 999} {
					s.Require().JSONEq(s.dashboardProjectionStats(false, byKey, id, today, zone),
						s.dashboardProjectionStats(true, byKey, id, today, zone), "%s, key=%t, id=%d", zone, byKey, id)
				}
			}
		}
		check()
		// Current-day changes are read directly and must not require a rebuild.
		for _, change := range []string{
			`INSERT INTO dashboard_projection_probe SELECT 6100, user_id, api_key_id, account_id, group_id, input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, total_cost, actual_cost, compensated_cost, duration_ms, created_at FROM dashboard_projection_probe WHERE id = 61`,
			`UPDATE dashboard_projection_probe SET output_tokens = output_tokens + 7, compensated_cost = actual_cost, duration_ms = NULL WHERE id = 6100`,
			`DELETE FROM dashboard_projection_probe WHERE id = 6100`,
		} {
			_, err := s.tx.ExecContext(s.ctx, change)
			s.Require().NoError(err)
			check()
		}
		// Every historical mutation must invalidate the projection. This test
		// deliberately demonstrates stale results before an explicit rebuild.
		for _, change := range []string{
			`INSERT INTO dashboard_projection_probe SELECT 6000, user_id, api_key_id, account_id, group_id, input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, total_cost, actual_cost, compensated_cost, duration_ms, created_at FROM dashboard_projection_probe WHERE id = 1`,
			`UPDATE dashboard_projection_probe SET compensated_cost = actual_cost, input_tokens = input_tokens + 500, duration_ms = NULL WHERE id = 1`,
			`DELETE FROM dashboard_projection_probe WHERE id = 8`,
			`UPDATE dashboard_projection_probe SET user_id = 2, api_key_id = 4, created_at = created_at - INTERVAL '5 days' WHERE id = 15`,
		} {
			_, err := s.tx.ExecContext(s.ctx, change)
			s.Require().NoError(err)
			s.Require().NotEqual(s.dashboardProjectionStats(false, false, 1, today, zone),
				s.dashboardProjectionStats(true, false, 1, today, zone), "mutation must expose stale history")
			s.rebuildDashboardProjection(today, zone)
			check()
		}
		_, err := s.tx.ExecContext(s.ctx, `DROP TABLE dashboard_projection_probe, dashboard_projection_days`)
		s.Require().NoError(err)
	}
}

func (s *UsageLogRepoSuite) TestDashboardProjectionShadowPerformance() {
	rowsText := os.Getenv("SUB2API_DASHBOARD_PROJECTION_BENCH_ROWS")
	if rowsText == "" {
		s.T().Skip("set SUB2API_DASHBOARD_PROJECTION_BENCH_ROWS for the isolated projection experiment")
	}
	rows, err := strconv.Atoi(rowsText)
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(rows, 1000)
	s.Require().LessOrEqual(rows, 2000000)
	today := timezone.Today()
	s.setupDashboardProjectionProbe(rows, today)
	start := time.Now()
	s.rebuildDashboardProjection(today, timezone.Name())
	buildMS := float64(time.Since(start).Microseconds()) / 1000
	_, err = s.tx.ExecContext(s.ctx, `ANALYZE dashboard_projection_probe; ANALYZE dashboard_projection_days`)
	s.Require().NoError(err)
	var projectionRows int64
	s.Require().NoError(scanSingleRow(s.ctx, s.tx, `SELECT COUNT(*) FROM dashboard_projection_days`, nil, &projectionRows))
	for _, byKey := range []bool{false, true} {
		want := s.dashboardProjectionStats(false, byKey, 1, today, timezone.Name())
		s.Require().JSONEq(want, s.dashboardProjectionStats(true, byKey, 1, today, timezone.Name()))
		values := map[bool][]float64{false: {}, true: {}}
		for round := range 8 {
			order := []bool{false, true}
			if round%2 != 0 {
				order = []bool{true, false}
			}
			for _, projected := range order {
				start := time.Now()
				got := s.dashboardProjectionStats(projected, byKey, 1, today, timezone.Name())
				elapsedMS := float64(time.Since(start).Microseconds()) / 1000
				s.Require().JSONEq(want, got)
				if round >= 2 {
					values[projected] = append(values[projected], elapsedMS)
				}
			}
		}
		for _, projected := range []bool{false, true} {
			sort.Float64s(values[projected])
			s.T().Logf("projection_benchmark rows=%d projection_rows=%d build_ms=%.2f key=%t projected=%t p50_ms=%.3f max_ms=%.3f", rows, projectionRows, buildMS, byKey, projected, (values[projected][2]+values[projected][3])/2, values[projected][5])
		}
	}
	var bytes sql.NullInt64
	s.Require().NoError(scanSingleRow(s.ctx, s.tx, `SELECT pg_total_relation_size('dashboard_projection_days')`, nil, &bytes))
	s.T().Logf("projection_bytes=%d, temporary tables roll back after this test", bytes.Int64)
}
