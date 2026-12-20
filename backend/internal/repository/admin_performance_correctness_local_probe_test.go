//go:build localprobe && !integration

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/stretchr/testify/require"
)

// Synthetic fixtures shadow public relations on one connection. No integration
// harness, schema migration, trigger activation or persistent write is used.
func TestAdminStatisticsCorrectnessLocal(t *testing.T) {
	db := adminPerformanceProbeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := db.Conn(ctx)
	require.NoError(t, err)
	defer conn.Close()
	_, err = conn.ExecContext(ctx, `SET default_transaction_read_only = off`)
	require.NoError(t, err)
	_, err = conn.ExecContext(ctx, `CREATE TEMP TABLE users (id BIGINT PRIMARY KEY, email TEXT, username TEXT);
		CREATE TEMP TABLE api_keys (user_id BIGINT, status TEXT, deleted_at TIMESTAMPTZ);
		CREATE TEMP TABLE groups (id BIGINT PRIMARY KEY, platform TEXT);
		CREATE TEMP TABLE accounts (id BIGINT PRIMARY KEY, platform TEXT);
		CREATE TEMP TABLE usage_dashboard_hourly_rollups (LIKE public.usage_dashboard_hourly_rollups INCLUDING INDEXES);
		CREATE TEMP TABLE usage_logs (user_id BIGINT, group_id BIGINT, account_id BIGINT,
			created_at TIMESTAMPTZ, input_tokens INT, output_tokens INT,
			cache_creation_tokens INT, cache_read_tokens INT, total_cost NUMERIC,
			actual_cost NUMERIC, compensated_cost NUMERIC, duration_ms INT, api_key_id BIGINT DEFAULT 1)`)
	require.NoError(t, err)
	_, err = conn.ExecContext(ctx, `SET default_transaction_read_only = on`)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, timezone.Init("Asia/Shanghai")) })
	for _, zone := range []string{"UTC", "Asia/Shanghai"} {
		t.Run(zone, func(t *testing.T) {
			require.NoError(t, timezone.Init(zone))
			tx, err := conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
			require.NoError(t, err)
			defer tx.Rollback()
			now, today := timezone.Now(), timezone.Today()
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.users VALUES (1,'a@test.invalid','a'),(2,'','b'),(3,NULL,NULL);
				INSERT INTO pg_temp.api_keys VALUES (1,'active',NULL),(1,'inactive',NULL),(1,'active',NOW());
				INSERT INTO pg_temp.groups VALUES (1,'gemini'),(2,'composite'),(3,''),(4,NULL);
				INSERT INTO pg_temp.accounts VALUES (1,'openai'),(2,'anthropic'),(3,''),(4,NULL)`)
			require.NoError(t, err)
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_logs
				(user_id,group_id,account_id,created_at,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens,total_cost,actual_cost,compensated_cost,duration_ms)
				SELECT 1 + i % 3, CASE WHEN i%5=0 THEN NULL ELSE 1+i%4 END,
					CASE WHEN i%7=0 THEN NULL ELSE 1+i%4 END,
					CASE WHEN i%3=0 THEN $1::timestamptz - INTERVAL '1 day 1 second'
					WHEN i%3=1 THEN $1::timestamptz ELSE $2::timestamptz - INTERVAL '1 second' END,
					i+1, i*7+1, i%3, i%4, (i%7+1)*0.0000000052,
					CASE WHEN i%5=0 THEN 0 ELSE (i%7+1)*0.0000000013 END,
					CASE WHEN i%2=0 THEN (i%7+1)*0.0000000013 ELSE 0 END,
					CASE WHEN i%3=0 THEN NULL ELSE i*13 END
				FROM generate_series(0,107) i`, today, now)
			require.NoError(t, err)
			repo := newUsageLogRepositoryWithSQL(nil, tx)
			boundary := today.Add(-time.Hour)
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_dashboard_hourly_rollups
				SELECT date_bin(INTERVAL '1 hour',ul.created_at,TIMESTAMPTZ 'epoch'),
				ul.user_id,ul.api_key_id,COALESCE(ul.account_id,0),COALESCE(ul.group_id,0),ul.actual_cost>0,
				COUNT(*),SUM(input_tokens),SUM(output_tokens),SUM(cache_creation_tokens),SUM(cache_read_tokens),
				SUM(total_cost),SUM(actual_cost),SUM(GREATEST(actual_cost-compensated_cost,0)),
				COALESCE(SUM(duration_ms),0),COUNT(duration_ms)
				FROM pg_temp.usage_logs ul WHERE created_at < $1 GROUP BY 1,2,3,4,5,6`, boundary)
			require.NoError(t, err)
			for _, userID := range []int64{1, 2, 3, 999} {
				want := rawDashboardReferenceLocal(t, ctx, tx, userID, today, now.Add(-5*time.Minute))
				for _, projected := range []bool{false, true} {
					repo.useDashboardRollups = projected
					repo.dashboardReadSnapshot = &dashboardRollupReadSnapshot{boundary: boundary}
					got, err := repo.GetUserDashboardStats(ctx, userID)
					require.NoError(t, err)
					require.ElementsMatch(t, want.ByPlatform, got.ByPlatform)
					wantPlatforms := want.ByPlatform
					want.ByPlatform, got.ByPlatform = nil, nil
					require.Equal(t, want, got)
					want.ByPlatform = wantPlatforms
				}
			}
			for _, metric := range []string{"tokens", "actual_cost"} {
				for _, granularity := range []string{"hour", "day"} {
					for _, limit := range []int{1, 3, 12} {
						start, end := today.Add(-24*time.Hour), now.Add(time.Hour)
						want := rawUserTrendReferenceLocal(t, ctx, tx, start, end, granularity, limit, metric)
						got, err := repo.GetUserUsageTrend(ctx, start, end, granularity, limit, metric)
						require.NoError(t, err)
						require.ElementsMatch(t, want, got)
					}
				}
			}
		})
	}
}

func rawDashboardReferenceLocal(t *testing.T, ctx context.Context, q sqlExecutor, id int64, today, recent time.Time) *UserDashboardStats {
	t.Helper()
	want := &UserDashboardStats{}
	require.NoError(t, scanSingleRow(ctx, q, `SELECT COUNT(*), COUNT(*) FILTER (WHERE status='active')
		FROM api_keys WHERE user_id=$1 AND deleted_at IS NULL`, []any{id}, &want.TotalAPIKeys, &want.ActiveAPIKeys))
	var recentRequests, recentTokens int64
	require.NoError(t, scanSingleRow(ctx, q, `SELECT COUNT(*),
		COALESCE(SUM(input_tokens),0), COALESCE(SUM(output_tokens),0),
		COALESCE(SUM(cache_creation_tokens),0), COALESCE(SUM(cache_read_tokens),0),
		COALESCE(SUM(total_cost),0), COALESCE(SUM(actual_cost),0),
		COALESCE(SUM(GREATEST(actual_cost-compensated_cost,0)),0), COALESCE(AVG(duration_ms),0),
		COUNT(*) FILTER (WHERE created_at >= $2),
		COALESCE(SUM(input_tokens) FILTER (WHERE created_at >= $2),0),
		COALESCE(SUM(output_tokens) FILTER (WHERE created_at >= $2),0),
		COALESCE(SUM(cache_creation_tokens) FILTER (WHERE created_at >= $2),0),
		COALESCE(SUM(cache_read_tokens) FILTER (WHERE created_at >= $2),0),
		COALESCE(SUM(total_cost) FILTER (WHERE created_at >= $2),0),
		COALESCE(SUM(actual_cost) FILTER (WHERE created_at >= $2),0),
		COALESCE(SUM(GREATEST(actual_cost-compensated_cost,0)) FILTER (WHERE created_at >= $2),0),
		COUNT(*) FILTER (WHERE created_at >= $3),
		COALESCE(SUM(input_tokens+output_tokens) FILTER (WHERE created_at >= $3),0)
		FROM usage_logs WHERE user_id=$1`, []any{id, today, recent},
		&want.TotalRequests, &want.TotalInputTokens, &want.TotalOutputTokens,
		&want.TotalCacheCreationTokens, &want.TotalCacheReadTokens, &want.TotalCost,
		&want.TotalActualCost, &want.TotalNetActualCost, &want.AverageDurationMs,
		&want.TodayRequests, &want.TodayInputTokens, &want.TodayOutputTokens,
		&want.TodayCacheCreationTokens, &want.TodayCacheReadTokens, &want.TodayCost,
		&want.TodayActualCost, &want.TodayNetActualCost, &recentRequests, &recentTokens))
	want.TotalTokens = want.TotalInputTokens + want.TotalOutputTokens + want.TotalCacheCreationTokens + want.TotalCacheReadTokens
	want.TodayTokens = want.TodayInputTokens + want.TodayOutputTokens + want.TodayCacheCreationTokens + want.TodayCacheReadTokens
	want.Rpm, want.Tpm = recentRequests/5, recentTokens/5
	rows, err := q.QueryContext(ctx, `SELECT `+usageLogEffectivePlatformExpr+`, COUNT(*),
		COALESCE(SUM(ul.input_tokens+ul.output_tokens+ul.cache_creation_tokens+ul.cache_read_tokens),0),
		COALESCE(SUM(ul.actual_cost),0), COUNT(*) FILTER (WHERE ul.created_at >= $2),
		COALESCE(SUM(ul.input_tokens+ul.output_tokens+ul.cache_creation_tokens+ul.cache_read_tokens) FILTER (WHERE ul.created_at >= $2),0),
		COALESCE(SUM(ul.actual_cost) FILTER (WHERE ul.created_at >= $2),0)
		FROM usage_logs ul LEFT JOIN groups g ON g.id=ul.group_id LEFT JOIN accounts a ON a.id=ul.account_id
		WHERE ul.user_id=$1 AND ul.actual_cost>0 GROUP BY `+usageLogEffectivePlatformExpr, id, today)
	require.NoError(t, err)
	defer rows.Close()
	for rows.Next() {
		var platform sql.NullString
		var p PlatformDashboardStats
		require.NoError(t, rows.Scan(&platform, &p.TotalRequests, &p.TotalTokens, &p.TotalActualCost, &p.TodayRequests, &p.TodayTokens, &p.TodayActualCost))
		if platform.Valid && platform.String != "" {
			p.Platform = platform.String
			want.ByPlatform = append(want.ByPlatform, p)
		}
	}
	require.NoError(t, rows.Err())
	return want
}

func rawUserTrendReferenceLocal(t *testing.T, ctx context.Context, q sqlExecutor, start, end time.Time, granularity string, limit int, metric string) []UserUsageTrendPoint {
	t.Helper()
	rank := "SUM(input_tokens+output_tokens+cache_creation_tokens+cache_read_tokens)"
	if metric == "actual_cost" {
		rank = "SUM(actual_cost)"
	}
	query := fmt.Sprintf(`WITH top_users AS (
		SELECT user_id FROM usage_logs WHERE created_at >= $1 AND created_at < $2
		GROUP BY user_id ORDER BY %s DESC, user_id ASC LIMIT $3)
		SELECT TO_CHAR(u.created_at,'%s') AS date,u.user_id,COALESCE(us.email,''),COALESCE(us.username,''),
		COUNT(*), COALESCE(SUM(input_tokens+output_tokens+cache_creation_tokens+cache_read_tokens),0),
		COALESCE(SUM(total_cost),0),COALESCE(SUM(actual_cost),0)
		FROM usage_logs u LEFT JOIN users us ON us.id=u.user_id
		WHERE u.user_id IN (SELECT user_id FROM top_users) AND u.created_at >= $1 AND u.created_at < $2
		GROUP BY date,u.user_id,us.email,us.username ORDER BY date ASC,6 DESC`, rank, safeDateFormat(granularity))
	rows, err := q.QueryContext(ctx, query, start, end, limit)
	require.NoError(t, err)
	defer rows.Close()
	result := make([]UserUsageTrendPoint, 0)
	for rows.Next() {
		var p UserUsageTrendPoint
		require.NoError(t, rows.Scan(&p.Date, &p.UserID, &p.Email, &p.Username, &p.Requests, &p.Tokens, &p.Cost, &p.ActualCost))
		result = append(result, p)
	}
	require.NoError(t, rows.Err())
	return result
}
