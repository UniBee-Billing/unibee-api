package session

import (
	"context"
	"errors"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/stretchr/testify/require"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context"
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"
)

type compatRedis struct {
	gredis.Adapter
	values  map[string]interface{}
	ttl     map[string]int64
	calls   []string
	failNew bool
}
type compatStrings struct {
	gredis.IGroupString
	r *compatRedis
}
type compatGeneric struct {
	gredis.IGroupGeneric
	r *compatRedis
}

func (r *compatRedis) GroupString() gredis.IGroupString     { return &compatStrings{r: r} }
func (r *compatRedis) GroupGeneric() gredis.IGroupGeneric   { return &compatGeneric{r: r} }
func (*compatRedis) GroupHash() gredis.IGroupHash           { return nil }
func (*compatRedis) GroupList() gredis.IGroupList           { return nil }
func (*compatRedis) GroupPubSub() gredis.IGroupPubSub       { return nil }
func (*compatRedis) GroupScript() gredis.IGroupScript       { return nil }
func (*compatRedis) GroupSet() gredis.IGroupSet             { return nil }
func (*compatRedis) GroupSortedSet() gredis.IGroupSortedSet { return nil }
func (s *compatStrings) Get(_ context.Context, k string) (*gvar.Var, error) {
	s.r.calls = append(s.r.calls, "GET "+k)
	if s.r.failNew && strings.HasPrefix(k, userSessionRedisPrefix) {
		return nil, errors.New("cache unavailable")
	}
	return gvar.New(s.r.values[k]), nil
}
func (s *compatStrings) Set(_ context.Context, k string, v interface{}, _ ...gredis.SetOption) (*gvar.Var, error) {
	s.r.calls = append(s.r.calls, "SET "+k)
	s.r.values[k] = v
	return gvar.New("OK"), nil
}
func (s *compatStrings) SetEX(_ context.Context, k string, v interface{}, ttl int64) error {
	s.r.values[k] = v
	s.r.ttl[k] = ttl
	return nil
}
func (s *compatGeneric) Expire(_ context.Context, k string, ttl int64, _ ...gredis.ExpireOption) (int64, error) {
	s.r.ttl[k] = ttl
	return 1, nil
}
func (r *compatRedis) Do(_ context.Context, cmd string, args ...interface{}) (*gvar.Var, error) {
	if cmd != "PTTL" {
		return nil, errors.New("unexpected Redis operation")
	}
	return gvar.New(r.ttl[args[0].(string)] * 1000), nil
}

func TestUserSessionNamespaceCompatibility(t *testing.T) {
	r := &compatRedis{}
	previousConfig, hadConfig := gredis.GetConfig()
	gredis.SetConfig(&gredis.Config{Address: "127.0.0.1:1"})
	client := g.Redis()
	previousClient := *client
	fakeClient, err := gredis.NewWithAdapter(r)
	require.NoError(t, err)
	*client = *fakeClient
	t.Cleanup(func() {
		*client = previousClient
		if hadConfig {
			gredis.SetConfig(previousConfig)
		} else {
			gredis.RemoveConfig()
		}
	})
	require.Same(t, r, g.Redis().GetAdapter())

	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{PreloadData: &model.PreloadData{Users: map[uint64]*entity.UserAccount{7: {Id: 7, MerchantId: 1, Email: "session@example.invalid"}, 8: {Id: 8, MerchantId: 1, Status: 2}}}})
	token := strings.Repeat("a", 40)
	reset := func() {
		r.values = map[string]interface{}{}
		r.ttl = map[string]int64{}
		r.calls = nil
		r.failNew = false
	}
	for _, legacy := range []bool{false, true} {
		name := "new"
		if legacy {
			name = "legacy"
		}
		t.Run(name, func(t *testing.T) {
			reset()
			key := userSessionRedisKey(token)
			if legacy {
				key = token
			}
			r.values[key] = 7
			r.values[key+"_returnUrl"] = "https://example.invalid/success"
			r.values[key+"_cancelUrl"] = "https://example.invalid/cancel"
			r.ttl[key] = 123
			for i := 0; i < 2; i++ {
				u, ret, cancel := UserSessionTransfer(ctx, token)
				require.EqualValues(t, 7, u.Id)
				require.Equal(t, "https://example.invalid/success", ret)
				require.Equal(t, "https://example.invalid/cancel", cancel)
			}
			require.EqualValues(t, 123, r.ttl[key])
			require.EqualValues(t, 7, r.values[key])
			for _, call := range r.calls {
				require.True(t, strings.HasPrefix(call, "GET "), call)
			}
		})
	}
	t.Run("new key takes precedence without mixing URLs", func(t *testing.T) {
		reset()
		r.values[token] = 8
		r.ttl[token] = 100
		r.values[token+"_returnUrl"] = "wrong"
		r.values[userSessionRedisKey(token)] = 7
		u, ret, cancel := UserSessionTransfer(ctx, token)
		require.EqualValues(t, 7, u.Id)
		require.Empty(t, ret)
		require.Empty(t, cancel)
	})
	t.Run("new read error must not fall back", func(t *testing.T) {
		reset()
		r.failNew = true
		r.values[token] = 7
		r.ttl[token] = 100
		require.Panics(t, func() { UserSessionTransfer(ctx, token) })
		require.Len(t, r.calls, 1)
	})
	for _, value := range []string{"", "short", strings.Repeat("x", 39) + ":"} {
		t.Run("invalid format "+value, func(t *testing.T) {
			reset()
			require.Panics(t, func() { UserSessionTransfer(ctx, value) })
			require.Empty(t, r.calls)
		})
	}
	for _, ttl := range []int64{0, -1, -2} {
		t.Run("invalid legacy expiry", func(t *testing.T) {
			reset()
			r.values[token] = 7
			r.ttl[token] = ttl
			require.Panics(t, func() { UserSessionTransfer(ctx, token) })
		})
	}
	for _, value := range []interface{}{"", "not-a-user-id", 0} {
		t.Run("invalid new record never uses legacy", func(t *testing.T) {
			reset()
			r.values[userSessionRedisKey(token)] = value
			r.values[token] = 7
			r.ttl[token] = 100
			require.Panics(t, func() { UserSessionTransfer(ctx, token) })
			require.NotContains(t, r.calls, "GET "+token)
		})
	}

	t.Run("expired record", func(t *testing.T) { reset(); require.Panics(t, func() { UserSessionTransfer(ctx, token) }) })
	t.Run("suspended customer", func(t *testing.T) {
		reset()
		r.values[userSessionRedisKey(token)] = 8
		require.Panics(t, func() { UserSessionTransfer(ctx, token) })
	})
	for _, ttl := range []int64{123, 123 * 60} {
		t.Run("store original expiry", func(t *testing.T) {
			reset()
			storeUserSession(ctx, token, 7, ttl, "return", "cancel")
			key := userSessionRedisKey(token)
			require.EqualValues(t, 7, r.values[key])
			require.EqualValues(t, ttl, r.ttl[key])
			require.EqualValues(t, ttl, r.ttl[key+"_returnUrl"])
			require.EqualValues(t, ttl, r.ttl[key+"_cancelUrl"])
			require.NotContains(t, r.values, token)
		})
	}
	t.Run("absent URLs stay absent", func(t *testing.T) { reset(); storeUserSession(ctx, token, 7, 123, "", ""); require.Len(t, r.values, 1) })
}

