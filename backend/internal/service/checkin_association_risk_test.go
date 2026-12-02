package service

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestCheckinAssociationLockCoverage(t *testing.T) {
	for _, threshold := range []int{1, 6, 100} {
		for _, legacyBrowser := range []bool{true, false} {
			kinds := checkinAssociationLockKinds(AccountRiskConfig{AssociationThreshold: threshold, AssociationRequireBrowser: legacyBrowser})
			for _, kind := range []string{"ip", "browser", "invitation"} {
				require.True(t, kinds[kind], "threshold=%d kind=%s", threshold, kind)
			}
		}
	}
}
