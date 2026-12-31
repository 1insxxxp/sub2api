package service

import (
	"context"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBuildModelRankingCalculatesPrivacySafeHeat(t *testing.T) {
	items := []ModelRankingUsage{
		{Model: "gpt-5", GroupID: 2, GroupName: "旗舰", Requests: 10},
		{Model: "claude-opus", GroupID: 3, GroupName: "Claude", Requests: 5},
		{Model: "gemini", GroupID: 2, GroupName: "旗舰", Requests: 1},
	}

	got := BuildModelRanking(items)

	require.Equal(t, []ModelRankingItem{
		{Rank: 1, Model: "gpt-5", GroupID: 2, GroupName: "旗舰", HeatLevel: 5, HeatRatio: 100},
		{Rank: 2, Model: "claude-opus", GroupID: 3, GroupName: "Claude", HeatLevel: 4, HeatRatio: 75},
		{Rank: 3, Model: "gemini", GroupID: 2, GroupName: "旗舰", HeatLevel: 2, HeatRatio: 29},
	}, got)
}

func TestBuildWeightedModelRankingFiltersAndCombinesRequestsWithTokens(t *testing.T) {
	got := BuildWeightedModelRanking([]ModelRankingUsage{
		{Model: "gemini-pro", GroupID: 2, GroupName: "Gemini A", Requests: 10, Tokens: 1000},
		{Model: "gemini-pro", GroupID: 3, GroupName: "Gemini B", Requests: 5, Tokens: 5000},
		{Model: "claude-sonnet", GroupID: 4, GroupName: "Claude", Requests: 100, Tokens: 1},
	}, ModelRankingFamilyGemini, 2)
	require.Len(t, got, 1)
	require.Equal(t, "gemini-pro", got[0].Model)
	require.Equal(t, 1, got[0].Rank)
	require.Equal(t, int64(3), int64(got[0].GroupID))
}

func TestBuildWeightedModelRankingAggregatesClaudeAcrossGroups(t *testing.T) {
	items := []ModelRankingUsage{
		{Model: "claude-opus", GroupID: 3, Requests: 10, Tokens: 1000},
		{Model: "claude-opus", GroupID: 8, Requests: 2, Tokens: 5000},
		{Model: "claude-sonnet", GroupID: 3, Requests: 10, Tokens: 3000},
		{Model: "gemini-3-pro", GroupID: 4, Requests: 1000, Tokens: 1000000},
	}

	got := BuildWeightedModelRankingWithModelWeights(items, ModelRankingFamilyClaude, nil)
	require.Len(t, got, 2)
	require.Equal(t, "claude-opus", got[0].Model)
	require.Equal(t, int64(3), got[0].GroupID)
	require.Equal(t, "claude-sonnet", got[1].Model)
}

func TestBuildWeightedModelRankingReturnsAtMostTwentyModels(t *testing.T) {
	items := make([]ModelRankingUsage, 25)
	for i := range items {
		items[i] = ModelRankingUsage{Model: "gemini-" + strconv.Itoa(i), GroupID: 1, Requests: int64(i + 1)}
	}

	got := BuildWeightedModelRankingWithModelWeights(items, ModelRankingFamilyGemini, nil)
	require.Len(t, got, 20)
	require.Equal(t, "gemini-24", got[0].Model)
	require.Equal(t, "gemini-5", got[19].Model)
	require.Equal(t, 20, got[19].Rank)
}

func TestParseModelRankingRange(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  ModelRankingRange
	}{
		{"", ModelRankingRange7d},
		{"24h", ModelRankingRange24h},
		{"7d", ModelRankingRange7d},
		{"30d", ModelRankingRange30d},
	} {
		got, err := ParseModelRankingRange(tc.value)
		require.NoError(t, err)
		require.Equal(t, tc.want, got)
	}
	_, err := ParseModelRankingRange("90d")
	require.Error(t, err)
}

func TestBuildModelRankingSortsTiesByGroupAndModel(t *testing.T) {
	got := BuildModelRanking([]ModelRankingUsage{
		{Model: "zeta", GroupID: 2, GroupName: "A", Requests: 4},
		{Model: "alpha", GroupID: 2, GroupName: "A", Requests: 4},
		{Model: "beta", GroupID: 1, GroupName: "B", Requests: 4},
	})
	require.Equal(t, []string{"beta", "alpha", "zeta"}, []string{got[0].Model, got[1].Model, got[2].Model})
	require.Equal(t, []int{1, 2, 3}, []int{got[0].Rank, got[1].Rank, got[2].Rank})
}

