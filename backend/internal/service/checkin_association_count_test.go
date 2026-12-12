package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckinAssociationIndicatorCount(t *testing.T) {
	signals := checkinAssociationSignals{}
	for _, ip := range []string{"8.8.8.8", "1.1.1.1", "9.9.9.9", "8.8.4.4", "1.0.0.1"} {
		signals.add("registration_ip", ip)
	}
	signals.add("registration_ip", "::ffff:8.8.8.8")
	signals.add("registration_ip", "10.0.0.1")
	require.Equal(t, 1, signals.indicatorCount(), "many IP addresses from one source are one indicator")
	signals.add("payment_ip", "8.8.8.8")
	require.Equal(t, 2, signals.indicatorCount(), "a different source type is a separate indicator")
	signals.add("invitation", "direct")
	signals.add("invitation", "common")
	require.Equal(t, 3, signals.indicatorCount())
	signals.add("browser", "one")
	signals.add("browser", "two")
	require.Equal(t, 4, signals.indicatorCount(), "multiple browser hashes remain one indicator class")
}
