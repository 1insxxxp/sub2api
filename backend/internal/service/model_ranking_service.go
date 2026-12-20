package service

import (
	"context"
	"errors"
	"math"
	"sort"
	"strings"
	"time"
)

// ModelRankingRange is the supported time window for the user model ranking.
type ModelRankingRange string

const (
	ModelRankingRange24h ModelRankingRange = "24h"
	ModelRankingRange7d  ModelRankingRange = "7d"
	ModelRankingRange30d ModelRankingRange = "30d"
)

var ErrInvalidModelRankingRange = errors.New("invalid model ranking range")

func ParseModelRankingRange(value string) (ModelRankingRange, error) {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", string(ModelRankingRange7d):
		return ModelRankingRange7d, nil
	case string(ModelRankingRange24h):
		return ModelRankingRange24h, nil
	case string(ModelRankingRange30d):
		return ModelRankingRange30d, nil
	default:
		return "", ErrInvalidModelRankingRange
	}
}

func (r ModelRankingRange) Duration() time.Duration {
	switch r {
	case ModelRankingRange24h:
		return 24 * time.Hour
	case ModelRankingRange30d:
		return 30 * 24 * time.Hour
	default:
		return 7 * 24 * time.Hour
	}
}

// ModelRankingUsage is the internal aggregation returned by the repository.
// Requests is intentionally kept internal and is removed by BuildModelRanking.
type ModelRankingUsage struct {
	Model     string
	GroupID   int64
	GroupName string
	Requests  int64
}

// ModelRankingItem is the privacy-safe user-facing ranking projection.
type ModelRankingItem struct {
	Rank      int    `json:"rank"`
	Model     string `json:"model"`
	GroupID   int64  `json:"group_id"`
	GroupName string `json:"group_name"`
	HeatLevel int    `json:"heat_level"`
	HeatRatio int    `json:"heat_ratio"`
}

// ModelRankingUsageRepository is implemented by the SQL usage repository.
// It remains separate from UsageLogRepository so existing lightweight test
// doubles do not need to grow for this read-only feature.
type ModelRankingUsageRepository interface {
	GetModelRankingUsage(ctx context.Context, userID int64, startTime, endTime time.Time, groupIDs []int64) ([]ModelRankingUsage, error)
}

func modelRankingHeatRatio(requests, maxRequests int64) int {
	if requests <= 0 || maxRequests <= 0 {
		return 8
	}
	ratio := int(math.Round(math.Log1p(float64(requests)) / math.Log1p(float64(maxRequests)) * 100))
	if ratio < 8 {
		return 8
	}
	if ratio > 100 {
		return 100
	}
	return ratio
}

// BuildModelRanking sorts usage and applies a privacy-safe, logarithmically scaled
// recommendation projection. Raw request counts still determine the ranking, while
// the logarithmic scale keeps models with meaningful usage from collapsing into a
// nearly empty bar when one model is much more popular than the rest.
func BuildModelRanking(items []ModelRankingUsage) []ModelRankingItem {
	if len(items) == 0 {
		return []ModelRankingItem{}
	}
	ordered := append([]ModelRankingUsage(nil), items...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Requests != ordered[j].Requests {
			return ordered[i].Requests > ordered[j].Requests
		}
		if ordered[i].GroupID != ordered[j].GroupID {
			return ordered[i].GroupID < ordered[j].GroupID
		}
		return ordered[i].Model < ordered[j].Model
	})

	maxRequests := ordered[0].Requests
	result := make([]ModelRankingItem, 0, len(ordered))
	for index, item := range ordered {
		ratio := modelRankingHeatRatio(item.Requests, maxRequests)
		level := 1
		switch {
		case ratio >= 80:
			level = 5
		case ratio >= 60:
			level = 4
		case ratio >= 40:
			level = 3
		case ratio >= 20:
			level = 2
		}
		result = append(result, ModelRankingItem{
			Rank:      index + 1,
			Model:     item.Model,
			GroupID:   item.GroupID,
			GroupName: item.GroupName,
			HeatLevel: level,
			HeatRatio: ratio,
		})
	}
	return result
}

func (s *UsageService) GetModelRanking(ctx context.Context, userID int64, rankingRange ModelRankingRange, now time.Time, groupIDs []int64) ([]ModelRankingItem, error) {
	parsed, err := ParseModelRankingRange(string(rankingRange))
	if err != nil {
		return nil, err
	}
	repo, ok := s.usageRepo.(ModelRankingUsageRepository)
	if !ok {
		return nil, errors.New("model ranking repository is not available")
	}
	items, err := repo.GetModelRankingUsage(ctx, userID, now.Add(-parsed.Duration()), now, groupIDs)
	if err != nil {
		return nil, err
	}
	return BuildModelRanking(items), nil
}