func TestModelRankingHeatRatioUsesLogarithmicScale(t *testing.T) {
	require.Equal(t, 100, modelRankingHeatRatio(100, 100))
	require.Equal(t, 71, modelRankingHeatRatio(25, 100))
	require.Equal(t, 8, modelRankingHeatRatio(1, 1000000))
}

func TestModelRankingCacheSeparatesScopesAndCopiesResults(t *testing.T) {
	cache := &modelRankingCache{}
	key := modelRankingCacheKey(ModelRankingRange7d, []int64{2, 1})
	require.Equal(t, key, modelRankingCacheKey(ModelRankingRange7d, []int64{1, 2}))
	require.NotEqual(t, key, modelRankingCacheKey(ModelRankingRange7d, []int64{1}))
	require.NotEqual(t, key, modelRankingCacheKey(ModelRankingRange24h, []int64{1, 2}))
	cache.set(key, []ModelRankingItem{{Model: "model-a"}})
	items, ok := cache.get(key)
	require.True(t, ok)
	items[0].Model = "changed"
	items, ok = cache.get(key)
	require.True(t, ok)
	require.Equal(t, "model-a", items[0].Model)
	cache.entries[key] = modelRankingCacheEntry{expiresAt: time.Now().Add(-time.Second)}
	_, ok = cache.get(key)
	require.False(t, ok)
}

type modelRankingTestRepository struct {
	UsageLogRepository
	load func(context.Context, time.Time, time.Time, []int64) ([]ModelRankingUsage, error)
}

func (r *modelRankingTestRepository) GetModelRankingUsage(ctx context.Context, start, end time.Time, groups []int64) ([]ModelRankingUsage, error) {
	return r.load(ctx, start, end, groups)
}

func TestModelRankingStaleResponseRefreshAndRetry(t *testing.T) {
	started := make(chan struct{}, 2)
	finish := make(chan struct{})
	var calls atomic.Int32
	repo := &modelRankingTestRepository{load: func(ctx context.Context, _, _ time.Time, _ []int64) ([]ModelRankingUsage, error) {
		calls.Add(1)
		started <- struct{}{}
		select {
		case <-finish:
			return []ModelRankingUsage{{Model: "updated", GroupID: 1, Requests: 2}}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}}
	svc := &UsageService{usageRepo: repo}
	key := modelRankingCacheKey(ModelRankingRange7d, []int64{1})
	svc.modelRankingCache.entries = map[string]modelRankingCacheEntry{key: {items: []ModelRankingItem{{Model: "old"}}, expiresAt: time.Now().Add(-time.Second)}}
	got, err := svc.GetModelRanking(context.Background(), ModelRankingRange7d, time.Now(), []int64{1})
	require.NoError(t, err)
	require.Equal(t, "old", got[0].Model)
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("refresh did not start")
	}
	for i := 0; i < 10; i++ {
		got, err = svc.GetModelRanking(context.Background(), ModelRankingRange7d, time.Now(), []int64{1})
		require.NoError(t, err)
		require.Equal(t, "old", got[0].Model)
	}
	require.EqualValues(t, 1, calls.Load())
	close(finish)
	require.Eventually(t, func() bool {
		items, ok := svc.modelRankingCache.get(key)
		return ok && len(items) == 1 && items[0].Model == "updated"
	}, time.Second, time.Millisecond)
}

func TestModelRankingRefreshBackoffAndCapacity(t *testing.T) {
	cache := &modelRankingCache{entries: make(map[string]modelRankingCacheEntry)}
	for i := 0; i < 128; i++ {
		cache.set(strconv.Itoa(i), []ModelRankingItem{{Model: "old"}})
	}
	cache.set("0", []ModelRankingItem{{Model: "updated"}})
	items, ok := cache.get("0")
	require.True(t, ok)
	require.Equal(t, "updated", items[0].Model)
	done := make(chan struct{})
	cache.tryRefresh("0", func() { close(done) })
	<-done
	require.Eventually(t, func() bool {
		cache.mu.Lock()
		defer cache.mu.Unlock()
		return !cache.refreshing["0"]
	}, time.Second, time.Millisecond)
	called := make(chan struct{}, 1)
	cache.tryRefresh("0", func() { called <- struct{}{} })
	select {
	case <-called:
		t.Fatal("failed refresh retried before backoff elapsed")
	case <-time.After(20 * time.Millisecond):
	}
	cache.mu.Lock()
	entry := cache.entries["0"]
	entry.expiresAt = time.Now().Add(-11 * time.Minute)
	cache.entries["0"] = entry
	cache.mu.Unlock()
	_, ok = cache.getStale("0")
	require.False(t, ok)
}
