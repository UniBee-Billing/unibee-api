package quickbooks

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	"unibee/internal/securitytest"
)

func TestSecurityQuickBooksStateExpiresAndIsSingleUse(t *testing.T) {
	client := securitytest.Redis(t)
	ctx := context.Background()
	state := CreateQuickBooksOAuthState()
	require.NoError(t, RegisterQuickBooksOAuthState(ctx, 1, state))
	require.False(t, ConsumeQuickBooksOAuthState(ctx, 2, state))
	require.True(t, ConsumeQuickBooksOAuthState(ctx, 1, state))
	require.False(t, ConsumeQuickBooksOAuthState(ctx, 1, state))
	require.False(t, IsLegacyQuickBooksStateAllowed(nil))
	id, config := FindMerchantIdByQuickBooksOAuthState(ctx, "123")
	require.Zero(t, id)
	require.Nil(t, config)
	state = CreateQuickBooksOAuthState()
	require.NoError(t, RegisterQuickBooksOAuthState(ctx, 1, state))
	require.Greater(t, client.TTL(ctx, "UniBee:QuickBooks:state:"+state).Val().Seconds(), float64(0))
	require.NoError(t, client.Del(ctx, "UniBee:QuickBooks:state:"+state).Err())
	require.False(t, ConsumeQuickBooksOAuthState(ctx, 1, state))
}
