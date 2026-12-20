package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func NewConfiguredUsageLogRepository(client *dbent.Client, db *sql.DB, cfg *config.Config) service.UsageLogRepository {
	r := newUsageLogRepositoryWithSQL(client, db)
	r.useDashboardRollups = cfg != nil && cfg.DashboardAgg.Enabled && cfg.DashboardAgg.UserUsageRollupsEnabled
	return r
}

// SyncUserDashboardRollups publishes complete UTC hours. The capture activation
// transaction and the repeatable-read builder are deliberately separate.
func (r *dashboardAggregationRepository) SyncUserDashboardRollups(ctx context.Context, cutoff time.Time) error {
	db, ok := r.sql.(*sql.DB)
	if !ok {
		return errors.New("dashboard rollups require a PostgreSQL database connection")
	}
	activation, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = activation.Rollback() }()
	if _, err = activation.ExecContext(ctx, `SET LOCAL lock_timeout = '100ms'; SELECT enable_dashboard_usage_rollups()`); err != nil {
		return fmt.Errorf("activate dashboard rollups: %w", err)
	}
	if err = activation.Commit(); err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, `SET LOCAL max_parallel_workers_per_gather = 0; SET LOCAL lock_timeout = '100ms'; SET LOCAL statement_timeout = '30s'; SET LOCAL work_mem = '16MB'`); err != nil {
		return err
	}
	if _, err = syncDashboardUsageRollupBatch(ctx, tx, cutoff); err != nil {
		return err
	}
	return tx.Commit()
}

