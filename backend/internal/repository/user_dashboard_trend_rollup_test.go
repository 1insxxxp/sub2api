package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestUserUsageTrendUsesPreparedRollupSnapshot(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := newUsageLogRepositoryWithSQL(nil, db)
	start := time.Date(2026, 11, 1, 0, 15, 0, 0, time.UTC)
	end := start.Add(48 * time.Hour)
	boundary := start.Add(24 * time.Hour).Truncate(time.Hour)
	repo.useDashboardRollups = true
	repo.dashboardReadSnapshot = &dashboardRollupReadSnapshot{boundary: boundary}
	mock.ExpectQuery(`(?s)WITH rollup_hours AS MATERIALIZED.*FROM usage_dashboard_hourly_rollups.*raw_hours AS.*SELECT EXISTS`).
		WithArgs(int64(1), start.Truncate(time.Hour).Add(time.Hour), boundary, pq.Array([]string(nil))).
		WillReturnRows(sqlmock.NewRows([]string{"usable", "raw_hours"}).AddRow(true, "{\"2026-11-01 04:00:00+00\"}"))
	mock.ExpectQuery(`(?s)WITH dashboard_trend_usage AS.*FROM usage_dashboard_hourly_rollups.*UNION ALL.*FROM usage_logs.*unnest\(\$6::timestamptz\[\]\).*SUM\(requests\).*FROM dashboard_trend_usage`).
		WithArgs(int64(1), start, end, start.Truncate(time.Hour).Add(time.Hour), boundary, pq.Array([]string{"2026-11-01 04:00:00+00"})).
		WillReturnRows(trendRollupRows().AddRow("2026-11-01", 2, 100, 20, 3, 4, 127, 0.5, 0.25, 0.2))
	got, err := repo.GetUserUsageTrendByUserID(context.Background(), 1, start, end, "day")
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.EqualValues(t, 2, got[0].Requests)
	require.EqualValues(t, 127, got[0].TotalTokens)
	require.Equal(t, 0.2, got[0].NetActualCost)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserUsageTrendRollupFallbacks(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 15, 0, 0, time.UTC)
	for _, tc := range []struct {
		name       string
		enabled    bool
		end        time.Time
		usableTest bool
	}{
		{"disabled", false, start.Add(48 * time.Hour), false},
		{"partial_hour", true, start.Add(15 * time.Minute), false},
		{"no_compatible_hours", true, start.Add(48 * time.Hour), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := newSQLMock(t)
			repo := newUsageLogRepositoryWithSQL(nil, db)
			repo.useDashboardRollups = tc.enabled
			repo.dashboardReadSnapshot = &dashboardRollupReadSnapshot{boundary: start.Add(24 * time.Hour).Truncate(time.Hour)}
			if tc.usableTest {
				mock.ExpectQuery(`(?s)WITH rollup_hours AS MATERIALIZED.*SELECT EXISTS`).
					WillReturnRows(sqlmock.NewRows([]string{"usable", "raw_hours"}).AddRow(false, "{}"))
			}
			mock.ExpectQuery(`(?s)COUNT\(\*\) as requests.*FROM usage_logs.*WHERE user_id = \$1 AND created_at >= \$2 AND created_at < \$3`).
				WithArgs(int64(1), start, tc.end).WillReturnRows(trendRollupRows())
			rows, err := repo.GetUserUsageTrendByUserID(context.Background(), 1, start, tc.end, "hour")
			require.NoError(t, err)
			require.Empty(t, rows)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUserUsageTrendUnreadyRollupUsesReadOnlySnapshot(t *testing.T) {
	db, mock := newSQLMock(t)
	recorder := &trendSnapshotBeginRecorder{sqlExecutor: db, db: db}
	repo := newUsageLogRepositoryWithSQL(nil, recorder)
	repo.useDashboardRollups = true
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	mock.ExpectBegin()
	mock.ExpectExec(`LOCK TABLE usage_logs IN ACCESS SHARE MODE`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(`(?s)SELECT enabled AND ready.*FROM usage_dashboard_rollup_state`).WithArgs(sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"ready", "boundary", "dirty", "from", "until"}).
			AddRow(false, start, "{}", nil, nil))
	mock.ExpectQuery(`(?s)FROM usage_logs.*WHERE user_id = \$1 AND created_at >= \$2 AND created_at < \$3`).
		WithArgs(int64(1), start, end).WillReturnRows(trendRollupRows())
	mock.ExpectCommit()
	rows, err := repo.GetUserUsageTrendByUserID(context.Background(), 1, start, end, "day")
	require.NoError(t, err)
	require.Empty(t, rows)
	require.Equal(t, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true}, recorder.options)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserUsageTrendReadCommittedTransactionKeepsRawReads(t *testing.T) {
	db, mock := newSQLMock(t)
	mock.ExpectBegin()
	tx, err := db.Begin()
	require.NoError(t, err)
	repo := newUsageLogRepositoryWithSQL(nil, tx)
	repo.useDashboardRollups = true
	mock.ExpectQuery(`SHOW transaction_isolation`).WillReturnRows(sqlmock.NewRows([]string{"transaction_isolation"}).AddRow("read committed"))
	mock.ExpectQuery(`(?s)COUNT\(\*\) as requests.*FROM usage_logs`).WillReturnRows(trendRollupRows())
	mock.ExpectCommit()
	_, err = repo.GetUserUsageTrendByUserID(context.Background(), 1, time.Now().Add(-48*time.Hour), time.Now(), "day")
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserUsageTrendSnapshotErrorsDoNotReturnPartialResults(t *testing.T) {
	for _, prepared := range []bool{false, true} {
		db, mock := newSQLMock(t)
		repo := newUsageLogRepositoryWithSQL(nil, db)
		repo.useDashboardRollups = true
		start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
		want := errors.New("snapshot unavailable")
		if prepared {
			repo.dashboardReadSnapshot = &dashboardRollupReadSnapshot{boundary: start.Add(48 * time.Hour)}
			mock.ExpectQuery(`WITH rollup_hours AS MATERIALIZED`).WillReturnError(want)
		} else {
			mock.ExpectBegin()
			mock.ExpectExec(`LOCK TABLE usage_logs IN ACCESS SHARE MODE`).WillReturnError(want)
			mock.ExpectRollback()
		}
		rows, err := repo.GetUserUsageTrendByUserID(context.Background(), 1, start, start.Add(72*time.Hour), "day")
		require.ErrorIs(t, err, want)
		require.Nil(t, rows)
		require.NoError(t, mock.ExpectationsWereMet())
	}
}

type trendSnapshotBeginRecorder struct {
	sqlExecutor
	db      *sql.DB
	options *sql.TxOptions
}

func (r *trendSnapshotBeginRecorder) BeginTx(ctx context.Context, options *sql.TxOptions) (*sql.Tx, error) {
	copy := *options
	r.options = &copy
	return r.db.BeginTx(ctx, options)
}

func trendRollupRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"date", "requests", "input_tokens", "output_tokens", "cache_creation_tokens", "cache_read_tokens", "total_tokens", "cost", "actual_cost", "net_actual_cost"})
}
