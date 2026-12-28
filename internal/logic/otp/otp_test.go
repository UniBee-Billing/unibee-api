package otp

import (
	"context"
	"fmt"
	"io"
	"net"
	"os/exec"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestSecurityOTPFlowSeparationAndMerchantLegacyNames(t *testing.T) {
	email := "customer@example.test"
	require.NotEqual(t, Key(FlowUserLogin, 1, email), Key(FlowUserLogin, 2, email))
	require.NotEqual(t, Key(FlowUserLogin, 1, email), Key(FlowUserPasswordForget, 1, email))
	require.NotEqual(t, RegistrationKey(1, email), RegistrationKey(2, email))
	require.Equal(t, email+"-MerchantAuth-Verify", Key(FlowMerchantLogin, 0, email))
}

// Use a disposable local Redis, never an application's configured database.
// Redis' real Lua implementation exercises atomic consumption under concurrency.
func TestSecurityOTPRedis(t *testing.T) {
	binary, err := exec.LookPath("redis-server")
	if err != nil {
		t.Skip("redis-server is required for OTP integration tests")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	require.NoError(t, listener.Close())
	command := exec.Command(binary, "--bind", "127.0.0.1", "--port", strconv.Itoa(port), "--save", "", "--appendonly", "no", "--dir", t.TempDir())
	command.Stdout = io.Discard
	command.Stderr = io.Discard
	require.NoError(t, command.Start())
	t.Cleanup(func() { _ = command.Process.Kill(); _ = command.Wait() })
	address := fmt.Sprintf("127.0.0.1:%d", port)
	client := redis.NewClient(&redis.Options{Addr: address})
	t.Cleanup(func() { _ = client.Close() })
	ctx := context.Background()
	require.Eventually(t, func() bool { return client.Ping(ctx).Err() == nil }, 3*time.Second, 10*time.Millisecond)
	previousConfig, hadConfig := gredis.GetConfig()
	gredis.SetConfig(&gredis.Config{Address: address})
	shared := g.Redis()
	previous := *shared
	local, err := gredis.New(&gredis.Config{Address: address})
	require.NoError(t, err)
	*shared = *local
	t.Cleanup(func() {
		*shared = previous
		_ = local.Close(ctx)
		if hadConfig {
			gredis.SetConfig(previousConfig)
		} else {
			gredis.RemoveConfig()
		}
	})
	verify := func(t *testing.T, key, code string, want VerifyStatus) {
		t.Helper()
		got, err := VerifyAndConsume(ctx, key, code)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
	t.Run("atomic TTL and no replay", func(t *testing.T) {
		key := Key(FlowUserLogin, 1, "once@example.test")
		require.NoError(t, Store(ctx, key, "ONCE"))
		require.Greater(t, client.PTTL(ctx, key).Val(), time.Duration(0))
		verify(t, key, "ONCE", VerifyStatusVerified)
		verify(t, key, "ONCE", VerifyStatusExpired)
	})
	t.Run("bounded guesses survive code reissue", func(t *testing.T) {
		key := Key(FlowUserLogin, 1, "guesses@example.test")
		require.NoError(t, Store(ctx, key, "CORRECT"))
		for i := 0; i < MaxVerificationTries; i++ {
			verify(t, key, "WRONG", VerifyStatusMismatch)
		}
		require.NoError(t, Store(ctx, key, "NEW"))
		verify(t, key, "NEW", VerifyStatusTooManyAttempts)
		require.Greater(t, client.PTTL(ctx, key+":attempts").Val(), time.Duration(0))
	})
	t.Run("expired or nonexpiring codes rejected", func(t *testing.T) {
		key := Key(FlowUserLogin, 1, "expired@example.test")
		require.NoError(t, client.Set(ctx, key, "LEGACY", 0).Err())
		verify(t, key, "LEGACY", VerifyStatusExpired)
		require.Equal(t, int64(0), client.Exists(ctx, key).Val())
		require.NoError(t, Store(ctx, key, "EXPIRED"))
		require.NoError(t, client.PExpire(ctx, key, time.Millisecond).Err())
		require.Eventually(t, func() bool { return client.Exists(ctx, key).Val() == 0 }, time.Second, time.Millisecond)
		verify(t, key, "EXPIRED", VerifyStatusExpired)
	})
	t.Run("one winner under concurrent replay", func(t *testing.T) {
		key := Key(FlowUserLogin, 1, "concurrent@example.test")
		require.NoError(t, Store(ctx, key, "ONEWINNER"))
		var workers sync.WaitGroup
		var successes atomic.Int32
		errors := make(chan error, 32)
		for i := 0; i < 32; i++ {
			workers.Add(1)
			go func() {
				defer workers.Done()
				status, err := VerifyAndConsume(ctx, key, "ONEWINNER")
				if err != nil {
					errors <- err
				}
				if status == VerifyStatusVerified {
					successes.Add(1)
				}
			}()
		}
		workers.Wait()
		close(errors)
		for err := range errors {
			require.NoError(t, err)
		}
		require.Equal(t, int32(1), successes.Load())
	})
	t.Run("redis errors fail closed", func(t *testing.T) {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		status, err := VerifyAndConsume(cancelled, Key(FlowUserLogin, 1, "error@example.test"), "CODE")
		require.Error(t, err)
		require.NotEqual(t, VerifyStatusVerified, status)
	})
}

func TestCustomerKeysAreMerchantAndFlowScoped(t *testing.T) {
	email := "User@Example.com"
	seen := map[string]bool{}
	for _, merchant := range []uint64{1, 2} {
		for _, flow := range []Flow{FlowUserLogin, FlowUserPasswordForget, FlowUserRegister} {
			key := Key(flow, merchant, email)
			require.False(t, seen[key])
			seen[key] = true
			require.Contains(t, key, email)
			require.NotEqual(t, key, Key(flow, merchant, "other@example.invalid"))
		}
	}
	require.NotEqual(t, RegistrationKey(1, email), RegistrationKey(2, email))
	require.NotEqual(t, RegistrationKey(1, email), Key(FlowUserRegister, 1, email))
	require.NotEqual(t, "CacheKeyUserRegisterPrefix-"+email, RegistrationKey(1, email))
}