// The caller owns a repeatable-read transaction. Source rows, captured changes,
// replacement aggregates and the published boundary share one atomic snapshot.
//
//nolint:unused // Used by integration tests for the original full-rollup implementation.
func syncDashboardUsageRollups(ctx context.Context, tx sqlExecutor, cutoff time.Time) (bool, error) {
	cutoff = cutoff.UTC().Truncate(time.Hour)
	var acquired bool
	if err := scanSingleRow(ctx, tx, `SELECT pg_try_advisory_xact_lock(hashtext('usage_dashboard_hourly_rollups:build'))`, nil, &acquired); err != nil || !acquired {
		return false, err
	}
	var enabled, ready bool
	var closedBefore time.Time
	if err := scanSingleRow(ctx, tx, `SELECT enabled, ready, closed_before FROM usage_dashboard_rollup_state WHERE id = 1`, nil, &enabled, &ready, &closedBefore); err != nil {
		return false, err
	}
	if !enabled {
		return false, nil
	}
	if ready && cutoff.Before(closedBefore) {
		return false, errors.New("dashboard rollup boundary cannot move backwards")
	}
	if _, err := tx.ExecContext(ctx, `CREATE TEMP TABLE IF NOT EXISTS dashboard_rollup_build_hours (
		bucket_start TIMESTAMPTZ PRIMARY KEY
	) ON COMMIT DROP; TRUNCATE dashboard_rollup_build_hours`); err != nil {
		return false, err
	}
	var hours int64
	if ready {
		result, err := tx.ExecContext(ctx, `INSERT INTO dashboard_rollup_build_hours
		SELECT DISTINCT bucket_start FROM usage_dashboard_rollup_changes WHERE bucket_start < $1
		UNION SELECT DISTINCT date_bin(INTERVAL '1 hour', created_at, TIMESTAMPTZ 'epoch')
		FROM usage_logs WHERE created_at < $1 AND created_at >= $2`, cutoff, closedBefore)
		if err != nil {
			return false, err
		}
		hours, err = result.RowsAffected()
		if err != nil {
			return false, err
		}
		if hours > 0 {
			if _, err := tx.ExecContext(ctx, `ANALYZE dashboard_rollup_build_hours`); err != nil {
				return false, err
			}
		}
	}
	deleteSQL := `DELETE FROM usage_dashboard_hourly_rollups`
	if ready {
		deleteSQL += ` WHERE bucket_start IN (SELECT bucket_start FROM dashboard_rollup_build_hours)`
	}
	if !ready || hours > 0 {
		if _, err := tx.ExecContext(ctx, deleteSQL); err != nil {
			return false, err
		}
	}
	source := `FROM usage_logs ul`
	if ready {
		source += ` JOIN dashboard_rollup_build_hours h ON ul.created_at >= h.bucket_start
			AND ul.created_at < h.bucket_start + INTERVAL '1 hour'`
	}
	if !ready || hours > 0 {
		if _, err := tx.ExecContext(ctx, `INSERT INTO usage_dashboard_hourly_rollups
		SELECT date_bin(INTERVAL '1 hour', ul.created_at, TIMESTAMPTZ 'epoch'),
			ul.user_id, ul.api_key_id, ul.account_id, COALESCE(ul.group_id, 0), ul.actual_cost > 0,
			COUNT(*), SUM(ul.input_tokens), SUM(ul.output_tokens),
			SUM(ul.cache_creation_tokens), SUM(ul.cache_read_tokens),
			SUM(ul.total_cost), SUM(ul.actual_cost), SUM(GREATEST(ul.actual_cost - ul.compensated_cost, 0)),
			COALESCE(SUM(ul.duration_ms), 0), COUNT(ul.duration_ms)
		`+source+` WHERE ul.created_at < $1 GROUP BY 1, 2, 3, 4, 5, 6`, cutoff); err != nil {
			return false, err
		}
	}
	// Never use MAX(id) as an event watermark. A smaller ID can belong to a
	// transaction that commits after this snapshot and must remain unconsumed.
	if _, err := tx.ExecContext(ctx, `DELETE FROM usage_dashboard_rollup_changes`); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE usage_dashboard_rollup_state
		SET ready = TRUE, closed_before = $1, updated_at = NOW() WHERE id = 1 AND enabled`, cutoff); err != nil {
		return false, err
	}
	return true, nil
}

// dashboardProjectedUsageSource returns additive measures. $1 is the user/key,
// and $4 is the latest whole UTC hour strictly before today's/recent window.
// Dirty historical hours are reread until the builder repairs them. Current
// source writes never wait for publication of the singleton state row.
func dashboardUsageMeasures() string {
	return `ul.created_at, ul.user_id, ul.api_key_id, ul.account_id, ul.group_id,
		1::bigint AS requests, ul.input_tokens::bigint, ul.output_tokens::bigint,
		ul.cache_creation_tokens::bigint, ul.cache_read_tokens::bigint,
		ul.total_cost, ul.actual_cost, GREATEST(ul.actual_cost - ul.compensated_cost, 0) AS net_actual_cost,
		COALESCE(ul.duration_ms, 0)::bigint AS duration_sum,
		CASE WHEN ul.duration_ms IS NULL THEN 0 ELSE 1 END::bigint AS duration_count`
}

func dashboardUsageSource(scope string, projected bool) string {
	return dashboardUsageSourceWithSnapshot(scope, projected, nil)
}

func dashboardUsageSourceWithSnapshot(scope string, projected bool, snapshot *dashboardRollupReadSnapshot) string {
	if scope != "user_id" && scope != "api_key_id" {
		panic("unsupported dashboard scope")
	}
	columns := dashboardUsageMeasures()
	if !projected {
		return `SELECT ` + columns + ` FROM usage_logs ul WHERE ul.` + scope + ` = $1`
	}
	boundary := "(SELECT boundary FROM cutoff)"
	dirty := true
	prefix := `WITH cutoff AS MATERIALIZED (
		SELECT COALESCE((SELECT LEAST(closed_before, $4::timestamptz)
			FROM usage_dashboard_rollup_state WHERE id = 1 AND enabled AND ready),
			'-infinity'::timestamptz) AS boundary
	), dirty AS MATERIALIZED (
		SELECT DISTINCT bucket_start FROM usage_dashboard_rollup_changes
		WHERE bucket_start < (SELECT boundary FROM cutoff)
	) `
	if snapshot != nil {
		boundary = "$4::timestamptz"
		dirty = len(snapshot.dirty) > 0
		prefix = ""
		if dirty {
			prefix = `WITH dirty AS MATERIALIZED (
				SELECT bucket_start FROM unnest($5::timestamptz[]) AS d(bucket_start)
				WHERE bucket_start < $4::timestamptz
			) `
		}
	}
	query := prefix + `SELECT ul.bucket_start AS created_at, ul.user_id, ul.api_key_id, ul.account_id,
		NULLIF(ul.group_id, 0) AS group_id, ul.requests,
		ul.input_tokens, ul.output_tokens, ul.cache_creation_tokens, ul.cache_read_tokens,
		ul.total_cost, ul.actual_cost, ul.net_actual_cost, ul.duration_sum, ul.duration_count
	FROM usage_dashboard_hourly_rollups ul
	WHERE ul.` + scope + ` = $1 AND ul.bucket_start < ` + boundary
	if dirty {
		query += ` AND NOT EXISTS (SELECT 1 FROM dirty d WHERE d.bucket_start = ul.bucket_start)`
	}
	query += `
	UNION ALL SELECT ` + columns + ` FROM usage_logs ul
	WHERE ul.` + scope + ` = $1 AND ul.created_at >= ` + boundary
	if dirty {
		query += `
	UNION ALL SELECT ` + columns + ` FROM dirty d JOIN usage_logs ul
		ON ul.created_at >= d.bucket_start AND ul.created_at < d.bucket_start + INTERVAL '1 hour'
	WHERE ul.` + scope + ` = $1`
		if snapshot != nil {
			query += ` AND ul.created_at >= $6::timestamptz AND ul.created_at < $7::timestamptz`
		}
	}
	return query
}

func dashboardQueryArgs(id int64, today, recent time.Time, projected bool) []any {
	args := []any{id, today, recent}
	if projected {
		boundary := today.UTC().Truncate(time.Hour)
		if recent.Before(boundary) {
			boundary = recent.UTC().Truncate(time.Hour)
		}
		args = append(args, boundary)
	}
	return args
}

type dashboardUsageSQLParts struct {
	userSourceCTE, keySourceCTE, table                                string
	requests, durationColumn, durationCount, durationAverage, netCost string
}

func dashboardUsageQueryParts(scope string, projected bool, snapshot *dashboardRollupReadSnapshot) dashboardUsageSQLParts {
	parts := dashboardUsageSQLParts{
		table: "usage_logs", requests: "COUNT(*)", durationColumn: "duration_ms",
		durationCount: "COUNT(ul.duration_ms)", durationAverage: "COALESCE(AVG(ul.duration_ms), 0)",
		netCost: "GREATEST(ul.actual_cost - ul.compensated_cost, 0)",
	}
	if projected {
		source := `dashboard_usage AS (` + dashboardUsageSourceWithSnapshot(scope, true, snapshot) + `)`
		parts.userSourceCTE, parts.keySourceCTE = source+`, `, `WITH `+source
		parts.table, parts.requests = "dashboard_usage", "SUM(ul.requests)"
		parts.durationColumn, parts.durationCount = "duration_sum", "SUM(ul.duration_count)"
		parts.durationAverage = "COALESCE(SUM(ul.duration_sum)::numeric / NULLIF(SUM(ul.duration_count), 0), 0)"
		parts.netCost = "ul.net_actual_cost"
	}
	return parts
}
