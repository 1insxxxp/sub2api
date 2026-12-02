package service

import (
	"context"
	"testing"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestCheckinPublicReviewDoesNotExposeRiskSignals(t *testing.T) {
	for _, rejected := range []bool{false, true} {
		// Public errors must not query or reveal the stored association evidence.
		err := checkinReviewError(context.Background(), nil, 42, "2026-12-03", rejected)
		expected := ErrCheckinReviewRequired
		if rejected {
			expected = ErrCheckinReviewRejected
		}
		require.Equal(t, expected, err)
		require.Equal(t, "CHECKIN_REVIEW_REQUIRED", infraerrors.Reason(ErrCheckinReviewRequired))
		for _, signal := range []string{"浏览器", "IP", "邀请", "关联", "同人", "7天"} {
			require.NotContains(t, infraerrors.Message(err), signal)
		}
	}
}
