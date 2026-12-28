package jwt

import (
	"context"
	"net"
	"os/exec"
	"strconv"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
	"unibee/internal/cmd/config"
)

func TestPortalFormatRedisSessionLifetime(t *testing.T) {
	binary, err := exec.LookPath("redis-server")
	if err != nil {
		t.Skip("redis-server not installed")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := l.Addr().String()
	port := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	require.NoError(t, l.Close())
	cmd := exec.Command(binary, "--bind", "127.0.0.1", "--port", port, "--save", "", "--appendonly", "no", "--dir", t.TempDir())
	require.NoError(t, cmd.Start())
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	local, err := gredis.New(&gredis.Config{Address: address})
	require.NoError(t, err)
	t.Cleanup(func() { _ = local.Close(context.Background()) })
	ctx := context.Background()
	deadline := time.Now().Add(3 * time.Second)
	for {
		_, err = local.Do(ctx, "PING")
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	previousConfig, hadConfig := gredis.GetConfig()
	gredis.SetConfig(&gredis.Config{Address: address})
	shared := g.Redis()
	previous := *shared
	*shared = *local
	t.Cleanup(func() {
		*shared = previous
		if hadConfig {
			gredis.SetConfig(previousConfig)
		} else {
			gredis.RemoveConfig()
		}
	})

	key := formatTestKey(t)
	cfg := config.GetConfigInstance()
	previousEnv, previousExpire := cfg.Env, cfg.Auth.Login.Expire
	cfg.Env = "local-format-regression"
	cfg.Auth.Login.Expire = 2
	t.Cleanup(func() { cfg.Env = previousEnv; cfg.Auth.Login.Expire = previousExpire })
	raw, err := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, jwtlib.MapClaims{"tokenType": TOKENTYPEUSER, "merchantId": 15656, "id": 123, "exp": time.Now().Add(-time.Hour).Unix()}).SignedString(key)
	require.NoError(t, err)
	token := TOKEN_PREFIX + raw
	require.False(t, IsAuthTokenAvailable(ctx, token))
	require.True(t, PutAuthTokenToCache(ctx, token, "User#123"))
	ttl, err := local.Do(ctx, "PTTL", getAuthTokenRedisKey(token))
	require.NoError(t, err)
	require.Greater(t, ttl.Int64(), int64(0))
	require.LessOrEqual(t, ttl.Int64(), int64(2000))
	require.True(t, IsAuthTokenAvailable(ctx, token))
	require.EqualValues(t, 123, ParsePortalToken(token).Id)
	time.Sleep(1100 * time.Millisecond)
	before, err := local.Do(ctx, "PTTL", getAuthTokenRedisKey(token))
	require.NoError(t, err)
	require.True(t, ResetAuthTokenTTL(ctx, token))
	after, err := local.Do(ctx, "PTTL", getAuthTokenRedisKey(token))
	require.NoError(t, err)
	require.Greater(t, after.Int64(), before.Int64())
	require.EqualValues(t, 123, ParsePortalToken(token).Id)
	require.Eventually(t, func() bool { return !IsAuthTokenAvailable(ctx, token) }, 3*time.Second, 20*time.Millisecond)
	require.False(t, ResetAuthTokenTTL(ctx, token))
	require.True(t, PutAuthTokenToCache(ctx, token, "User#123"))
	require.True(t, DelAuthToken(ctx, token))
	require.False(t, IsAuthTokenAvailable(ctx, token))
	require.NoError(t, local.Close(ctx))
	require.False(t, IsAuthTokenAvailable(ctx, token))
}
