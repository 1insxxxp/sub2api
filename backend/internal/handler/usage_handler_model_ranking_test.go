package handler

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIntersectModelRankingGroupsOnlyKeepsConfiguredUserGroups(t *testing.T) {
	require.Equal(t, []int64{2, 7}, intersectModelRankingGroups([]int64{2, 3, 7, 2}, []int64{7, 2, 9}))
}

func TestIntersectModelRankingGroupsFailsClosedWithoutAdminSelection(t *testing.T) {
	require.Empty(t, intersectModelRankingGroups([]int64{2, 7}, nil))
	require.Empty(t, intersectModelRankingGroups([]int64{2, 7}, []int64{9}))
}
