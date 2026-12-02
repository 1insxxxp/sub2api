package adminaccess

import "testing"

func TestRefundSourceRouteRequiresBalanceRead(t *testing.T) {
	for _, permission := range []string{"users.read", "users.balance.write", "payment.read", "users.balance.read"} {
		policy := Policy{GlobalPermissions: []string{permission}}
		got := RouteAllowed(policy, "GET", "/api/v1/admin/users/:id/refundable-recharges")
		if got != (permission == "users.balance.read") {
			t.Errorf("permission %s: allowed = %v", permission, got)
		}
	}
}
