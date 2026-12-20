package repository

import (
	"context"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestUserListLastUsedOrderBoundsRecentCandidates(t *testing.T) {
	users := entsql.Table("users")
	query := entsql.Dialect(dialect.Postgres).Select(users.C("id")).From(users).
		Where(entsql.And(entsql.IsNull(users.C("deleted_at")), entsql.EQ(users.C("status"), "active")))
	for _, order := range userListOrder(pagination.PaginationParams{
		Page: 2, PageSize: 50, SortBy: "last_used_at", SortOrder: "desc",
	}) {
		order(query)
	}
	text, args := query.Query()
	require.Contains(t, text, "recent_user_usage")
	require.Contains(t, text, "AS MATERIALIZED")
	require.Contains(t, text, "MIN(created_at)")
	require.Contains(t, text, "COUNT(*)")
	require.Contains(t, text, "MAX(created_at) FROM usage_logs")
	require.GreaterOrEqual(t, strings.Count(text, `"users"."deleted_at" IS NULL`), 2,
		"candidate eligibility must retain the original soft-delete and search filters")
	require.Contains(t, args, 100, "the guard must cover the offset and the complete page")
	require.Contains(t, args, "active")
}

func TestUserListLastUsedOrderKeepsAscendingNullOrder(t *testing.T) {
	users := entsql.Table("users")
	query := entsql.Dialect(dialect.Postgres).Select(users.C("id")).From(users)
	for _, order := range userListOrder(pagination.PaginationParams{
		Page: 1, PageSize: 50, SortBy: "last_used_at", SortOrder: "asc",
	}) {
		order(query)
	}
	text, _ := query.Query()
	require.Contains(t, text, "ASC NULLS FIRST")
	require.NotContains(t, text, "recent_user_usage", "a recent-first shortcut cannot serve ascending order")
}

func TestBatchUserUsageAggregatesBeforePlatformJoins(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := newUsageLogRepositoryWithSQL(nil, db)
	mock.ExpectQuery(`(?s)WITH user_usage AS MATERIALIZED.*unnest\(\$1::bigint\[\]\).*CROSS JOIN LATERAL.*FROM usage_logs ul.*WHERE ul.user_id = target.user_id.*GROUP BY ul.group_id, ul.account_id.*FROM user_usage ul.*LEFT JOIN groups.*LEFT JOIN accounts`).
		WithArgs(pq.Array([]int64{7, 8}), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "platform", "total_cost", "today_cost"}).
			AddRow(7, "gemini", 12.5, 1.5))
	stats, err := repo.GetBatchUserUsageStats(context.Background(), []int64{7, 8, 7}, time.Time{}, time.Time{})
	require.NoError(t, err)
	require.Equal(t, 12.5, stats[7].TotalActualCost)
	require.Equal(t, 1.5, stats[7].TodayActualCost)
	require.Zero(t, stats[8].TotalActualCost)
	require.NoError(t, mock.ExpectationsWereMet())
}
