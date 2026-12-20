//go:build localprobe && !integration

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func userListProbeDB(t *testing.T) *sql.DB {
	t.Helper()
	if os.Getenv("SUB2API_USER_LIST_LOCAL_PROBE") != "1" {
		t.Skip("requires explicit opt-in for the local restored-data probe")
	}
	require.Equal(t, "127.0.0.1", os.Getenv("DATABASE_HOST"))
	require.Equal(t, "55429", os.Getenv("DATABASE_PORT"))
	first := func(keys ...string) string {
		for _, key := range keys {
			if value := os.Getenv(key); value != "" {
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
		"application_name": {"sub2-user-list-local-probe"}}.Encode()
	db, err := sql.Open("postgres", dsn.String())
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	return db
}

func userListProbeQuery(fast bool, page, size int, filter string) (string, []any) {
	u := entsql.Table("users")
	s := entsql.Dialect(dialect.Postgres).Select(u.C("id")).From(u).
		Where(entsql.IsNull(u.C("deleted_at")))
	if filter != "" {
		s.Where(entsql.EQ(u.C("status"), filter))
	}
	orders := userLastUsedAtOrder("desc")
	if fast {
		orders = userListOrder(pagination.PaginationParams{
			Page: page, PageSize: size, SortBy: "last_used_at", SortOrder: "desc",
		})
	}
	for _, order := range orders {
		order(s)
	}
	return s.Limit(size).Offset((page - 1) * size).Query()
}

func userListProbeIDs(t *testing.T, tx *sql.Tx, fast bool, page, size int, filter string) []int64 {
	t.Helper()
	query, args := userListProbeQuery(fast, page, size, filter)
	rows, err := tx.Query(query, args...)
	require.NoError(t, err)
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		require.NoError(t, rows.Scan(&id))
		ids = append(ids, id)
	}
	require.NoError(t, rows.Err())
	return ids
}

func TestUserListRecentWindowCorrectnessLocal(t *testing.T) {
	db := userListProbeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	conn, err := db.Conn(ctx)
	require.NoError(t, err)
	defer conn.Close()
	_, err = conn.ExecContext(ctx, `CREATE TEMP TABLE users (id BIGINT PRIMARY KEY, deleted_at TIMESTAMPTZ, status TEXT);
		CREATE TEMP TABLE usage_logs (user_id BIGINT, created_at TIMESTAMPTZ);
		CREATE INDEX ON usage_logs (created_at);
		CREATE INDEX ON usage_logs (user_id, created_at)`)
	require.NoError(t, err)
	for _, scenario := range []string{"normal", "same_timestamp", "one_noisy_user", "no_usage"} {
		t.Run(scenario, func(t *testing.T) {
			tx, err := conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
			require.NoError(t, err)
			defer tx.Rollback()
			_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.users
				SELECT id, CASE WHEN id % 7 = 0 THEN NOW() ELSE NULL END,
				CASE WHEN id % 11 = 0 THEN 'rare' ELSE 'active' END FROM generate_series(1, 200) id`)
			require.NoError(t, err)
			if scenario != "no_usage" {
				_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_logs
					SELECT 1 + id % 150, NOW() - id * INTERVAL '1 second' FROM generate_series(1, 7000) id`)
				require.NoError(t, err)
			}
			switch scenario {
			case "same_timestamp":
				_, err = tx.ExecContext(ctx, `UPDATE pg_temp.usage_logs SET created_at = NOW()`)
			case "one_noisy_user":
				_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_logs
					SELECT 1, NOW() FROM generate_series(1, 5000)`)
			}
			require.NoError(t, err)
			for _, filter := range []string{"", "active", "rare", "missing"} {
				for page := 1; page <= 5; page++ {
					want := userListProbeIDs(t, tx, false, page, 50, filter)
					got := userListProbeIDs(t, tx, true, page, 50, filter)
					require.Equal(t, want, got, "scenario=%s filter=%s page=%d", scenario, filter, page)
				}
			}
		})
	}
}

func TestUserListFilteredRecentCandidatesEntLocal(t *testing.T) {
	db := userListProbeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// Shadow real tables with synthetic fixtures on this connection only.
	_, err := db.ExecContext(ctx, `
		CREATE TEMP TABLE users (LIKE public.users INCLUDING DEFAULTS);
		CREATE TEMP TABLE api_keys (LIKE public.api_keys INCLUDING DEFAULTS);
		CREATE TEMP TABLE user_allowed_groups (LIKE public.user_allowed_groups INCLUDING DEFAULTS);
		CREATE TEMP TABLE usage_logs (user_id BIGINT, created_at TIMESTAMPTZ);
		INSERT INTO pg_temp.users (id, email, username, password_hash, role, status)
		SELECT -id, 'fixture-user-' || id || '@example.com', 'fixture-user-' || id,
			'hash', 'user', CASE WHEN id = 200 THEN 'disabled' ELSE 'active' END
		FROM generate_series(1, 201) id;
		INSERT INTO pg_temp.usage_logs
		SELECT -(1 + (id - 1) % 100), NOW() - id * INTERVAL '1 second' FROM generate_series(1, 6000) id;
		INSERT INTO pg_temp.usage_logs VALUES (-200, NOW() - INTERVAL '30 days');
		SET default_transaction_read_only = on`)
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	repo := newUserRepositoryWithSQL(client, db)
	includeSubscriptions := false
	for _, tt := range []struct {
		name    string
		filters service.UserListFilters
		id      int64
	}{
		{name: "email with older usage", filters: service.UserListFilters{Search: "fixture-user-200@example.com"}, id: -200},
		{name: "email without usage", filters: service.UserListFilters{Search: "fixture-user-201@example.com"}, id: -201},
		{name: "status with older usage", filters: service.UserListFilters{Status: "disabled"}, id: -200},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.filters.IncludeSubscriptions = &includeSubscriptions
			users, result, err := repo.ListWithFilters(ctx, pagination.PaginationParams{
				Page: 1, PageSize: 50, SortBy: "last_used_at", SortOrder: "desc",
			}, tt.filters)
			require.NoError(t, err)
			require.EqualValues(t, 1, result.Total)
			require.Len(t, users, 1, "a counted user must remain visible outside the recent usage window")
			require.Equal(t, tt.id, users[0].ID)
		})
	}
}

func TestBatchUserUsageTimeAndPlatformBoundariesLocal(t *testing.T) {
	db := userListProbeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := db.Conn(ctx)
	require.NoError(t, err)
	defer conn.Close()
	_, err = conn.ExecContext(ctx, `CREATE TEMP TABLE groups (id BIGINT PRIMARY KEY, platform TEXT);
		CREATE TEMP TABLE accounts (id BIGINT PRIMARY KEY, platform TEXT);
		CREATE TEMP TABLE usage_logs (user_id BIGINT, group_id BIGINT, account_id BIGINT, actual_cost NUMERIC, created_at TIMESTAMPTZ)`)
	require.NoError(t, err)
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `SET LOCAL TIME ZONE 'UTC';
		INSERT INTO pg_temp.groups VALUES (1, 'gemini'), (2, 'composite'), (3, '');
		INSERT INTO pg_temp.accounts VALUES (1, 'openai'), (2, 'anthropic');
		INSERT INTO pg_temp.usage_logs VALUES
		(7,1,1,1.01,'2026-12-01'), (7,1,1,2.02,'2026-12-19'),
		(7,2,1,3.03,'2026-12-19'), (7,2,2,4.04,'2026-12-19'),
		(7,3,1,5.05,'2026-12-19'), (7,NULL,2,6.06,'2026-12-19'),
		(7,NULL,NULL,7.07,'2026-12-19'), (7,2,NULL,8.08,'2026-12-19'),
		(7,1,1,999,'2026-11-30'), (7,1,1,9.09,'2026-12-20'),
		(7,1,1,0,'2026-12-19'), (7,1,1,-999,'2026-12-19'),
		(8,1,1,999,'2026-12-19')`)
	require.NoError(t, err)
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	today, end := start.AddDate(0, 0, 18), start.AddDate(0, 0, 19)
	for _, lowerBound := range []time.Time{start, end} {
		rows, err := tx.QueryContext(ctx, batchUserUsageStatsQuery, pq.Array([]int64{7, 9}), lowerBound, end, today)
		require.NoError(t, err)
		got := map[string][2]string{}
		for rows.Next() {
			var id int64
			var platform sql.NullString
			var total, current string
			require.NoError(t, rows.Scan(&id, &platform, &total, &current))
			require.Equal(t, int64(7), id)
			got[platform.String] = [2]string{total, current}
		}
		require.NoError(t, rows.Err())
		require.NoError(t, rows.Close())
		want := map[string][2]string{
			"gemini": {"3.03", "11.11"}, "openai": {"8.08", "8.08"},
			"anthropic": {"10.10", "10.10"}, "": {"15.15", "15.15"},
		}
		if lowerBound.Equal(end) {
			for platform, values := range want {
				values[0] = "0"
				want[platform] = values
			}
		}
		require.Equal(t, want, got)
	}
}

func TestUserListRestoredPerformanceLocal(t *testing.T) {
	db := userListProbeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `SET LOCAL statement_timeout = '60s'; SET LOCAL lock_timeout = '100ms';
		SET LOCAL max_parallel_workers_per_gather = 0`)
	require.NoError(t, err)
	var expected []int64
	for round := 0; round < 3; round++ {
		for _, fast := range []bool{false, true} {
			started := time.Now()
			ids := userListProbeIDs(t, tx, fast, 1, 50, "")
			t.Logf("user_list_query fast=%t round=%d rows=%d elapsed_ms=%.3f", fast, round, len(ids), float64(time.Since(started).Microseconds())/1000)
			if expected == nil {
				expected = ids
			}
			require.True(t, reflect.DeepEqual(expected, ids), "restored-data user order must match")
		}
	}
	start, end, today := time.Now().AddDate(0, 0, -30), time.Now(), timezone.Today()
	baseline := `SELECT ul.user_id, ` + usageLogEffectivePlatformExpr + ` AS platform,
		COALESCE(SUM(ul.actual_cost) FILTER (WHERE ul.created_at >= $2 AND ul.created_at < $3), 0),
		COALESCE(SUM(ul.actual_cost) FILTER (WHERE ul.created_at >= $4), 0)
		FROM usage_logs ul LEFT JOIN groups g ON g.id = ul.group_id LEFT JOIN accounts a ON a.id = ul.account_id
		WHERE ul.user_id = ANY($1) AND ul.created_at >= LEAST($2, $4) AND ` + usageLogSuccessFilterUL + `
		GROUP BY ul.user_id, ` + usageLogEffectivePlatformExpr
	var expectedUsage map[string]string
	for round := 0; round < 2; round++ {
		for _, fast := range []bool{false, true} {
			query := baseline
			if fast {
				query = batchUserUsageStatsQuery
			}
			if os.Getenv("SUB2API_USER_LIST_PROBE_PLANS_ONLY") == "1" {
				rows, err := tx.QueryContext(ctx, "EXPLAIN "+query, pq.Array(expected), start, end, today)
				require.NoError(t, err)
				for rows.Next() {
					var line string
					require.NoError(t, rows.Scan(&line))
					if strings.Contains(line, "cost=") || strings.Contains(line, "Functions:") || strings.Contains(line, "Options:") {
						t.Logf("usage_plan fast=%t %s", fast, line)
					}
				}
				require.NoError(t, rows.Err())
				require.NoError(t, rows.Close())
				continue
			}
			started := time.Now()
			rows, err := tx.QueryContext(ctx, query, pq.Array(expected), start, end, today)
			require.NoError(t, err)
			got := map[string]string{}
			for rows.Next() {
				var id int64
				var platform sql.NullString
				var total, current string
				require.NoError(t, rows.Scan(&id, &platform, &total, &current))
				got[fmt.Sprintf("%d:%v", id, platform)] = total + ":" + current
			}
			require.NoError(t, rows.Err())
			require.NoError(t, rows.Close())
			t.Logf("user_usage_query fast=%t round=%d rows=%d elapsed_ms=%.3f", fast, round, len(got), float64(time.Since(started).Microseconds())/1000)
			if expectedUsage == nil {
				expectedUsage = got
			}
			require.True(t, reflect.DeepEqual(expectedUsage, got), "all platform amounts must match without rounding")
		}
	}
}
