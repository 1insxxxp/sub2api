package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckinAssociationLockCoverage(t *testing.T) {
	classes := []string{"browser", "ip", "invitation"}
	for threshold := 1; threshold <= 3; threshold++ {
		for _, browser := range []bool{true, false} {
			kinds := checkinAssociationLockKinds(AccountRiskConfig{AssociationThreshold: threshold, AssociationRequireBrowser: browser})
			for mask := 1; mask < 8; mask++ {
				var reasons []string
				locked := false
				for i, kind := range classes {
					if mask&(1<<i) != 0 {
						reasons = append(reasons, kind)
						locked = locked || kinds[kind]
					}
				}
				if meetsCheckinAssociationThreshold(reasons, threshold, browser) {
					require.True(t, locked, "threshold=%d browser=%v reasons=%v", threshold, browser, reasons)
				}
			}
			if browser {
				require.Equal(t, map[string]bool{"browser": true}, kinds)
			}
		}
	}
}

func TestCheckinAssociationThreshold(t *testing.T) {
	for _, tc := range []struct {
		name          string
		reasons       []string
		threshold     int
		browser, held bool
	}{
		{"browser alone passes default", []string{"browser"}, 2, true, false},
		{"browser and network", []string{"browser", "registration_ip"}, 2, true, true},
		{"browser and invitation", []string{"browser", "invitation"}, 2, true, true},
		{"dormitory invitation passes default", []string{"registration_ip", "invitation"}, 2, true, false},
		{"five IP sources count once", []string{"registration_ip", "login_ip", "payment_ip", "usage_ip", "checkin_ip"}, 2, false, false},
		{"all classes", []string{"browser", "payment_ip", "invitation"}, 3, true, true},
		{"explicit IP policy", []string{"checkin_ip"}, 1, false, true},
		{"browser only policy", []string{"browser"}, 1, true, true},
		{"unknown evidence ignored", []string{"browser", "other"}, 2, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.held, meetsCheckinAssociationThreshold(tc.reasons, tc.threshold, tc.browser))
		})
	}
}
