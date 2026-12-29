//go:build localprobe && !integration

package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/stretchr/testify/require"
)

func TestActivityHeatmapGroupingCorrectnessLocal(t *testing.T) {
	db := adminPerformanceProbeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := db.Conn(ctx)
	require.NoError(t, err)
	defer conn.Close()
	_, err = conn.ExecContext(ctx, `SET default_transaction_read_only = off`)
	require.NoError(t, err)
	_, err = conn.ExecContext(ctx, `CREATE TEMP TABLE usage_logs (
			id BIGINT PRIMARY KEY, user_id BIGINT, api_key_id BIGINT, group_id BIGINT,
			created_at TIMESTAMPTZ, model TEXT, requested_model TEXT,
			input_tokens INT, output_tokens INT, cache_creation_tokens INT, cache_read_tokens INT,
			actual_cost NUMERIC, image_output_tokens INT, image_count INT, request_type INT, stream BOOLEAN,
			expected_outcome TEXT);
		CREATE TEMP TABLE usage_response_outcomes (
			id BIGINT PRIMARY KEY, usage_log_id BIGINT UNIQUE, user_id BIGINT, collector_version INT,
			disconnect_source TEXT, http_status INT, upstream_status INT, upstream_error_kind TEXT,
			stream_completed BOOLEAN, has_text BOOLEAN, has_tool_call BOOLEAN, has_reasoning BOOLEAN, has_media BOOLEAN);
		CREATE TEMP TABLE empty_response_claims (usage_log_id BIGINT UNIQUE, reason_code TEXT)`)
	require.NoError(t, err)
	_, err = conn.ExecContext(ctx, `SET default_transaction_read_only = on`)
	require.NoError(t, err)
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	require.NoError(t, err)
	defer tx.Rollback()
	start := time.Date(2026, 12, 1, 15, 59, 59, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_logs
		SELECT i, CASE WHEN i=30 THEN 2 ELSE 1 END, 2 + i%2, 3 + i%2,
			CASE WHEN i=28 THEN $2::timestamptz WHEN i=29 THEN $1::timestamptz - INTERVAL '1 second'
			ELSE $1::timestamptz + i%3 * INTERVAL '1 second' END,
			CASE WHEN i%4=0 THEN NULL WHEN i%4=1 THEN '' ELSE 'raw-' || i%2 END,
			CASE WHEN i%5=0 THEN NULL WHEN i%5=1 THEN '' WHEN i%5=2 THEN ' ' ELSE 'requested-' || i%3 END,
			CASE WHEN i=7 THEN 2147483647 ELSE i+1 END,
			CASE WHEN i IN (2,18,23,30) THEN i ELSE 0 END, i%4, i%7,
			CASE WHEN i IN (1,7,17) THEN 0.000000013 * i ELSE 0 END,
			CASE WHEN i=3 THEN 3 ELSE 0 END, CASE WHEN i=4 THEN 1 ELSE 0 END,
			CASE WHEN i IN (7,24) THEN 4 ELSE 0 END, i IN (15,23,26),
			CASE WHEN i IN (6,7,10,11,12,13,19,27) THEN 'failure'
			WHEN i IN (14,15,26) THEN 'unknown' WHEN i IN (17,25) THEN 'empty' ELSE 'success' END
		FROM generate_series(1,30) i`, start, end)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `INSERT INTO pg_temp.usage_response_outcomes
		SELECT i, i, 1, CASE WHEN i=18 THEN 0 ELSE 1 END,
			CASE i WHEN 12 THEN 'server' WHEN 13 THEN 'upstream' WHEN 14 THEN 'client' ELSE 'none' END,
			CASE WHEN i=10 THEN 400 WHEN i IN (14,27) THEN 500 ELSE 200 END,
			CASE WHEN i=11 THEN 429 ELSE 200 END, CASE WHEN i=9 THEN 'upstream_error' ELSE 'none' END,
			i NOT IN (15,16,26), i IN (8,9,10,11,12,13,14,15,16,24,27), i=22, i=20, i=21
		FROM generate_series(8,27) i WHERE i NOT IN (19,23);
		INSERT INTO pg_temp.usage_response_outcomes (id, usage_log_id, user_id, collector_version, http_status)
		VALUES (31, 2, 2, 1, 500);
		INSERT INTO pg_temp.empty_response_claims VALUES (5,'effective_output'), (19,'other')`)
	require.NoError(t, err)
	repo := newUsageLogRepositoryWithSQL(nil, tx)
	for _, zone := range []string{"UTC", "Asia/Shanghai", "America/New_York"} {
		t.Run(zone, func(t *testing.T) {
			_, err := tx.ExecContext(ctx, `SELECT set_config('TimeZone', $1, true)`, zone)
			require.NoError(t, err)
			stream := true
			for _, tc := range []struct {
				name    string
				filters usagestats.UsageLogFilters
				where   string
			}{
				{"user", usagestats.UsageLogFilters{UserID: 1}, "user_id=1"},
				{"key_and_group", usagestats.UsageLogFilters{UserID: 1, APIKeyID: 3, GroupID: 4}, "user_id=1 AND api_key_id=3 AND group_id=4"},
				{"raw_model", usagestats.UsageLogFilters{UserID: 1, Model: "raw-0"}, "user_id=1 AND model='raw-0'"},
				{"requested_model", usagestats.UsageLogFilters{UserID: 1, Model: "requested-1", ModelFilterSource: usagestats.ModelSourceRequested}, "user_id=1 AND COALESCE(NULLIF(TRIM(requested_model),''),model)='requested-1'"},
				{"stream", usagestats.UsageLogFilters{UserID: 1, Stream: &stream}, "user_id=1 AND stream"},
				{"all_users", usagestats.UsageLogFilters{}, "TRUE"},
				{"empty", usagestats.UsageLogFilters{UserID: 999}, "user_id=999"},
			} {
				got, err := repo.GetUserActivityHeatmap(ctx, start, end, tc.filters)
				require.NoError(t, err)
				rows, err := tx.QueryContext(ctx, `SELECT
					TO_CHAR(created_at AT TIME ZONE 'Asia/Shanghai','YYYY-MM-DD') AS date,
					COUNT(*) FILTER (WHERE expected_outcome='success'), COUNT(*) FILTER (WHERE expected_outcome='failure'),
					COALESCE(SUM(input_tokens) FILTER (WHERE expected_outcome='success'),0),
					COALESCE(SUM(output_tokens) FILTER (WHERE expected_outcome='success'),0),
					COALESCE(SUM(input_tokens+output_tokens+cache_creation_tokens+cache_read_tokens) FILTER (WHERE expected_outcome='success'),0),
					COALESCE(SUM(actual_cost) FILTER (WHERE expected_outcome='success'),0),
					COUNT(DISTINCT COALESCE(NULLIF(requested_model,''), NULLIF(model,''))) FILTER (WHERE expected_outcome='success')
					FROM pg_temp.usage_logs WHERE created_at >= $1 AND created_at < $2 AND `+tc.where+` GROUP BY date ORDER BY date`, start, end)
				require.NoError(t, err)
				want := make([]usagestats.ActivityHeatmapDay, 0)
				for rows.Next() {
					var day usagestats.ActivityHeatmapDay
					require.NoError(t, rows.Scan(&day.Date, &day.SuccessRequests, &day.FailedRequests, &day.InputTokens,
						&day.OutputTokens, &day.TotalTokens, &day.BilledCost, &day.ModelCount))
					want = append(want, day)
				}
				require.NoError(t, rows.Err())
				require.NoError(t, rows.Close())
				require.Equal(t, want, got, tc.name)
			}
		})
	}
}
