package merchant

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	"unibee/internal/consts"
	"unibee/internal/model"
)

func TestSecurityCheckoutTokenPolicy(t *testing.T) {
	require.False(t, shouldIssueUserPortalToken(context.Background()))
	for _, openAPI := range []bool{false, true} {
		ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{MerchantId: 1, IsOpenApiCall: openAPI})
		require.True(t, shouldIssueUserPortalToken(ctx))
		MarkSkipUserPortalToken(ctx)
		require.False(t, shouldIssueUserPortalToken(ctx))
		// A nil user and no HTTP request/cache must be safe: return before all token side effects.
		require.Empty(t, issueUserPortalToken(ctx, nil))
	}
}
