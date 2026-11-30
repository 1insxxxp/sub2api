package repository

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestOnlinePrincipalSpent(t *testing.T) {
	for _, tc := range []struct{ balance, principal, debit, want string }{
		{"150", "100", "60", "10"},
		{"150", "100", "50", "0"},
		{"90", "90", "40", "40"},
		{"120", "0", "60", "0"},
		{"15", "10", "20", "10"},
		{"-1", "0", "1", "0"},
		{"0.00000003", "0.00000002", "0.00000002", "0.00000001"},
	} {
		d := decimal.RequireFromString
		got := onlinePrincipalSpent(d(tc.balance), d(tc.principal), d(tc.debit))
		if !got.Equal(d(tc.want)) {
			t.Errorf("balance=%s principal=%s debit=%s: got %s, want %s", tc.balance, tc.principal, tc.debit, got, tc.want)
		}
	}
}
