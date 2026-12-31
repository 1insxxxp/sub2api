package service

import (
	"context"
	"errors"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// ModelRankingRange is the supported time window for the user model ranking.
type ModelRankingRange string

type ModelRankingFamily string

const (
	ModelRankingRange24h ModelRankingRange = "24h"
	ModelRankingRange7d  ModelRankingRange = "7d"
	ModelRankingRange30d ModelRankingRange = "30d"

	ModelRankingFamilyGemini ModelRankingFamily = "gemini"
	ModelRankingFamilyClaude ModelRankingFamily = "claude"
	ModelRankingLimit                           = 20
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
	Tokens    int64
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
	GetModelRankingUsage(ctx context.Context, startTime, endTime time.Time, groupIDs []int64) ([]ModelRankingUsage, error)
}

type WeightedModelRankingUsageRepository interface {
	GetWeightedModelRankingUsage(ctx context.Context, startTime, endTime time.Time, groupIDs []int64, family ModelRankingFamily, modelWeights map[string]float64) ([]ModelRankingUsage, error)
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

type weightedModelRankingAggregate struct {
	model      string
	requests   int64
	tokens     int64
	score      float64
	groupID    int64
	groupName  string
	groupScore float64
}

// BuildWeightedModelRanking remains compatible with callers that provide one
// multiplier for every model. New ranking requests should use
// BuildWeightedModelRankingWithModelWeights so each model can have its own value.
func BuildWeightedModelRanking(items []ModelRankingUsage, family ModelRankingFamily, tokenWeight float64) []ModelRankingItem {
	weights := make(map[string]float64, len(items))
	for _, item := range items {
		model := strings.ToLower(strings.TrimSpace(item.Model))
		if model != "" {
			weights[model] = tokenWeight
		}
	}
	return BuildWeightedModelRankingWithModelWeights(items, family, weights)
}

func BuildWeightedModelRankingWithModelWeights(items []ModelRankingUsage, family ModelRankingFamily, modelWeights map[string]float64) []ModelRankingItem {
	if family != ModelRankingFamilyGemini && family != ModelRankingFamilyClaude {
		return []ModelRankingItem{}
	}
	aggregates := make(map[string]*weightedModelRankingAggregate)
	for _, item := range items {
		model := strings.TrimSpace(item.Model)
		if model == "" || !modelMatchesRankingFamily(model, family) {
			continue
		}
		key := strings.ToLower(model)
		entry := aggregates[key]
		if entry == nil {
			entry = &weightedModelRankingAggregate{model: model}
			aggregates[key] = entry
		} else if model < entry.model {
			entry.model = model
		}
		requests := item.Requests
		if requests < 0 {
			requests = 0
		}
		tokens := item.Tokens
		if tokens < 0 {
			tokens = 0
		}
		entry.requests += requests
		entry.tokens += tokens
		groupScore := float64(requests) + float64(tokens)/1000*modelRankingModelWeight(model, modelWeights)
		if entry.groupID == 0 || groupScore > entry.groupScore || groupScore == entry.groupScore && item.GroupID < entry.groupID {
			entry.groupID = item.GroupID
			entry.groupName = item.GroupName
			entry.groupScore = groupScore
		}
	}

	ordered := make([]weightedModelRankingAggregate, 0, len(aggregates))
	for _, item := range aggregates {
		item.score = float64(item.requests) + float64(item.tokens)/1000*modelRankingModelWeight(item.model, modelWeights)
		if item.score > 0 {
			ordered = append(ordered, *item)
		}
	}
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].score != ordered[j].score {
			return ordered[i].score > ordered[j].score
		}
		return strings.ToLower(ordered[i].model) < strings.ToLower(ordered[j].model)
	})
	if len(ordered) > ModelRankingLimit {
		ordered = ordered[:ModelRankingLimit]
	}
	maxScore := 0.0
	if len(ordered) > 0 {
		maxScore = ordered[0].score
	}
	result := make([]ModelRankingItem, 0, len(ordered))
	for index, item := range ordered {
		ratio := modelRankingHeatRatioScore(item.score, maxScore)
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
			Rank: index + 1, Model: item.model, GroupID: item.groupID, GroupName: item.groupName,
			HeatLevel: level, HeatRatio: ratio,
		})
	}
	return result
}

func modelRankingModelWeight(model string, modelWeights map[string]float64) float64 {
	if weight, ok := modelWeights[strings.ToLower(strings.TrimSpace(model))]; ok && weight >= 0 && !math.IsNaN(weight) && !math.IsInf(weight, 0) {
		return weight
	}
	return 1
}

