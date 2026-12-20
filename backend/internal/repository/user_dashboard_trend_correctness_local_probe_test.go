//go:build localprobe && !integration

package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestUserUsageTrendRollupCorrectnessLocal(t *testing.T) {
	db := adminPerformanceProbeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	conn, err := db.Conn(ctx)
	require.NoError(t, err)
	defer conn.Close()
	_, err = conn.ExecContext(ctx, `SET default_transaction_read_only = off`)
	require.NoError(t, err)
	_, err = conn.ExecContext(ctx, `CREATE TEMP TABLE users (id BIGINT PRIMARY KEY, email TEXT, username TEXT);
		CREATE TEMP TABLE usage_dashboard_rollup_state (LIKE public.usage_dashboard_rollup_state INCLUDING INDEXES);
		CREATE TEMP TABLE usage_dashboard_hourly_rollups (LIKE public.usage_dashboard_hourly_rollups INCLUDING INDEXES);
		CREATE TEMP TABLE usage_dashboard_rollup_changes (id BIGINT, bucket_start TIMESTAMPTZ);
		CREATE TEMP TABLE usage_logs (id BIGINT PRIMARY KEY, user_id BIGINT, api_key_id BIGINT,
			account_id BIGINT, group_id BIGINT, created_at TIMESTAMPTZ,
			input_tokens INT, output_tokens INT, cache_creation_tokens INT, cache_read_tokens INT,
			total_cost NUMERIC, actual_cost NUMERIC, compensated_cost NUMERIC, duration_ms INT)`)
	require.NoError(t, err)
	_, err = conn.ExecContext(ctx, `SET default_transaction_read_only = on`)
	require.NoError(t, err)
	for _, date := range []string{"2026-01-31", "2026-03-07", "2026-04-04", "2026-10-03", "2026-10-31", "2025-12-31", "2009-10-31"} {
		t.Run(date, func(t *testing.T) {
			origin, err := time.Parse("2006-01-02", date)
			require.NoError(t, err)
			boundary := origin.Add(60 * time.Hour)
			tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
			require.NoError(t, err)
			defer tx.Rollback()
			var readOnly, isolation string
			require.NoError(t, tx.QueryRowContext(ctx, `SHOW transaction_read_only`).Scan(&readOnly))
			require.NoError(t, tx.QueryRowContext(ctx, `SHOW transaction_isolation`).Scan(&isolation))
			require.Equal(t, "on", readOnly)
			require.Equal(t, "repeatable read", isolation)
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.users VALUES (1,'a@test.invalid','a'),(2,NULL,'b'),(11,'c@test.invalid',NULL)`)
			require.NoError(t, err)
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_logs
				SELECT i, 1+i%2, 1+i%3, 1+i%4, CASE WHEN i%5=0 THEN NULL ELSE 1+i%2 END,
					$1::timestamptz + i*INTERVAL '10 minutes', i*3, i*7, i%13, i%17,
					i*0.0000000031, CASE WHEN i%5=0 THEN 0 ELSE i*0.0000000013 END,
					CASE WHEN i%7=0 THEN i*0.0000000026 ELSE i*0.0000000002 END,
					CASE WHEN i%11=0 THEN NULL ELSE i*13 END
				FROM generate_series(0,576) i WHERE i NOT BETWEEN 48 AND 53`, origin)
			require.NoError(t, err)
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_logs
				SELECT 600+i,1,1,1,NULL,$1::timestamptz+i*INTERVAL '1 hour'-INTERVAL '1 microsecond',
					1,2,3,4,0.01,0.005,0,0 FROM unnest(ARRAY[1,60,61]) i`, origin)
			require.NoError(t, err)
			// User 3 leads token usage but has no charge. Users 10/11 tie on
			// every ranking measure so the boundary must prefer the lower ID.
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_logs
				SELECT 2000+u, u,1,1,NULL,$1::timestamptz+INTERVAL '10 hours 30 minutes',
					CASE WHEN u=3 THEN 1000000 ELSE 20 END,0,0,0,0,0,0,NULL
				FROM unnest(ARRAY[3,10,11]) u`, origin)
			require.NoError(t, err)
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_dashboard_hourly_rollups
				SELECT date_bin(INTERVAL '1 hour', created_at, TIMESTAMPTZ 'epoch'),
					user_id, api_key_id, account_id, COALESCE(group_id,0), actual_cost>0,
					COUNT(*),SUM(input_tokens),SUM(output_tokens),SUM(cache_creation_tokens),SUM(cache_read_tokens),
					SUM(total_cost),SUM(actual_cost),SUM(GREATEST(actual_cost-compensated_cost,0)),
					COALESCE(SUM(duration_ms),0),COUNT(duration_ms)
				FROM pg_temp.usage_logs WHERE created_at < $1 GROUP BY 1,2,3,4,5,6`, boundary)
			require.NoError(t, err)
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_dashboard_rollup_state
				(id,enabled,ready,closed_before,updated_at) VALUES (1,TRUE,TRUE,$1,NOW())`, boundary)
			require.NoError(t, err)
			// Mutations intentionally leave the temporary projection stale. Capture
			// both sides of a timestamp change, a deletion and a new historical hour.
			_, err = tx.ExecContext(ctx, `UPDATE pg_temp.usage_logs
				SET created_at=created_at+INTERVAL '4 hours', compensated_cost=actual_cost WHERE id=12;
				DELETE FROM pg_temp.usage_logs WHERE id BETWEEN 24 AND 29`)
			require.NoError(t, err)
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_logs VALUES
				(1000,1,1,1,NULL,$1::timestamptz+INTERVAL '8 hours 15 minutes',21,34,5,8,0.1234567891,0.0123456789,0.0034567891,NULL)`, origin)
			require.NoError(t, err)
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_dashboard_rollup_changes
				SELECT i, $1::timestamptz+i*INTERVAL '1 hour' FROM unnest(ARRAY[-1,2,2,4,6,8,60,100]) i`, origin)
			require.NoError(t, err)
			for _, zone := range []string{"UTC", "Asia/Shanghai", "Asia/Kathmandu", "America/New_York", "Australia/Lord_Howe", "America/St_Johns"} {
				t.Run(zone, func(t *testing.T) {
					_, err := tx.ExecContext(ctx, `SELECT set_config('TimeZone',$1,true)`, zone)
					require.NoError(t, err)
					snapshot, ready, err := loadDashboardRollupReadSnapshot(ctx, tx)
					require.NoError(t, err)
					require.True(t, ready)
					for _, granularity := range []string{"hour", "day", "week", "month", "invalid"} {
						for _, window := range []struct {
							name       string
							start, end time.Time
						}{
							{"whole_hours", origin, origin.Add(96 * time.Hour)},
							{"partial_and_tail", origin.Add(15 * time.Minute), origin.Add(71*time.Hour + 25*time.Minute)},
							{"history_only", origin.Add(10 * time.Minute), origin.Add(43 * time.Hour)},
							{"partial_hour", origin.Add(15 * time.Minute), origin.Add(45 * time.Minute)},
							{"tail_only", boundary, boundary.Add(12 * time.Hour)},
							{"outside_data", origin.Add(-24 * time.Hour), origin.Add(-time.Hour)},
							{"empty", origin, origin},
							{"reversed", origin.Add(time.Hour), origin},
						} {
							for _, id := range []int64{1, 2, 999} {
								raw := newUsageLogRepositoryWithSQL(nil, tx)
								want, err := raw.GetUserUsageTrendByUserID(ctx, id, window.start, window.end, granularity)
								require.NoError(t, err)
								projected := newUsageLogRepositoryWithSQL(nil, tx)
								projected.useDashboardRollups, projected.dashboardReadSnapshot = true, snapshot
								got, err := projected.GetUserUsageTrendByUserID(ctx, id, window.start, window.end, granularity)
								require.NoError(t, err)
								require.Equal(t, want, got, "user=%d granularity=%s window=%s", id, granularity, window.name)
							}
							for _, metric := range []string{"tokens", "actual_cost"} {
								for _, limit := range []int{1, 4, 12} {
									want := rawUserTrendReferenceLocal(t, ctx, tx, window.start, window.end, granularity, limit, metric)
									projected := newUsageLogRepositoryWithSQL(nil, tx)
									projected.useDashboardRollups, projected.dashboardReadSnapshot = true, snapshot
									got, err := projected.GetUserUsageTrend(ctx, window.start, window.end, granularity, limit, metric)
									require.NoError(t, err)
									require.ElementsMatch(t, want, got, "metric=%s limit=%d granularity=%s window=%s", metric, limit, granularity, window.name)
									for i := 1; i < len(got); i++ {
										require.LessOrEqual(t, got[i-1].Date, got[i].Date)
										if got[i-1].Date == got[i].Date {
											require.GreaterOrEqual(t, got[i-1].Tokens, got[i].Tokens)
										}
									}
								}
							}
						}
						if zone == "UTC" || granularity != "hour" {
							source, _, err := (&usageLogRepository{sql: tx, dashboardReadSnapshot: snapshot}).
								userTrendRollupSource(ctx, 1, origin, boundary, safeDateFormat(granularity))
							require.NoError(t, err)
							require.NotEmpty(t, source, "compatible hours must actually use the projection")
							query, _, err := (&usageLogRepository{sql: tx, dashboardReadSnapshot: snapshot}).
								adminUserTrendRollupQuery(ctx, origin, boundary, safeDateFormat(granularity), 12, "tokens")
							require.NoError(t, err)
							require.NotEmpty(t, query, "compatible admin trends must actually use the projection")
						}
					}
				})
			}
			require.NoError(t, tx.Rollback())
		})
	}
}
