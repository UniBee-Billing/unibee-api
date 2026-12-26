package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"net/http"
	"strings"
	"unibee/internal/cmd/config"
)

func applyConfiguredCORS(r *ghttp.Request) bool {
	allowed := parseCORSAllowOrigins(config.GetConfigInstance().AllowedCORSOrigins())
	if len(allowed) == 0 {
		return false
	}
	origin := strings.TrimSpace(r.GetHeader("Origin"))
	if origin == "" {
		return true
	}
	if _, ok := allowed[origin]; !ok {
		// Omit CORS permission headers for origins outside the configured policy.
		// Normal server authentication still applies.
		return true
	}
	headers := r.Response.Header()
	headers.Set("Access-Control-Allow-Origin", origin)
	headers.Set("Access-Control-Allow-Credentials", "true")
	headers.Add("Vary", "Origin")
	headers.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
	headers.Set("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept, Authorization, X-Auth-JS-Token, X-Auth-Token, X-Requested-Merchant-Id, X-Requested-User-Id")
	if strings.EqualFold(r.Method, http.MethodOptions) {
		r.Response.WriteStatus(http.StatusNoContent)
		r.ExitAll()
	}
	return true
}
func parseCORSAllowOrigins(raw string) map[string]struct{} {
	allowed := map[string]struct{}{}
	for _, part := range strings.Split(raw, ",") {
		if origin := strings.TrimSpace(part); origin != "" {
			allowed[origin] = struct{}{}
		}
	}
	return allowed
}