func modelMatchesRankingFamily(model string, family ModelRankingFamily) bool {
	name := strings.ToLower(strings.TrimSpace(model))
	switch family {
	case ModelRankingFamilyGemini:
		return strings.Contains(name, "gemini")
	case ModelRankingFamilyClaude:
		return strings.Contains(name, "claude")
	default:
		return false
	}
}

func modelRankingHeatRatioScore(score, maxScore float64) int {
	if score <= 0 || maxScore <= 0 {
		return 8
	}
	ratio := int(math.Round(math.Log1p(score) / math.Log1p(maxScore) * 100))
	return min(max(ratio, 8), 100)
}

// modelRankingCache limits repeated global aggregations for the same authorized group scope.
// A cached value is never shared between different group sets or time ranges.
type modelRankingCache struct {
	mu           sync.Mutex
	entries      map[string]modelRankingCacheEntry
	refreshing   map[string]bool
	refreshCount int
	flight       singleflight.Group
}

type modelRankingCacheEntry struct {
	items      []ModelRankingItem
	expiresAt  time.Time
	retryAfter time.Time
}

func modelRankingCacheKey(r ModelRankingRange, groupIDs []int64) string {
	ids := append([]int64(nil), groupIDs...)
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	var key strings.Builder
	_, _ = key.WriteString(string(r))
	for _, id := range ids {
		_ = key.WriteByte(',')
		_, _ = key.WriteString(strconv.FormatInt(id, 10))
	}
	return key.String()
}

func (c *modelRankingCache) get(key string) ([]ModelRankingItem, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok || !time.Now().Before(entry.expiresAt) {
		return nil, false
	}
	return append([]ModelRankingItem{}, entry.items...), true
}

// getStale returns the last successful result for a bounded period after expiry.
func (c *modelRankingCache) getStale(key string) ([]ModelRankingItem, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok || !time.Now().Before(entry.expiresAt.Add(10*time.Minute)) {
		return nil, false
	}
	return append([]ModelRankingItem{}, entry.items...), true
}

// tryRefresh bounds concurrent background scans and deduplicates each scope.
func (c *modelRankingCache) tryRefresh(key string, load func()) {
	c.mu.Lock()
	if c.refreshing == nil {
		c.refreshing = make(map[string]bool)
	}
	entry, exists := c.entries[key]
	if !exists || time.Now().Before(entry.retryAfter) || c.refreshing[key] || c.refreshCount >= 2 {
		c.mu.Unlock()
		return
	}
	entry.retryAfter = time.Now().Add(30 * time.Second)
	c.entries[key] = entry
	c.refreshing[key] = true
	c.refreshCount++
	c.mu.Unlock()
	go func() {
		defer func() {
			c.mu.Lock()
			delete(c.refreshing, key)
			c.refreshCount--
			c.mu.Unlock()
		}()
		load()
	}()
}

func (c *modelRankingCache) set(key string, items []ModelRankingItem) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = make(map[string]modelRankingCacheEntry)
	}
	if _, exists := c.entries[key]; !exists && len(c.entries) >= 128 {
		for k, entry := range c.entries {
			if !time.Now().Before(entry.expiresAt.Add(10 * time.Minute)) {
				delete(c.entries, k)
			}
		}
		if len(c.entries) >= 128 {
			return
		}
	}
	c.entries[key] = modelRankingCacheEntry{items: append([]ModelRankingItem{}, items...), expiresAt: time.Now().Add(time.Minute)}
}

