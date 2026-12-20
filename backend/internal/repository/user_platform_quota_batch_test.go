package repository

import (
	"context"
	"errors"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestUserQuotaBatchUsesSingleQueryAndExcludesDeletedUsers(t *testing.T) {
	db, mock := newSQLMock(t)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	repo := NewUserPlatformQuotaServiceAdapter(NewUserPlatformQuotaRepository(client))
	batch, ok := repo.(service.UserPlatformQuotaBatchReader)
	require.True(t, ok)
	mock.ExpectQuery(`(?s)SELECT .*FROM "user_platform_quotas" WHERE .*"user_id" IN \(\$1, \$2\).*"deleted_at" IS NULL.*"users".*"deleted_at" IS NULL`).
		WithArgs(int64(7), int64(8)).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "platform", "daily_usage_usd", "daily_limit_usd"}).
			AddRow(7, "gemini", 3.5, 10.0))
	rows, err := batch.ListByUsers(context.Background(), []int64{7, 8, 7, 0, -1})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, int64(7), rows[0].UserID)
	require.Equal(t, 3.5, rows[0].DailyUsageUSD)
	require.Equal(t, 10.0, *rows[0].DailyLimitUSD)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserQuotaBatchEmptySkipsDatabaseAndPreservesErrors(t *testing.T) {
	db, mock := newSQLMock(t)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	repo := &userPlatformQuotaRepository{client: client}
	rows, err := repo.ListByUsers(context.Background(), []int64{0, -1})
	require.NoError(t, err)
	require.Empty(t, rows)
	expected := errors.New("quota database unavailable")
	mock.ExpectQuery(`SELECT .*FROM "user_platform_quotas"`).WithArgs(int64(7)).WillReturnError(expected)
	_, err = repo.ListByUsers(context.Background(), []int64{7})
	require.ErrorIs(t, err, expected)
	require.NoError(t, mock.ExpectationsWereMet())
}
