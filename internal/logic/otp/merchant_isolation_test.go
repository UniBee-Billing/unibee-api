package otp

import (
	"context"
	"fmt"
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
	"github.com/stretchr/testify/require"
	"unibee/utility"
)

func TestCustomerOTPMerchantIsolationWithRedis(t *testing.T) {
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
	for _, flow := range []Flow{FlowUserLogin, FlowUserPasswordForget, FlowUserRegister} {
		t.Run(string(flow), func(t *testing.T) {
			email := string(flow) + "@example.invalid"
			a, b := Key(flow, 1, email), Key(flow, 2, email)
			require.NoError(t, Store(ctx, a, "123456"))
			require.NoError(t, Store(ctx, b, "654321"))
			ttl, err := local.Do(ctx, "PTTL", a)
			require.NoError(t, err)
			require.Greater(t, ttl.Int64(), int64(175000))
			require.LessOrEqual(t, ttl.Int64(), int64(180000))
			status, err := VerifyAndConsume(ctx, b, "123456")
			require.NoError(t, err)
			require.Equal(t, VerifyStatusMismatch, status)
			status, err = VerifyAndConsume(ctx, a, "123456")
			require.NoError(t, err)
			require.Equal(t, VerifyStatusVerified, status)
			status, err = VerifyAndConsume(ctx, b, "654321")
			require.NoError(t, err)
			require.Equal(t, VerifyStatusVerified, status)
			status, err = VerifyAndConsume(ctx, a, "123456")
			require.NoError(t, err)
			require.Equal(t, VerifyStatusExpired, status)
			// Five attempts in merchant 1 do not exhaust merchant 2's budget.
			a, b = Key(flow, 1, "budget-"+email), Key(flow, 2, "budget-"+email)
			require.NoError(t, Store(ctx, a, "111111"))
			require.NoError(t, Store(ctx, b, "222222"))
			for i := 0; i < MaxVerificationTries; i++ {
				status, err = VerifyAndConsume(ctx, a, "wrong")
				require.NoError(t, err)
				require.Equal(t, VerifyStatusMismatch, status)
			}
			// Reissuing a code preserves the existing attempt budget.
			require.NoError(t, Store(ctx, a, "111111"))
			status, err = VerifyAndConsume(ctx, a, "111111")
			require.NoError(t, err)
			require.Equal(t, VerifyStatusTooManyAttempts, status)
			status, err = VerifyAndConsume(ctx, b, "222222")
			require.NoError(t, err)
			require.Equal(t, VerifyStatusVerified, status)
			window, err := local.Do(ctx, "PTTL", a+":attempts")
			require.NoError(t, err)
			require.Greater(t, window.Int64(), int64(590000))
			require.LessOrEqual(t, window.Int64(), AttemptWindowMillis)
			require.True(t, utility.TryLock(ctx, a+":send", 10))
			require.False(t, utility.TryLock(ctx, a+":send", 10))
			require.True(t, utility.TryLock(ctx, b+":send", 10))
			lockTTL, err := local.Do(ctx, "PTTL", a+":send")
			require.NoError(t, err)
			require.Greater(t, lockTTL.Int64(), int64(8000))
			require.LessOrEqual(t, lockTTL.Int64(), int64(10000))
		})
	}
	t.Run("no legacy customer fallback", func(t *testing.T) {
		for flow, old := range map[Flow]string{FlowUserLogin: "legacy@example.invalid-Verify", FlowUserPasswordForget: "legacy@example.invalid-PasswordForgetOtp-Verify", FlowUserRegister: "CacheKeyUserRegisterPrefix-legacy@example.invalid-verify"} {
			require.NoError(t, local.SetEX(ctx, old, "123456", 180))
			status, err := VerifyAndConsume(ctx, Key(flow, 1, "legacy@example.invalid"), "123456")
			require.NoError(t, err)
			require.Equal(t, VerifyStatusExpired, status)
			value, err := local.Get(ctx, old)
			require.NoError(t, err)
			require.Equal(t, "123456", value.String())
		}
	})
	t.Run("pending registration data isolated", func(t *testing.T) {
		a, b := RegistrationKey(1, "shared@example.invalid"), RegistrationKey(2, "shared@example.invalid")
		require.NoError(t, local.SetEX(ctx, a, `{"firstName":"A"}`, 180))
		require.NoError(t, local.SetEX(ctx, b, `{"firstName":"B"}`, 180))
		ttl, err := local.Do(ctx, "PTTL", a)
		require.NoError(t, err)
		require.Greater(t, ttl.Int64(), int64(175000))
		require.LessOrEqual(t, ttl.Int64(), int64(180000))
		value, err := local.Get(ctx, a)
		require.NoError(t, err)
		require.Equal(t, `{"firstName":"A"}`, value.String())
		value, err = local.Get(ctx, b)
		require.NoError(t, err)
		require.Equal(t, `{"firstName":"B"}`, value.String())
	})
	t.Run("atomic single consumption", func(t *testing.T) {
		key := Key(FlowUserLogin, 3, "concurrent@example.invalid")
		require.NoError(t, Store(ctx, key, "123456"))
		var wins atomic.Int32
		var wg sync.WaitGroup
		problems := make(chan error, 16)
		for i := 0; i < 16; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				status, err := VerifyAndConsume(ctx, key, "123456")
				if err != nil {
					problems <- err
				}
				if status == VerifyStatusVerified {
					wins.Add(1)
				}
			}()
		}
		wg.Wait()
		close(problems)
		for err := range problems {
			t.Error(err)
		}
		require.EqualValues(t, 1, wins.Load())
	})
	t.Run("expiry and persistent code rejection unchanged", func(t *testing.T) {
		for i, expiry := range []bool{true, false} {
			key := Key(FlowUserLogin, 4, fmt.Sprintf("expiry%d@example.invalid", i))
			_, err := local.Set(ctx, key, "123456")
			require.NoError(t, err)
			if expiry {
				_, err = local.Do(ctx, "PEXPIRE", key, 1)
				require.NoError(t, err)
				time.Sleep(15 * time.Millisecond)
			}
			status, err := VerifyAndConsume(ctx, key, "123456")
			require.NoError(t, err)
			require.Equal(t, VerifyStatusExpired, status)
		}
	})
}
