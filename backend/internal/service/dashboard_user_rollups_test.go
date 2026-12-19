package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type userDashboardRollupStub struct {
	DashboardAggregationRepository
	calls  int
	cutoff time.Time
}

func (r *userDashboardRollupStub) SyncUserDashboardRollups(ctx context.Context, cutoff time.Time) error {
	r.calls++
	r.cutoff = cutoff
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) > 2*time.Minute {
		panic("background dashboard build must have a bounded lifetime")
	}
	return nil
}

func TestUserDashboardRollupsRequireExplicitEnablement(t *testing.T) {
	for _, test := range []struct {
		enabled, rollups bool
		calls            int
	}{
		{false, false, 0}, {false, true, 0}, {true, false, 0}, {true, true, 1},
	} {
		repo := &userDashboardRollupStub{}
		cfg := &config.Config{DashboardAgg: config.DashboardAggregationConfig{Enabled: test.enabled, UserUsageRollupsEnabled: test.rollups}}
		svc := NewDashboardAggregationService(repo, nil, cfg)
		svc.runUserDashboardRollups()
		require.Equal(t, test.calls, repo.calls)
		if test.calls > 0 {
			require.Equal(t, repo.cutoff, repo.cutoff.UTC().Truncate(time.Hour))
		}
	}
}
