package user

import (
	"context"
	"unibee/api/bean"
	"unibee/api/user/auth"
	_interface "unibee/internal/interface/context"
	auth2 "unibee/internal/logic/user"
	"unibee/utility"
)

func (c *ControllerAuth) Login(ctx context.Context, req *auth.LoginReq) (res *auth.LoginRes, err error) {
	utility.Assert(req.Email != "", "Email Cannot Be Empty")
	utility.Assert(req.Password != "", "Password Cannot Be Empty")
	one, token := auth2.PasswordLogin(ctx, _interface.GetMerchantId(ctx), req.Email, req.Password)
	utility.Assert(one.Status != 2, "Your account has been suspended. Please contact billing admin for further assistance.")
	//g.RequestFromCtx(ctx).Cookie.Set(jwt.USER_TYPE_TOKEN_COOKIE_KEY, token)
	//jwt.AppendRequestCookieWithToken(ctx, token)
	return &auth.LoginRes{User: bean.SimplifyUserAccountWithMetadataMask(one), Token: token}, nil
}
