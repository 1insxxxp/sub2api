package service

import (
	"testing"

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
		{Rank: 2, Model: "claude-opus", GroupID: 3, GroupName: "Claude", HeatLevel: 3, HeatRatio: 50},
		{Rank: 3, Model: "gemini", GroupID: 2, GroupName: "旗舰", HeatLevel: 1, HeatRatio: 10},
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
