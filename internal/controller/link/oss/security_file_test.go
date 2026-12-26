package oss

import (
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/stretchr/testify/require"
	"net/http"
	"testing"
)

func TestSecurityPublicFileRejectsDocumentsBeforeDatabaseAccess(t *testing.T) {
	s := g.Server(t.Name())
	s.SetAddr("127.0.0.1:0")
	s.SetDumpRouterMap(false)
	s.BindHandler("/file", FileEntry)
	require.NoError(t, s.Start())
	t.Cleanup(func() { require.NoError(t, s.Shutdown()) })
	for _, name := range []string{"export.xlsx", "customers.csv", "backup.sql"} {
		response, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/file?filename=%s", s.GetListenedPort(), name))
		require.NoError(t, err)
		response.Body.Close()
		require.Equal(t, 403, response.StatusCode)
		require.Equal(t, "nosniff", response.Header.Get("X-Content-Type-Options"))
	}
}
