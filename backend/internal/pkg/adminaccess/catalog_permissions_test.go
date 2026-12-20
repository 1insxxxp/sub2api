package adminaccess

import "testing"

func TestScopedPermissionCatalogRequiresExplicitGrant(t *testing.T) {
	for _, id := range []string{"accounts.identity.read", "accounts.usage.read", "accounts.options.write", "accounts.rate.write", "groups.list.read", "groups.capacity.read", "openai.tokens.refresh"} {
		found := false
		for _, entry := range PermissionCatalog() {
			if entry.ID == id {
				found = true
			}
		}
		if !found {
			t.Errorf("权限未登记: %s", id)
		}
	}
	if RouteAllowed(Policy{}, "POST", "/api/v1/admin/openai/refresh-token") {
		t.Fatal("旧策略不得继承新增权限")
	}
}

func TestScopedUserQuotaBatchRequiresQuotaReadPermission(t *testing.T) {
	path := "/api/v1/admin/users/platform-quotas/batch"
	for _, permission := range []string{"", "users.read", "users.balance.read", "users.quotas.write"} {
		policy := Policy{}
		if permission != "" {
			policy.GlobalPermissions = []string{permission}
		}
		if RouteAllowed(policy, "POST", path) {
			t.Errorf("permission %q must not grant quota reads", permission)
		}
	}
	if !RouteAllowed(Policy{GlobalPermissions: []string{"users.quotas.read"}}, "POST", path) {
		t.Fatal("existing quota read permission must allow the batch endpoint")
	}
}
