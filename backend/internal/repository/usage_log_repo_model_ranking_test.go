package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestModelRankingUsesOnlyAuthorizedGroupsAcrossUsers(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := &usageLogRepository{sql: db}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	mock.ExpectQuery(`(?s)WHERE ul\.created_at >= \$1\s+AND ul\.created_at < \$2\s+AND ul\.group_id = ANY\(\$3\)\s+AND ul\.actual_cost > 0.*GROUP BY 1, ul\.group_id.*ORDER BY requests DESC, ul\.group_id ASC, model ASC\s+LIMIT 30\s*\).*LEFT JOIN groups g`).
		WithArgs(start, end, "{7}").
		WillReturnRows(sqlmock.NewRows([]string{"model", "group_id", "group_name", "requests"}).AddRow("model-a", 7, "Group", 12))
	items, err := repo.GetModelRankingUsage(context.Background(), start, end, []int64{7})
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, int64(7), items[0].GroupID)
	require.Equal(t, int64(12), items[0].Requests)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestModelRankingEmptyGroupsDoesNotQuery(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := &usageLogRepository{sql: db}
	items, err := repo.GetModelRankingUsage(context.Background(), time.Now(), time.Now(), nil)
	require.NoError(t, err)
	require.Empty(t, items)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestWeightedModelRankingFiltersFamilyAndOrdersByRequestsPlusTokens(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := &usageLogRepository{sql: db}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	mock.ExpectQuery(`(?s)WITH billable AS MATERIALIZED .*CROSS JOIN LATERAL .*ul\.group_id = scope\.group_id.*`+
		`ul\.actual_cost > 0.*GROUP BY 1.*FROM billable WHERE model ILIKE '%' \|\| \$4 \|\| '%'.*`+
		`ORDER BY mt\.requests \+ mt\.tokens / 1000\.0 \* mt\.weight DESC.*LIMIT 20`).
		WithArgs(start, end, "{7}", "claude", `{"claude-sonnet":1.5}`).
		WillReturnRows(sqlmock.NewRows([]string{"model", "group_id", "group_name", "requests", "tokens"}).AddRow("claude-sonnet", 7, "Claude", 12, 8000))
	items, err := repo.GetWeightedModelRankingUsage(context.Background(), start, end, []int64{7}, service.ModelRankingFamilyClaude, map[string]float64{"claude-sonnet": 1.5})
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, int64(12), items[0].Requests)
	require.Equal(t, int64(8000), items[0].Tokens)
	require.NoError(t, mock.ExpectationsWereMet())
}
