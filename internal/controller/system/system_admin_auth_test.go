package system

import (
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/stretchr/testify/require"
)

func TestSecuritySystemAdminHeaderAuthOverHTTP(t *testing.T) {
	t.Setenv("SYSTEM_ADMIN_PASSWORD", "test-admin-only")
	s := g.Server(t.Name())
	s.SetAddr("127.0.0.1:0")
	s.SetDumpRouterMap(false)
	s.BindHandler("/guard", func(r *ghttp.Request) { assertSystemAdmin(r.Context()); r.Response.Write("allowed") })
	require.NoError(t, s.Start())
	t.Cleanup(func() { require.NoError(t, s.Shutdown()) })
	client := &http.Client{Timeout: 3 * time.Second}
	for _, tt := range []struct {
		name, header, query string
		status              int
	}{
		{"missing", "", "", 403},
		{"wrong", "wrong", "", 403},
		{"legacy query credential", "", "?systemAdminPassword=test-admin-only", 200},
		{"valid header", "test-admin-only", "", 200},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/guard%s", s.GetListenedPort(), tt.query), nil)
			require.NoError(t, err)
			req.Header.Set("System-Admin-Password", tt.header)
			response, err := client.Do(req)
			require.NoError(t, err)
			defer response.Body.Close()
			body, err := io.ReadAll(response.Body)
			require.NoError(t, err)
			require.Equal(t, tt.status, response.StatusCode)
			if tt.status == 403 {
				require.NotContains(t, string(body), "allowed")
			}
		})
	}
	t.Setenv("SYSTEM_ADMIN_PASSWORD", "")
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/guard", s.GetListenedPort()), nil)
	require.NoError(t, err)
	req.Header.Set("System-Admin-Password", "test-admin-only")
	response, err := client.Do(req)
	require.NoError(t, err)
	response.Body.Close()
	require.Equal(t, 403, response.StatusCode)
}
