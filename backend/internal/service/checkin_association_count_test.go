package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckinAssociationIndicatorCount(t *testing.T) {
	signals := checkinAssociationSignals{}
	for _, ip := range []string{"8.8.8.8", "1.1.1.1", "9.9.9.9", "8.8.4.4", "1.0.0.1"} {
		signals.add("ip", ip)
	}
	signals.add("ip", "::ffff:8.8.8.8")
	signals.add("ip", "10.0.0.1")
	require.Equal(t, 5, signals.indicatorCount())
	signals.add("invitation", "direct")
	signals.add("invitation", "common")
	require.Equal(t, 6, signals.indicatorCount())
	signals.add("browser", "one")
	signals.add("browser", "two")
	require.Equal(t, 7, signals.indicatorCount())
}
