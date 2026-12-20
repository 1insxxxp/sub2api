package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/lib/pq"
)

type dashboardRollupReadSnapshot struct {
	boundary   time.Time
	dirty      []string
	dirtyFrom  time.Time
	dirtyUntil time.Time
}

// PostgreSQL can choose a full scan when the date bound is an InitPlan result.
// Read concrete bounds first in the same snapshot as the subsequent statistics.
func loadDashboardRollupReadSnapshot(ctx context.Context, q sqlExecutor) (*dashboardRollupReadSnapshot, bool, error) {
	// TRUNCATE is not MVCC-safe. Keep its existing source-read lock across both
	// statements, including partitions, while ordinary usage writes stay unlocked.
	if _, err := q.ExecContext(ctx, `LOCK TABLE usage_logs IN ACCESS SHARE MODE`); err != nil {
		return nil, false, err
	}
	now := timezone.Now()
	limit := dashboardQueryArgs(0, timezone.StartOfDay(now), now.Add(-5*time.Minute), true)[3]
	snapshot := &dashboardRollupReadSnapshot{}
	var ready bool
	var dirty pq.StringArray
	var dirtyFrom, dirtyUntil sql.NullTime
	err := scanSingleRow(ctx, q, `SELECT enabled AND ready, LEAST(closed_before, $1::timestamptz),
		COALESCE(d.buckets, ARRAY[]::text[]), d.first_bucket, d.last_bucket + INTERVAL '1 hour'
		FROM usage_dashboard_rollup_state s
		LEFT JOIN LATERAL (
			SELECT array_agg(DISTINCT bucket_start::text) AS buckets,
				MIN(bucket_start) AS first_bucket, MAX(bucket_start) AS last_bucket
			FROM usage_dashboard_rollup_changes
			WHERE s.enabled AND s.ready AND bucket_start < LEAST(s.closed_before, $1::timestamptz)
		) d ON TRUE WHERE s.id = 1`, []any{limit}, &ready, &snapshot.boundary, &dirty, &dirtyFrom, &dirtyUntil)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil || !ready {
		return nil, false, err
	}
	snapshot.dirty = []string(dirty)
	snapshot.dirtyFrom, snapshot.dirtyUntil = dirtyFrom.Time, dirtyUntil.Time
	return snapshot, true, nil
}

func (r *usageLogRepository) withDashboardUsageSnapshot(ctx context.Context, load func(*usageLogRepository) (*UserDashboardStats, error)) (*UserDashboardStats, error) {
	return withDashboardUsageReadSnapshot(ctx, r, load)
}

func withDashboardUsageReadSnapshot[T any](ctx context.Context, r *usageLogRepository, load func(*usageLogRepository) (T, error)) (T, error) {
	var zero T
	read := func(q sqlExecutor) (T, error) {
		snapshot, ready, err := loadDashboardRollupReadSnapshot(ctx, q)
		if err != nil {
			return zero, err
		}
		reader := &usageLogRepository{client: r.client, sql: q, useDashboardRollups: ready,
			dashboardReadSnapshot: snapshot}
		return load(reader)
	}
	if tx, ok := r.sql.(*sql.Tx); ok {
		var isolation string
		if err := scanSingleRow(ctx, tx, `SHOW transaction_isolation`, nil, &isolation); err != nil {
			return zero, err
		}
		if isolation == "repeatable read" || isolation == "serializable" {
			return read(tx)
		}
		// An existing read-committed transaction cannot provide one stable bound.
		return load(&usageLogRepository{client: r.client, sql: r.sql})
	}
	beginner, ok := r.sql.(interface {
		BeginTx(context.Context, *sql.TxOptions) (*sql.Tx, error)
	})
	if !ok {
		return load(&usageLogRepository{client: r.client, sql: r.sql})
	}
	tx, err := beginner.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return zero, err
	}
	defer func() { _ = tx.Rollback() }()
	stats, err := read(tx)
	if err != nil {
		return zero, err
	}
	if err := tx.Commit(); err != nil {
		return zero, err
	}
	return stats, nil
}

func dashboardSnapshotQueryArgs(id int64, today, recent time.Time, projected bool, snapshot *dashboardRollupReadSnapshot) []any {
	args := dashboardQueryArgs(id, today, recent, projected)
	if projected && snapshot != nil {
		if boundary, ok := args[3].(time.Time); ok && snapshot.boundary.Before(boundary) {
			args[3] = snapshot.boundary
		}
		if len(snapshot.dirty) > 0 {
			args = append(args, pq.Array(snapshot.dirty), snapshot.dirtyFrom, snapshot.dirtyUntil)
		}
	}
	return args
}
