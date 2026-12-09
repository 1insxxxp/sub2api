package service

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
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

func TestTrialAbuseBrowserRequiresManualReview(t *testing.T) {
	for _, action := range []string{"approve", "reject"} {
		rules := TrialReviewRules{"browser": action}
		require.Error(t, rules.validate())
		require.Equal(t, "manual", rules.decision([]string{"browser"}))
	}
}

func TestTrialAbuseLegacyPolicyKeepsMandatoryReview(t *testing.T) {
	tx, mock := newOnsiteTrialRiskMock(t)
	mock.ExpectQuery("SELECT value FROM settings WHERE key").WithArgs(trialRulesKey).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(`{"browser":"approve","browser_missing":"approve"}`))
	rules, err := readTrialRules(context.Background(), tx)
	require.NoError(t, err)
	require.Equal(t, "manual", rules["browser"])
	require.Equal(t, "approve", rules["browser_missing"])
}
