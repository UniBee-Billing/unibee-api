package merchant

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
	"unibee/internal/securitytest"
)

func TestSecurityAPIKeyGraceDeadlineCannotBeExtendedOrResurrected(t *testing.T) {
	client := securitytest.Redis(t)
	ctx := context.Background()
	key := "test-rotated-api-key"
	require.NoError(t, markOpenApiKeyRotated(ctx, key, 1))
	require.NoError(t, client.Expire(ctx, GetOpenApiKeyRedisKey(key), time.Minute).Err())
	require.True(t, PutOpenApiKeyToCache(ctx, key, 1))
	ttl, err := client.TTL(ctx, GetOpenApiKeyRedisKey(key)).Result()
	require.NoError(t, err)
	require.Positive(t, ttl)
	require.LessOrEqual(t, ttl, time.Minute)
	require.NoError(t, client.Del(ctx, GetOpenApiKeyRedisKey(key)).Err())
	require.True(t, PutOpenApiKeyToCache(ctx, key, 1))
	exists, err := client.Exists(ctx, GetOpenApiKeyRedisKey(key)).Result()
	require.NoError(t, err)
	require.Zero(t, exists)
	require.True(t, PutOpenApiKeyToCache(ctx, "test-current-key", 1))
	ttl, err = client.TTL(ctx, GetOpenApiKeyRedisKey("test-current-key")).Result()
	require.NoError(t, err)
	require.Greater(t, ttl, 23*time.Hour)
	require.True(t, PutOpenApiKeyToCache(ctx, "", 1))
}
