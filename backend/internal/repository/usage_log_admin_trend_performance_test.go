package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/stretchr/testify/require"
)

func TestUserActivityHeatmapAggregatesOutcomeAndModelBeforeDailyTotals(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := newUsageLogRepositoryWithSQL(nil, db)
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 30)
	// Keep COUNT(DISTINCT) from sorting every joined usage row and evaluate
	// response classification once per grouping key, not once per metric.
	mock.ExpectQuery(`(?s)WITH classified AS.*JOIN usage_response_outcomes outcome ON outcome.user_id = usage_logs.user_id.*outcome.usage_log_id = usage_logs.id.*daily_models AS.*GROUP BY date, activity_outcome, activity_model.*FROM daily_models.*GROUP BY date`).
		WithArgs(start, end, int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"date", "success_requests", "failed_requests", "input_tokens", "output_tokens", "total_tokens", "billed_cost", "model_count"}).
			AddRow("2026-12-01", 2, 1, 10, 20, 35, 0.25, 1))
	rows, err := repo.GetUserActivityHeatmap(context.Background(), start, end, usagestats.UsageLogFilters{UserID: 1})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.EqualValues(t, 2, rows[0].SuccessRequests)
	require.EqualValues(t, 35, rows[0].TotalTokens)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserDashboardTrendFormatsOncePerDay(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := newUsageLogRepositoryWithSQL(nil, db)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(1, 0, 0)
	mock.ExpectQuery(`(?s)TO_CHAR\(created_at::date, 'YYYY-MM-DD'\).*AND user_id = \$3.*GROUP BY created_at::date ORDER BY created_at::date ASC`).
		WithArgs(start, end, int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"date", "requests", "input_tokens", "output_tokens", "cache_creation_tokens", "cache_read_tokens", "total_tokens", "cost", "actual_cost", "net_actual_cost"}))
	_, err := repo.GetUsageTrendWithUsageFilters(context.Background(), start, end, "day", usagestats.UsageLogFilters{UserID: 1})
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserUsageTrendAggregatesSelectedUsersBeforeResolvingNames(t *testing.T) {
	for _, metric := range []string{"tokens", "actual_cost"} {
		t.Run(metric, func(t *testing.T) {
			db, mock := newSQLMock(t)
			repo := newUsageLogRepositoryWithSQL(nil, db)
			start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
			end := start.AddDate(0, 0, 1)
			rank := `input_tokens \+ output_tokens \+ cache_creation_tokens \+ cache_read_tokens`
			if metric == "actual_cost" {
				rank = metric
			}
			mock.ExpectQuery(`(?s)WITH top_users AS MATERIALIZED.*FROM usage_logs.*ORDER BY SUM\(`+rank+`\) DESC, user_id ASC.*LIMIT \$3.*FROM top_users.*CROSS JOIN LATERAL.*WHERE user_id = top_users.user_id.*GROUP BY date.*LEFT JOIN users`).
				WithArgs(start, end, 12).
				WillReturnRows(sqlmock.NewRows([]string{"date", "user_id", "email", "username", "requests", "tokens", "cost", "actual_cost"}).
					AddRow("2026-12-01", int64(1), "", "", 2, 100, 0.5, 0.25))
			rows, err := repo.GetUserUsageTrend(context.Background(), start, end, "day", 12, metric)
			require.NoError(t, err)
			require.Len(t, rows, 1)
			require.Equal(t, int64(100), rows[0].Tokens)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUserDashboardAggregatesDimensionsBeforePlatformJoins(t *testing.T) {
	for _, projected := range []bool{false, true} {
		t.Run(fmt.Sprint(projected), func(t *testing.T) {
			db, mock := newSQLMock(t)
			repo := newUsageLogRepositoryWithSQL(nil, db)
			repo.useDashboardRollups = projected
			repo.dashboardReadSnapshot = &dashboardRollupReadSnapshot{boundary: time.Now().Add(-48 * time.Hour)}
			mock.ExpectQuery(`(?s)SELECT COUNT\(\*\).*FROM api_keys`).WithArgs(int64(1), "active").
				WillReturnRows(sqlmock.NewRows([]string{"total", "active"}).AddRow(2, 1))
			query := mock.ExpectQuery(`(?s)dimension_usage AS.*GROUP BY ul.group_id, ul.account_id, ul.actual_cost > 0.*FROM dimension_usage ul.*LEFT JOIN groups.*LEFT JOIN accounts`)
			if projected {
				query.WithArgs(int64(1), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg())
			} else {
				query.WithArgs(int64(1), sqlmock.AnyArg(), sqlmock.AnyArg())
			}
			query.WillReturnRows(sqlmock.NewRows([]string{"platform"}))
			stats, err := repo.GetUserDashboardStats(context.Background(), 1)
			require.NoError(t, err)
			require.Equal(t, int64(2), stats.TotalAPIKeys)
			require.Equal(t, int64(1), stats.ActiveAPIKeys)
			require.Zero(t, stats.TotalRequests)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
