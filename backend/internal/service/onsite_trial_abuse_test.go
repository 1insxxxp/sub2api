package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTrialAbuseRulesAreIndependentOfCheckinThreshold(t *testing.T) {
	for _, threshold := range []int{1, 8, 100} {
		cfg := AccountRiskConfig{AssociationThreshold: threshold}
		for _, code := range []string{"registration_ip_24h", "registration_burst", "usage_ip_association"} {
			require.Contains(t, onsiteTrialRiskPeerReasons([]string{code}, cfg), code)
			require.NoError(t, (TrialReviewRules{code: "manual"}).validate())
			for _, action := range []string{"approve", "reject"} {
				rules := TrialReviewRules{code: action}
				require.Error(t, rules.validate())
				require.Equal(t, "manual", rules.decision([]string{code}))
			}
		}
		require.Empty(t, onsiteTrialRiskPeerReasons([]string{"ip:8.8.8.8"}, cfg))
	}
}