func (s *UsageService) GetModelRanking(ctx context.Context, rankingRange ModelRankingRange, now time.Time, groupIDs []int64) ([]ModelRankingItem, error) {
	parsed, err := ParseModelRankingRange(string(rankingRange))
	if err != nil {
		return nil, err
	}
	if len(groupIDs) == 0 {
		return []ModelRankingItem{}, nil
	}
	repo, ok := s.usageRepo.(ModelRankingUsageRepository)
	if !ok {
		return nil, errors.New("model ranking repository is not available")
	}
	key := modelRankingCacheKey(parsed, groupIDs)
	if items, ok := s.modelRankingCache.get(key); ok {
		return items, nil
	}
	if items, ok := s.modelRankingCache.getStale(key); ok {
		ids := append([]int64(nil), groupIDs...)
		s.modelRankingCache.tryRefresh(key, func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			_, _, _ = s.modelRankingCache.flight.Do(key, func() (any, error) {
				if fresh, ok := s.modelRankingCache.get(key); ok {
					return fresh, nil
				}
				end := time.Now().UTC()
				usage, err := repo.GetModelRankingUsage(ctx, end.Add(-parsed.Duration()), end, ids)
				if err != nil {
					return nil, err
				}
				result := BuildModelRanking(usage)
				s.modelRankingCache.set(key, result)
				return result, nil
			})
		})
		return items, nil
	}
	value, err, _ := s.modelRankingCache.flight.Do(key, func() (any, error) {
		if items, ok := s.modelRankingCache.get(key); ok {
			return items, nil
		}
		items, err := repo.GetModelRankingUsage(ctx, now.Add(-parsed.Duration()), now, groupIDs)
		if err != nil {
			return nil, err
		}
		result := BuildModelRanking(items)
		s.modelRankingCache.set(key, result)
		return result, nil
	})
	if err != nil {
		return nil, err
	}
	items, ok := value.([]ModelRankingItem)
	if !ok {
		return nil, errors.New("unexpected model ranking cache result")
	}
	return append([]ModelRankingItem{}, items...), nil
}

func (s *UsageService) GetModelRankingByFamily(ctx context.Context, rankingRange ModelRankingRange, now time.Time, groupIDs []int64, family ModelRankingFamily, modelWeights map[string]float64) ([]ModelRankingItem, error) {
	parsed, err := ParseModelRankingRange(string(rankingRange))
	if err != nil {
		return nil, err
	}
	if family != ModelRankingFamilyGemini && family != ModelRankingFamilyClaude {
		return nil, ErrInvalidModelRankingRange
	}
	if len(groupIDs) == 0 {
		return []ModelRankingItem{}, nil
	}
	repo, ok := s.usageRepo.(WeightedModelRankingUsageRepository)
	if !ok {
		return nil, errors.New("weighted model ranking repository is not available")
	}
	key := modelRankingCacheKey(parsed, groupIDs) + "|" + string(family) + "|" + modelRankingWeightsKey(modelWeights)
	load := func(ctx context.Context) ([]ModelRankingItem, error) {
		usage, err := repo.GetWeightedModelRankingUsage(ctx, now.Add(-parsed.Duration()), now, groupIDs, family, modelWeights)
		if err != nil {
			return nil, err
		}
		return BuildWeightedModelRankingWithModelWeights(usage, family, modelWeights), nil
	}
	if items, ok := s.modelRankingCache.get(key); ok {
		return items, nil
	}
	if items, ok := s.modelRankingCache.getStale(key); ok {
		ids := append([]int64(nil), groupIDs...)
		s.modelRankingCache.tryRefresh(key, func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			_, _, _ = s.modelRankingCache.flight.Do(key, func() (any, error) {
				if fresh, ok := s.modelRankingCache.get(key); ok {
					return fresh, nil
				}
				usage, err := repo.GetWeightedModelRankingUsage(ctx, time.Now().Add(-parsed.Duration()), time.Now(), ids, family, modelWeights)
				if err != nil {
					return nil, err
				}
				result := BuildWeightedModelRankingWithModelWeights(usage, family, modelWeights)
				s.modelRankingCache.set(key, result)
				return result, nil
			})
		})
		return items, nil
	}
	value, err, _ := s.modelRankingCache.flight.Do(key, func() (any, error) {
		if items, ok := s.modelRankingCache.get(key); ok {
			return items, nil
		}
		items, err := load(ctx)
		if err != nil {
			return nil, err
		}
		s.modelRankingCache.set(key, items)
		return items, nil
	})
	if err != nil {
		return nil, err
	}
	items, ok := value.([]ModelRankingItem)
	if !ok {
		return nil, errors.New("unexpected model ranking cache result")
	}
	return append([]ModelRankingItem{}, items...), nil
}

func modelRankingWeightsKey(weights map[string]float64) string {
	if len(weights) == 0 {
		return "default"
	}
	keys := make([]string, 0, len(weights))
	for key := range weights {
		keys = append(keys, strings.ToLower(strings.TrimSpace(key)))
	}
	sort.Strings(keys)
	var builder strings.Builder
	for _, key := range keys {
		_, _ = builder.WriteString(key)
		_ = builder.WriteByte('=')
		_, _ = builder.WriteString(strconv.FormatFloat(modelRankingModelWeight(key, weights), 'f', -1, 64))
		_ = builder.WriteByte(';')
	}
	return builder.String()
}
