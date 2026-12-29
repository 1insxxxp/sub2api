package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUsageLogCheckinEligibilityIndexMigration(t *testing.T) {
	content, err := FS.ReadFile("301_add_usage_log_checkin_eligibility_index_notx.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql, "CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_usage_logs_user_checkin_eligibility")
	require.Contains(t, sql, "ON usage_logs (user_id)")
	require.Contains(t, sql, "INCLUDE (actual_cost, threshold_exempt_cost)")
}
