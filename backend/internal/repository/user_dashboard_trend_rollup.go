package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/lib/pq"
)

// Only complete UTC hours that fit one database-session calendar bucket can be
// substituted. Partial, dirty and local bucket boundary hours stay on raw reads.
func (r *usageLogRepository) userTrendRollupSource(ctx context.Context, userID int64, start, end time.Time, dateFormat string) (string, []any, error) {
	args := []any{userID, start, end}
	firstHour := start.UTC().Truncate(time.Hour)
	if firstHour.Before(start) {
		firstHour = firstHour.Add(time.Hour)
	}
	lastHour := end.UTC().Truncate(time.Hour)
	if r.dashboardReadSnapshot.boundary.Before(lastHour) {
		lastHour = r.dashboardReadSnapshot.boundary
	}
	if !firstHour.Before(lastHour) {
		return "", args, nil
	}
	var usable bool
	var rawHours pq.StringArray
	err := scanSingleRow(ctx, r.sql, fmt.Sprintf(`WITH rollup_hours AS MATERIALIZED (
		SELECT DISTINCT bucket_start,
			TO_CHAR(bucket_start, '%s') = TO_CHAR(bucket_start + INTERVAL '1 hour' - INTERVAL '1 microsecond', '%s') AS compatible
		FROM usage_dashboard_hourly_rollups
		WHERE user_id = $1 AND bucket_start >= $2 AND bucket_start < $3
	), raw_hours AS (
		SELECT bucket_start FROM rollup_hours WHERE NOT compatible
		UNION SELECT bucket_start FROM unnest($4::timestamptz[]) AS d(bucket_start)
		WHERE bucket_start >= $2 AND bucket_start < $3
	)
	SELECT EXISTS (SELECT 1 FROM rollup_hours h WHERE compatible
		AND NOT EXISTS (SELECT 1 FROM raw_hours d WHERE d.bucket_start = h.bucket_start)),
		COALESCE((SELECT array_agg(bucket_start::text ORDER BY bucket_start) FROM raw_hours), ARRAY[]::text[])`, dateFormat, dateFormat),
		[]any{userID, firstHour, lastHour, pq.Array(r.dashboardReadSnapshot.dirty)}, &usable, &rawHours)
	if err != nil || !usable {
		return "", args, err
	}
	args = append(args, firstHour, lastHour, pq.Array([]string(rawHours)))
	rawMeasures := `ul.created_at, 1::bigint AS requests, ul.input_tokens::bigint, ul.output_tokens::bigint,
		ul.cache_creation_tokens::bigint, ul.cache_read_tokens::bigint,
		ul.total_cost, ul.actual_cost, GREATEST(ul.actual_cost - ul.compensated_cost, 0) AS net_actual_cost`
	return `SELECT bucket_start AS created_at, requests, input_tokens, output_tokens,
		cache_creation_tokens, cache_read_tokens, total_cost, actual_cost, net_actual_cost
	FROM usage_dashboard_hourly_rollups
	WHERE user_id = $1 AND bucket_start >= $4::timestamptz AND bucket_start < $5::timestamptz
		AND NOT (bucket_start = ANY($6::timestamptz[]))
	UNION ALL SELECT ` + rawMeasures + ` FROM usage_logs ul
	WHERE ul.user_id = $1 AND ul.created_at >= $2 AND ul.created_at < $4::timestamptz
	UNION ALL SELECT ` + rawMeasures + ` FROM usage_logs ul
	WHERE ul.user_id = $1 AND ul.created_at >= $5::timestamptz AND ul.created_at < $3
	UNION ALL SELECT ` + rawMeasures + ` FROM unnest($6::timestamptz[]) AS d(bucket_start)
	JOIN usage_logs ul ON ul.created_at >= d.bucket_start AND ul.created_at < d.bucket_start + INTERVAL '1 hour'
	WHERE ul.user_id = $1 AND ul.created_at >= $4::timestamptz AND ul.created_at < $5::timestamptz`, args, nil
}
