package service

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

type UserDashboardRollupRepository interface {
	SyncUserDashboardRollups(context.Context, time.Time) error
}

func (s *DashboardAggregationService) runUserDashboardRollups() {
	if s == nil || !s.cfg.Enabled || !s.cfg.UserUsageRollupsEnabled {
		return
	}
	repo, ok := s.repo.(UserDashboardRollupRepository)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := repo.SyncUserDashboardRollups(ctx, time.Now().UTC().Truncate(time.Hour)); err != nil {
		logger.LegacyPrintf("service.dashboard_aggregation", "[DashboardAggregation] 用户历史汇总失败，保留明细回读: %v", err)
	}
}
