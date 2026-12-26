package merchant

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"unibee/api/bean"
	_interface "unibee/internal/interface/context"
	"unibee/internal/logic/jwt"
	"unibee/utility"
)

const skipUserPortalTokenContextKey = "skipUserPortalToken"

func MarkSkipUserPortalToken(ctx context.Context) {
	data := _interface.Context().Get(ctx)
	utility.Assert(data != nil, "Invalid request context")
	if data.Data == nil {
		data.Data = make(g.Map)
	}
	data.Data[skipUserPortalTokenContextKey] = true
}
func shouldIssueUserPortalToken(ctx context.Context) bool {
	data := _interface.Context().Get(ctx)
	if data == nil {
		return false
	}
	skip, _ := data.Data[skipUserPortalTokenContextKey].(bool)
	return !skip
}
func issueUserPortalToken(ctx context.Context, user *bean.UserAccount) string {
	if !shouldIssueUserPortalToken(ctx) {
		return ""
	}
	utility.Assert(user != nil, "user not found")
	token, err := jwt.CreatePortalToken(jwt.TOKENTYPEUSER, user.MerchantId, user.Id, user.Email, user.Language)
	utility.AssertError(err, "Server Error")
	utility.Assert(jwt.PutAuthTokenToCacheWithExpire(ctx, token, fmt.Sprintf("User#%d", user.Id), 86400), "Cache Error")
	jwt.AppendRequestCookieWithToken(ctx, token)
	return token
}
