package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestAdminUserTrendUsesPreparedRollupSnapshot(t *testing.T) {
	for _, metric := range []string{"tokens", "actual_cost", "invalid"} {
		t.Run(metric, func(t *testing.T) {
			db, mock := newSQLMock(t)
			repo := newUsageLogRepositoryWithSQL(nil, db)
			start := time.Date(2026, 11, 1, 0, 15, 0, 0, time.UTC)
			end := start.Add(48 * time.Hour)
			boundary := start.Add(24 * time.Hour).Truncate(time.Hour)
			repo.useDashboardRollups = true
			repo.dashboardReadSnapshot = &dashboardRollupReadSnapshot{boundary: boundary}
			mock.ExpectQuery(`(?s)WITH rollup_hours AS MATERIALIZED.*FROM usage_dashboard_hourly_rollups.*raw_hours AS.*SELECT EXISTS`).
				WithArgs(start.Truncate(time.Hour).Add(time.Hour), boundary, pq.Array([]string(nil))).
				WillReturnRows(sqlmock.NewRows([]string{"usable", "raw_hours"}).AddRow(true, "{}"))
			rank := "tokens"
			if metric == "actual_cost" {
				rank = metric
			}
			mock.ExpectQuery(`(?s)WITH dashboard_trend_usage AS.*FROM usage_dashboard_hourly_rollups.*FROM usage_logs.*user_buckets AS MATERIALIZED.*SUM\(requests\).*top_users AS MATERIALIZED.*ORDER BY SUM\(`+rank+`\) DESC, user_id ASC.*LIMIT \$3.*LEFT JOIN users`).
				WithArgs(start, end, 12, start.Truncate(time.Hour).Add(time.Hour), boundary, pq.Array([]string{})).
				WillReturnRows(adminUserTrendRows().AddRow("2026-11-01", 1, "", "", 3, 120, 0.6, 0.3))
			got, err := repo.GetUserUsageTrend(context.Background(), start, end, "day", 12, metric)
			require.NoError(t, err)
			require.Len(t, got, 1)
			require.EqualValues(t, 3, got[0].Requests)
			require.EqualValues(t, 120, got[0].Tokens)
			require.Equal(t, 0.3, got[0].ActualCost)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestAdminUserTrendUnreadyRollupKeepsRawReads(t *testing.T) {
	db, mock := newSQLMock(t)
	recorder := &trendSnapshotBeginRecorder{sqlExecutor: db, db: db}
	repo := newUsageLogRepositoryWithSQL(nil, recorder)
	repo.useDashboardRollups = true
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(72 * time.Hour)
	mock.ExpectBegin()
	mock.ExpectExec(`LOCK TABLE usage_logs IN ACCESS SHARE MODE`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(`(?s)SELECT enabled AND ready.*FROM usage_dashboard_rollup_state`).WithArgs(sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"ready", "boundary", "dirty", "from", "until"}).AddRow(false, start, "{}", nil, nil))
	mock.ExpectQuery(`(?s)WITH top_users AS MATERIALIZED.*FROM usage_logs.*CROSS JOIN LATERAL`).
		WithArgs(start, end, 12).WillReturnRows(adminUserTrendRows())
	mock.ExpectCommit()
	got, err := repo.GetUserUsageTrend(context.Background(), start, end, "day", 12, "tokens")
	require.NoError(t, err)
	require.Empty(t, got)
	require.NotNil(t, recorder.options)
	require.True(t, recorder.options.ReadOnly)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAdminUserTrendShortWindowsKeepIndexedRawReads(t *testing.T) {
	for _, prepared := range []bool{false, true} {
		db, mock := newSQLMock(t)
		repo := newUsageLogRepositoryWithSQL(nil, db)
		repo.useDashboardRollups = true
		start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
		end := start.Add(24 * time.Hour)
		if prepared {
			repo.dashboardReadSnapshot = &dashboardRollupReadSnapshot{boundary: end}
		}
		mock.ExpectQuery(`(?s)WITH top_users AS MATERIALIZED.*FROM usage_logs.*CROSS JOIN LATERAL`).
			WithArgs(start, end, 12).WillReturnRows(adminUserTrendRows())
		got, err := repo.GetUserUsageTrend(context.Background(), start, end, "hour", 12, "tokens")
		require.NoError(t, err)
		require.Empty(t, got)
		require.NoError(t, mock.ExpectationsWereMet())
	}
}

func TestAdminUserTrendRollupMetadataFailureStopsRead(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := newUsageLogRepositoryWithSQL(nil, db)
	repo.useDashboardRollups = true
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	repo.dashboardReadSnapshot = &dashboardRollupReadSnapshot{boundary: start.Add(24 * time.Hour)}
	want := errors.New("rollup metadata unavailable")
	mock.ExpectQuery(`WITH rollup_hours AS MATERIALIZED`).WillReturnError(want)
	got, err := repo.GetUserUsageTrend(context.Background(), start, start.Add(48*time.Hour), "day", 12, "tokens")
	require.ErrorIs(t, err, want)
	require.Nil(t, got)
	require.NoError(t, mock.ExpectationsWereMet())
}

func adminUserTrendRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"date", "user_id", "email", "username", "requests", "tokens", "cost", "actual_cost"})
}
