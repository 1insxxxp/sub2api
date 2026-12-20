package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Bound each maintenance transaction to one new day plus 24 dirty hours.
func dashboardRollupBatchEnd(ready bool, closed time.Time, first sql.NullTime, cutoff time.Time) time.Time {
	start := closed
	if !ready {
		if !first.Valid {
			return cutoff
		}
		start = first.Time.UTC().Truncate(time.Hour)
	}
	if end := start.Add(24 * time.Hour); end.Before(cutoff) {
		return end
	}
	return cutoff
}

func syncDashboardUsageRollupBatch(ctx context.Context, tx sqlExecutor, cutoff time.Time) (bool, error) {
	cutoff = cutoff.UTC().Truncate(time.Hour)
	// Establish the source lock before taking a snapshot. TRUNCATE must not
	// invalidate a snapshot while its replacement aggregates are published.
	if _, err := tx.ExecContext(ctx, `LOCK TABLE usage_logs IN ACCESS SHARE MODE`); err != nil {
		return false, err
	}
	var acquired bool
	if err := scanSingleRow(ctx, tx, `SELECT pg_try_advisory_xact_lock(hashtext('usage_dashboard_hourly_rollups:build'))`, nil, &acquired); err != nil || !acquired {
		return false, err
	}
	var enabled, ready bool
	var closed time.Time
	if err := scanSingleRow(ctx, tx, `SELECT enabled, ready AND model_ready, closed_before FROM usage_dashboard_rollup_state WHERE id = 1`, nil, &enabled, &ready, &closed); err != nil {
		return false, err
	}
	if !enabled {
		return false, nil
	}
	if ready && cutoff.Before(closed) {
		return false, errors.New("dashboard rollup boundary cannot move backwards")
	}
	var first sql.NullTime
	if !ready {
		if err := scanSingleRow(ctx, tx, `SELECT MIN(created_at) FROM usage_logs`, nil, &first); err != nil {
			return false, err
		}
	}
	end := dashboardRollupBatchEnd(ready, closed, first, cutoff)
	if _, err := tx.ExecContext(ctx, `CREATE TEMP TABLE dashboard_rollup_build_hours(bucket_start TIMESTAMPTZ PRIMARY KEY) ON COMMIT DROP`); err != nil {
		return false, err
	}
	if ready {
		if _, err := tx.ExecContext(ctx, `INSERT INTO dashboard_rollup_build_hours
			SELECT DISTINCT bucket_start FROM usage_dashboard_rollup_changes WHERE bucket_start < $1 ORDER BY bucket_start LIMIT 24`, closed); err != nil {
			return false, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO dashboard_rollup_build_hours
			SELECT generate_series($1::timestamptz, $2::timestamptz - INTERVAL '1 hour', INTERVAL '1 hour') ON CONFLICT DO NOTHING`, closed, end); err != nil {
			return false, err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `DELETE FROM usage_dashboard_hourly_rollups; DELETE FROM usage_model_hourly_rollups`); err != nil {
			return false, err
		}
		if first.Valid && first.Time.Before(end) {
			if _, err := tx.ExecContext(ctx, `INSERT INTO dashboard_rollup_build_hours
				SELECT generate_series(date_bin(INTERVAL '1 hour', $1::timestamptz, TIMESTAMPTZ 'epoch'), $2::timestamptz - INTERVAL '1 hour', INTERVAL '1 hour')`, first.Time, end); err != nil {
				return false, err
			}
		}
	}
	if _, err := tx.ExecContext(ctx, `ANALYZE dashboard_rollup_build_hours;
		DELETE FROM usage_dashboard_hourly_rollups WHERE bucket_start IN (SELECT bucket_start FROM dashboard_rollup_build_hours);
		DELETE FROM usage_model_hourly_rollups WHERE bucket_start IN (SELECT bucket_start FROM dashboard_rollup_build_hours)`); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO usage_dashboard_hourly_rollups
		SELECT h.bucket_start, ul.user_id, ul.api_key_id, ul.account_id, COALESCE(ul.group_id, 0), ul.actual_cost > 0,
		COUNT(*), SUM(ul.input_tokens), SUM(ul.output_tokens), SUM(ul.cache_creation_tokens), SUM(ul.cache_read_tokens),
		SUM(ul.total_cost), SUM(ul.actual_cost), SUM(GREATEST(ul.actual_cost - ul.compensated_cost, 0)),
		COALESCE(SUM(ul.duration_ms), 0), COUNT(ul.duration_ms)
		FROM dashboard_rollup_build_hours h CROSS JOIN LATERAL (
			SELECT * FROM usage_logs source_rows
			WHERE source_rows.created_at >= h.bucket_start
				AND source_rows.created_at < h.bucket_start + INTERVAL '1 hour'
			OFFSET 0
		) ul
		GROUP BY 1,2,3,4,5,6`); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO usage_model_hourly_rollups
		SELECT h.bucket_start, ul.user_id, ul.api_key_id, ul.account_id, COALESCE(ul.group_id, 0),
		`+resolveModelDimensionExpressionWithAlias("requested", "ul")+`, `+resolveModelDimensionExpressionWithAlias("upstream", "ul")+`,
		COUNT(*), SUM(ul.input_tokens), SUM(ul.output_tokens), SUM(ul.cache_creation_tokens), SUM(ul.cache_read_tokens),
		SUM(ul.total_cost), SUM(ul.actual_cost), SUM(GREATEST(ul.actual_cost - ul.compensated_cost, 0)),
		SUM(COALESCE(ul.account_stats_cost, ul.total_cost) * COALESCE(ul.account_rate_multiplier, 1))
		FROM dashboard_rollup_build_hours h CROSS JOIN LATERAL (
			SELECT * FROM usage_logs source_rows
			WHERE source_rows.created_at >= h.bucket_start
				AND source_rows.created_at < h.bucket_start + INTERVAL '1 hour'
			OFFSET 0
		) ul
		GROUP BY 1,2,3,4,5,6,7`); err != nil {
		return false, err
	}
	// Delete only visible events for repaired hours or the still-raw tail.
	// Late commits remain visible to the next builder, regardless of event ID.
	if _, err := tx.ExecContext(ctx, `DELETE FROM usage_dashboard_rollup_changes WHERE bucket_start >= $1
		OR bucket_start IN (SELECT bucket_start FROM dashboard_rollup_build_hours)`, end); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE usage_dashboard_rollup_state SET ready = TRUE, model_ready = TRUE, closed_before = $1, updated_at = NOW() WHERE id = 1 AND enabled`, end); err != nil {
		return false, err
	}
	return true, nil
}
