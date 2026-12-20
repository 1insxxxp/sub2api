package service

import (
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
