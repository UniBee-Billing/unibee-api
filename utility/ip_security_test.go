package utility

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSecurityClientIPIsNotBrowserVersion(t *testing.T) {
	require.Equal(t, "2001:db8::1", ExtractFirstIPAddresses("2001:db8::1_Chrome_153.0.0.0_system"))
	require.Empty(t, ExtractFirstIPAddresses("_Chrome_153.0.0.0_system"))
	require.Equal(t, "192.0.2.1", ExtractFirstIPAddresses("192.0.2.1_Chrome_153.0.0.0_system"))
}
