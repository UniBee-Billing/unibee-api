package system

import (
	"context"
	"crypto/subtle"
	"net/http"

	"github.com/gogf/gf/v2/frame/g"
	"unibee/internal/cmd/config"
	"unibee/utility"
)

// assertSystemAdmin verifies the deployment credential for system operations.
// It accepts the header and the legacy request parameter.
func assertSystemAdmin(ctx context.Context) {
	r := g.RequestFromCtx(ctx)
	utility.Assert(r != nil, "Invalid system admin credential")
	expected := config.SystemAdminCredential()
	provided := r.Header.Get("System-Admin-Password")
	if provided == "" {
		provided = r.Get("systemAdminPassword").String()
	}
	if expected == "" || provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
		r.Response.WriteStatus(http.StatusForbidden, "Forbidden")
		r.ExitAll()
	}
}
