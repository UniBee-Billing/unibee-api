package websocket

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSecurityWebSocketRequiresBearerHeader(t *testing.T) {
	for _, value := range []string{"", "?merchantApiKey=private", "Basic private", "Bearer "} {
		_, ok := extractMerchantWebSocketAPIKey(value)
		require.False(t, ok)
	}
	token, ok := extractMerchantWebSocketAPIKey("bEaReR test-key")
	require.True(t, ok)
	require.Equal(t, "test-key", token)
}
