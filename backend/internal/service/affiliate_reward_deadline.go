package service

import (
	"context"
	"errors"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// DefaultAffiliateRewardsExpiresAt is January 1, 2027 at midnight in Beijing.
const DefaultAffiliateRewardsExpiresAt = "2026-12-31T16:00:00Z"

var ErrAffiliateRewardExpired = infraerrors.BadRequest("AFFILIATE_REWARD_EXPIRED", "邀请阶梯奖励活动已结束")

func parseAffiliateRewardsExpiresAt(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	deadline, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return nil, infraerrors.BadRequest("INVALID_AFFILIATE_REWARDS_DEADLINE", "邀请阶梯奖励截止时间无效，请填写包含时区的日期时间")
	}
	return &deadline, nil
}

func (s *SettingService) GetAffiliateRewardsExpiresAt(ctx context.Context) (*time.Time, error) {
	raw, err := s.settingRepo.GetValue(ctx, SettingKeyAffiliateRewardsExpiresAt)
	if errors.Is(err, ErrSettingNotFound) {
		return parseAffiliateRewardsExpiresAt(DefaultAffiliateRewardsExpiresAt)
	}
	if err != nil {
		return nil, err
	}
	return parseAffiliateRewardsExpiresAt(raw)
}

func (s *AffiliateService) affiliateRewardsDeadline(ctx context.Context) (*time.Time, error) {
	if s == nil || s.settingService == nil {
		return nil, nil
	}
	return s.settingService.GetAffiliateRewardsExpiresAt(ctx)
}
