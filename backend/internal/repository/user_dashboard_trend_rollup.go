package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/lib/pq"
)

type dashboardTrendReadHours struct {
	first, last time.Time
	raw         []string
}

// Only complete UTC hours that fit one database-session calendar bucket can be
// substituted. Partial, dirty and local bucket boundary hours stay on raw reads.
func (r *usageLogRepository) loadTrendRollupHours(ctx context.Context, userID *int64, start, end time.Time, dateFormat string) (*dashboardTrendReadHours, error) {
	firstHour := start.UTC().Truncate(time.Hour)
	if firstHour.Before(start) {
		firstHour = firstHour.Add(time.Hour)
	}
	lastHour := end.UTC().Truncate(time.Hour)
	if r.dashboardReadSnapshot.boundary.Before(lastHour) {
		lastHour = r.dashboardReadSnapshot.boundary
	}
	if !firstHour.Before(lastHour) {
		return nil, nil
	}
	args := []any{firstHour, lastHour, pq.Array(r.dashboardReadSnapshot.dirty)}
	firstParam, lastParam, dirtyParam := 1, 2, 3
	scope := ""
	if userID != nil {
		args = append([]any{*userID}, args...)
		firstParam, lastParam, dirtyParam = 2, 3, 4
		scope = "user_id = $1 AND "
	}
	bounds := fmt.Sprintf("bucket_start >= $%d AND bucket_start < $%d", firstParam, lastParam)
	var usable bool
	var rawHours pq.StringArray
	// A backward offset change can cross midnight and return to the starting
	// date inside one UTC hour. Matching endpoint labels alone is insufficient.
	err := scanSingleRow(ctx, r.sql, fmt.Sprintf(`WITH rollup_hours AS MATERIALIZED (
		SELECT bucket_start,
			TO_CHAR(bucket_start, '%s') = TO_CHAR(bucket_start + INTERVAL '1 hour' - INTERVAL '1 microsecond', '%s')
				AND EXTRACT(TIMEZONE FROM bucket_start) = EXTRACT(TIMEZONE FROM bucket_start + INTERVAL '1 hour' - INTERVAL '1 microsecond') AS compatible
		FROM (SELECT DISTINCT bucket_start FROM usage_dashboard_hourly_rollups WHERE %s%s) h
	), raw_hours AS (
		SELECT bucket_start FROM rollup_hours WHERE NOT compatible
		UNION SELECT bucket_start FROM unnest($%d::timestamptz[]) AS d(bucket_start)
		WHERE %s
	)
	SELECT EXISTS (SELECT 1 FROM rollup_hours h WHERE compatible
		AND NOT EXISTS (SELECT 1 FROM raw_hours d WHERE d.bucket_start = h.bucket_start)),
		COALESCE((SELECT array_agg(bucket_start::text ORDER BY bucket_start) FROM raw_hours), ARRAY[]::text[])`, dateFormat, dateFormat, scope, bounds, dirtyParam, bounds),
		args, &usable, &rawHours)
	if err != nil || !usable {
		return nil, err
	}
	return &dashboardTrendReadHours{first: firstHour, last: lastHour, raw: []string(rawHours)}, nil
}

func (r *usageLogRepository) userTrendRollupSource(ctx context.Context, userID int64, start, end time.Time, dateFormat string) (string, []any, error) {
	args := []any{userID, start, end}
	hours, err := r.loadTrendRollupHours(ctx, &userID, start, end, dateFormat)
	if err != nil || hours == nil {
		return "", args, err
	}
	args = append(args, hours.first, hours.last, pq.Array(hours.raw))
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
