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
		r := NewConfiguredUsageLogRepository(nil, nil, cfg).(*usageLogRepository)
		require.Equal(t, test.want, r.useDashboardRollups)
	}
	require.False(t, NewConfiguredUsageLogRepository(nil, nil, nil).(*usageLogRepository).useDashboardRollups)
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
		boundary := args[3].(time.Time)
		require.False(t, boundary.After(today))
		require.False(t, boundary.After(recent))
		require.Equal(t, boundary, boundary.UTC().Truncate(time.Hour))
		require.Len(t, dashboardQueryArgs(1, today, recent, false), 3)
	}
}
