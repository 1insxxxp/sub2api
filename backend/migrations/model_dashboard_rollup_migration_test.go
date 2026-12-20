//go:build unit

package migrations

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMigration300AddsOptInModelRollupStorage(t *testing.T) {
	content, err := FS.ReadFile("300_model_dashboard_rollups.sql")
	require.NoError(t, err)
	sql := string(content)
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS model_ready")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS usage_model_hourly_rollups")
	require.Contains(t, sql, "requested_label TEXT NOT NULL")
	require.Contains(t, sql, "upstream_label TEXT NOT NULL")
	require.Contains(t, sql, "account_cost NUMERIC NOT NULL")
	require.Contains(t, sql, "capture_dashboard_usage_update")
	require.NotContains(t, sql, "CREATE TRIGGER dashboard_usage_insert_capture")
}
