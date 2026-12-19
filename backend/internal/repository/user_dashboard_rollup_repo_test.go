package repository

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestUserDashboardRollupReadRequiresEnabledWorker(t *testing.T) {
	for _, test := range []struct{ aggregation, rollups, want bool }{
		{false, false, false}, {false, true, false}, {true, false, false}, {true, true, true},
	} {
		cfg := &config.Config{DashboardAgg: config.DashboardAggregationConfig{Enabled: test.aggregation, UserUsageRollupsEnabled: test.rollups}}
		r, ok := NewConfiguredUsageLogRepository(nil, nil, cfg).(*usageLogRepository)
		require.True(t, ok)
		require.Equal(t, test.want, r.useDashboardRollups)
	}
	r, ok := NewConfiguredUsageLogRepository(nil, nil, nil).(*usageLogRepository)
	require.True(t, ok)
	require.False(t, r.useDashboardRollups)
	require.NotContains(t, dashboardUsageSource("user_id", false), "rollup")
	require.Panics(t, func() { dashboardUsageSource("unsafe", true) })
}

func TestUserDashboardRollupBoundaryPreservesMidnightAndFractionalOffsets(t *testing.T) {
	for _, zone := range []string{"UTC", "Asia/Shanghai", "America/New_York", "Asia/Kathmandu"} {
		location, err := time.LoadLocation(zone)
		require.NoError(t, err)
		today := time.Date(2026, 11, 2, 0, 0, 0, 0, location)
		recent := today.Add(-3 * time.Minute)
		args := dashboardQueryArgs(1, today, recent, true)
		require.Len(t, args, 4)
		boundary, ok := args[3].(time.Time)
		require.True(t, ok)
		require.False(t, boundary.After(today))
		require.False(t, boundary.After(recent))
		require.Equal(t, boundary, boundary.UTC().Truncate(time.Hour))
		require.Len(t, dashboardQueryArgs(1, today, recent, false), 3)
	}
}

func TestDashboardRollupPreparedSourceUsesConcreteBoundary(t *testing.T) {
	boundary := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	snapshot := &dashboardRollupReadSnapshot{boundary: boundary}
	for _, scope := range []string{"user_id", "api_key_id"} {
		query := dashboardUsageSourceWithSnapshot(scope, true, snapshot)
		require.Contains(t, query, "ul.created_at >= $4::timestamptz")
		require.NotContains(t, query, "usage_dashboard_rollup_state")
		require.NotContains(t, query, "usage_dashboard_rollup_changes")
		require.NotContains(t, query, "FROM dirty")
	}
	args := dashboardSnapshotQueryArgs(1, boundary.Add(24*time.Hour), boundary.Add(25*time.Hour), true, snapshot)
	require.Len(t, args, 4)
	require.Equal(t, boundary, args[3])
	snapshot.dirty = []string{boundary.Add(-time.Hour).Format(time.RFC3339)}
	snapshot.dirtyFrom, snapshot.dirtyUntil = boundary.Add(-time.Hour), boundary
	query := dashboardUsageSourceWithSnapshot("user_id", true, snapshot)
	require.Contains(t, query, "unnest($5::timestamptz[])")
	require.Contains(t, query, "FROM dirty")
	require.Contains(t, query, "ul.created_at >= $6::timestamptz AND ul.created_at < $7::timestamptz")
	args = dashboardSnapshotQueryArgs(1, boundary.Add(24*time.Hour), boundary.Add(25*time.Hour), true, snapshot)
	require.Len(t, args, 7)
	require.Equal(t, snapshot.dirtyFrom, args[5])
	require.Equal(t, snapshot.dirtyUntil, args[6])
	require.Equal(t, dashboardUsageSource("user_id", false), dashboardUsageSourceWithSnapshot("user_id", false, snapshot))
}
