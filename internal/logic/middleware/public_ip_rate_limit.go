package middleware

import (
	"fmt"
	"github.com/gogf/gf/v2/net/ghttp"
	"net/http"
	_interface "unibee/internal/interface/context"
	"unibee/internal/logic/middleware/rate_limit"
	"unibee/utility"
)

// PublicIPRateLimit limits public IP traffic to 100 requests per second.
// Private IP traffic bypasses this limiter.
func (s *SMiddleware) PublicIPRateLimit(r *ghttp.Request) {
	ip := getClientIP(r.Request)
	if data := _interface.Context().Get(r.Context()); data != nil {
		ip = data.RemoteIP
	}
	if !utility.IsPublicIP(ip) {
		r.Middleware.Next()
		return
	}
	allowed, _ := rate_limit.CheckRateLimit(r.Context(), fmt.Sprintf("UniBee#IP#RateLimit#%s", ip), 100, 1000)
	if !allowed {
		r.Response.WriteStatus(http.StatusTooManyRequests, "Service temporarily unavailable, please try again later")
		r.ExitAll()
		return
	}
	r.Middleware.Next()
}
