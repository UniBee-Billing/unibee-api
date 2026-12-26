package middleware

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/stretchr/testify/require"
	"unibee/internal/cmd/config"
	_ "unibee/internal/logic/context"
	"unibee/internal/securitytest"
)

func TestSecurityConfiguredCORSMatchesInternalOriginPolicy(t *testing.T) {
	t.Setenv("CORS_ALLOW_ORIGINS", "https://portal.example.test")
	s := g.Server(t.Name())
	s.SetAddr("127.0.0.1:0")
	s.SetDumpRouterMap(false)
	s.BindHandler("/cors", func(r *ghttp.Request) { applyConfiguredCORS(r); r.Response.Write("handler-ran") })
	require.NoError(t, s.Start())
	t.Cleanup(func() { require.NoError(t, s.Shutdown()) })
	for _, tt := range []struct {
		origin string
		status int
	}{{"https://portal.example.test", 200}, {"https://untrusted.example.test", 200}, {"", 200}} {
		req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/cors", s.GetListenedPort()), nil)
		require.NoError(t, err)
		req.Header.Set("Origin", tt.origin)
		response, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		response.Body.Close()
		require.Equal(t, tt.status, response.StatusCode)
		if tt.origin == "https://portal.example.test" {
			require.Equal(t, tt.origin, response.Header.Get("Access-Control-Allow-Origin"))
		} else {
			require.Empty(t, response.Header.Get("Access-Control-Allow-Origin"))
		}
	}
	require.Equal(t, "https://portal.example.test", config.GetConfigInstance().AllowedCORSOrigins())
}

func TestSecurityPublicIPLimitMatchesInternalPolicy(t *testing.T) {
	client := securitytest.Redis(t)
	ctx := context.Background()
	// Preseed near the threshold so the HTTP check is independent of request speed.
	require.NoError(t, client.Set(ctx, "UniBee#IP#RateLimit#8.8.8.8", 100, time.Minute).Err())
	s := g.Server(t.Name())
	s.SetAddr("127.0.0.1:0")
	s.SetDumpRouterMap(false)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(New().PublicIPRateLimit)
		group.GET("/rate", func(r *ghttp.Request) { r.Response.Write("allowed") })
	})
	require.NoError(t, s.Start())
	t.Cleanup(func() { require.NoError(t, s.Shutdown()) })
	url := fmt.Sprintf("http://127.0.0.1:%d/rate", s.GetListenedPort())
	req, err := http.NewRequest(http.MethodGet, url, nil)
	require.NoError(t, err)
	req.Header.Set("X-Forwarded-For", "8.8.8.8")
	response, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	response.Body.Close()
	require.Equal(t, 429, response.StatusCode)
	require.NoError(t, client.Del(ctx, "UniBee#IP#RateLimit#8.8.8.8").Err())
	response, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	response.Body.Close()
	require.Equal(t, 200, response.StatusCode)
	// Private IP traffic bypasses this limiter.
	response, err = http.Get(url)
	require.NoError(t, err)
	response.Body.Close()
	require.Equal(t, 200, response.StatusCode)
	count, err := client.Exists(ctx, "UniBee#IP#RateLimit#127.0.0.1").Result()
	require.NoError(t, err)
	require.Zero(t, count)
}
