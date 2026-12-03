//go:build unit

package migrations

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckinAssociationIndicatorCountMigrationContract(t *testing.T) {
	raw, err := FS.ReadFile("290_checkin_association_indicator_count.sql")
	require.NoError(t, err)
	sql := string(raw)
	require.Contains(t, sql, "'account_risk_checkin_association_threshold_v2','6'")
	require.Contains(t, sql, "'account_risk_checkin_association_threshold','3'")
	require.NotContains(t, sql, "'account_risk_checkin_association_threshold','6'")
}
