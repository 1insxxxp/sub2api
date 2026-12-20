package repository

import (
	"database/sql"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/stretchr/testify/require"
)

func TestDashboardRollupBatchEnd(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name                 string
		ready                bool
		first                sql.NullTime
		closed, cutoff, want time.Time
	}{
		{"initial", false, sql.NullTime{Time: start.Add(17 * time.Minute), Valid: true}, time.Unix(0, 0), start.Add(90 * 24 * time.Hour), start.Add(24 * time.Hour)},
		{"resume", true, sql.NullTime{}, start, start.Add(90 * 24 * time.Hour), start.Add(24 * time.Hour)},
		{"short", true, sql.NullTime{}, start, start.Add(3 * time.Hour), start.Add(3 * time.Hour)},
		{"empty", false, sql.NullTime{}, start, start.Add(3 * time.Hour), start.Add(3 * time.Hour)},
		{"future", false, sql.NullTime{Time: start.Add(4 * time.Hour), Valid: true}, start, start.Add(3 * time.Hour), start.Add(3 * time.Hour)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, dashboardRollupBatchEnd(tc.ready, tc.closed, tc.first, tc.cutoff))
		})
	}
}

func TestModelRollupFilterSupport(t *testing.T) {
	require.True(t, modelRollupSupported(usagestats.UsageLogFilters{}))
	require.True(t, modelRollupSupported(usagestats.UsageLogFilters{UserID: 1, APIKeyID: 2, AccountID: 3, GroupID: 4, Model: "model"}))
	requestType, billingType, yes := int16(1), int8(1), true
	for _, filters := range []usagestats.UsageLogFilters{
		{RequestType: &requestType}, {Stream: &yes}, {BillingType: &billingType},
		{BillingMode: "token"}, {UpstreamModelMismatch: &yes}, {NativeCompactionV2: &yes},
	} {
		require.False(t, modelRollupSupported(filters), "unrepresented dimensions must use exact raw query")
	}
}