// This test uses a disposable loopback Redis, never an application Redis.
func TestUserSessionRedisCompatibility(t *testing.T) {
	binary, err := exec.LookPath("redis-server")
	if err != nil {
		t.Skip("redis-server not installed")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := listener.Addr().String()
	port := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	require.NoError(t, listener.Close())
	cmd := exec.Command(binary, "--bind", "127.0.0.1", "--port", port, "--save", "", "--appendonly", "no", "--dir", t.TempDir())
	require.NoError(t, cmd.Start())
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	local, err := gredis.New(&gredis.Config{Address: address})
	require.NoError(t, err)
	t.Cleanup(func() { _ = local.Close(context.Background()) })
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{PreloadData: &model.PreloadData{Users: map[uint64]*entity.UserAccount{7: {Id: 7, MerchantId: 1}}}})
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
	ticket := strings.Repeat("b", 40)
	for _, legacy := range []bool{true, false} {
		key := userSessionRedisKey(ticket)
		if legacy {
			key = ticket
		}
		if legacy {
			require.NoError(t, local.SetEX(ctx, key, 7, 30))
			require.NoError(t, local.SetEX(ctx, key+"_returnUrl", "return", 30))
			require.NoError(t, local.SetEX(ctx, key+"_cancelUrl", "cancel", 30))
		} else {
			storeUserSession(ctx, ticket, 7, 30, "return", "cancel")
		}
		before, err := local.Do(ctx, "PTTL", key)
		require.NoError(t, err)
		for i := 0; i < 2; i++ {
			u, ret, cancel := UserSessionTransfer(ctx, ticket)
			require.EqualValues(t, 7, u.Id)
			require.Equal(t, "return", ret)
			require.Equal(t, "cancel", cancel)
		}
		after, err := local.Do(ctx, "PTTL", key)
		require.NoError(t, err)
		require.Greater(t, after.Int64(), int64(0))
		require.LessOrEqual(t, after.Int64(), before.Int64())
		for _, suffix := range []string{"", "_returnUrl", "_cancelUrl"} {
			_, err = local.Do(ctx, "PEXPIRE", key+suffix, 1)
			require.NoError(t, err)
		}
		time.Sleep(15 * time.Millisecond)
		require.Panics(t, func() { UserSessionTransfer(ctx, ticket) })
	}
	// An existing legacy key without expiry is rejected without changing its TTL.
	require.NoError(t, func() error { _, err := local.Set(ctx, ticket, 7); return err }())
	require.Panics(t, func() { UserSessionTransfer(ctx, ticket) })
	ttl, err := local.Do(ctx, "PTTL", ticket)
	require.NoError(t, err)
	require.EqualValues(t, -1, ttl.Int64())
}
