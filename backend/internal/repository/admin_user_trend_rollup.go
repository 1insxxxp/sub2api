package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/lib/pq"
)

func (r *usageLogRepository) adminUserTrendRollupQuery(ctx context.Context, start, end time.Time, dateFormat string, limit int, metric string) (string, []any, error) {
	args := []any{start, end, limit}
	hours, err := r.loadTrendRollupHours(ctx, nil, start, end, dateFormat)
	if err != nil || hours == nil {
		return "", args, err
	}
	args = append(args, hours.first, hours.last, pq.Array(hours.raw))
	rank := "tokens"
	if metric == "actual_cost" {
		rank = metric
	}
	rawMeasures := `ul.user_id, ul.created_at, 1::bigint AS requests,
		ul.input_tokens::bigint, ul.output_tokens::bigint, ul.cache_creation_tokens::bigint,
		ul.cache_read_tokens::bigint, ul.total_cost, ul.actual_cost`
	query := `WITH dashboard_trend_usage AS (
		SELECT user_id, bucket_start AS created_at, requests,
			input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, total_cost, actual_cost
		FROM usage_dashboard_hourly_rollups
		WHERE bucket_start >= $4::timestamptz AND bucket_start < $5::timestamptz
			AND NOT (bucket_start = ANY($6::timestamptz[]))
		UNION ALL SELECT ` + rawMeasures + ` FROM usage_logs ul
		WHERE ul.created_at >= $1 AND ul.created_at < $4::timestamptz
		UNION ALL SELECT ` + rawMeasures + ` FROM usage_logs ul
		WHERE ul.created_at >= $5::timestamptz AND ul.created_at < $2
		UNION ALL SELECT ` + rawMeasures + ` FROM unnest($6::timestamptz[]) AS d(bucket_start)
		JOIN usage_logs ul ON ul.created_at >= d.bucket_start AND ul.created_at < d.bucket_start + INTERVAL '1 hour'
		WHERE ul.created_at >= $4::timestamptz AND ul.created_at < $5::timestamptz
	), user_buckets AS MATERIALIZED (
		SELECT user_id, TO_CHAR(created_at, '%s') AS date,
			SUM(requests) AS requests,
			COALESCE(SUM(input_tokens + output_tokens + cache_creation_tokens + cache_read_tokens), 0) AS tokens,
			COALESCE(SUM(total_cost), 0) AS cost,
			COALESCE(SUM(actual_cost), 0) AS actual_cost
		FROM dashboard_trend_usage
		GROUP BY user_id, date
	), top_users AS MATERIALIZED (
		SELECT user_id FROM user_buckets GROUP BY user_id
		ORDER BY SUM(%s) DESC, user_id ASC LIMIT $3
	)
	SELECT u.date, u.user_id, COALESCE(us.email, '') AS email, COALESCE(us.username, '') AS username,
		u.requests, u.tokens, u.cost, u.actual_cost
	FROM top_users JOIN user_buckets u ON u.user_id = top_users.user_id
	LEFT JOIN users us ON us.id = u.user_id
	ORDER BY date ASC, tokens DESC`
	return fmt.Sprintf(query, dateFormat, rank), args, nil
}
