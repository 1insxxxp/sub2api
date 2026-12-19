package service

import "testing"

func TestOnsiteTrialPolicyDecisions(t *testing.T) {
	rules := TrialReviewRules{"browser_missing": "approve", "confirmed_identity": "reject"}
	for _, test := range []struct {
		reasons []string
		want    string
	}{
		{nil, "manual"},
		{[]string{"browser_missing"}, "approve"},
		{[]string{"browser_missing", "future_rule"}, "manual"},
		{[]string{"future_rule", "confirmed_identity", "browser_missing"}, "reject"},
	} {
		if got := rules.decision(test.reasons); got != test.want {
			t.Errorf("decision(%v) = %s, want %s", test.reasons, got, test.want)
		}
	}
}
