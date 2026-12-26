package user

import (
	"context"
	"fmt"
	"unibee/api/bean"
	"unibee/api/user/auth"
	_interface "unibee/internal/interface/context"
	"unibee/internal/logic/jwt"
	"unibee/internal/logic/otp"
	"unibee/utility"

	entity "unibee/internal/model/entity/default"
	"unibee/internal/query"
)

func (c *ControllerAuth) LoginOtpVerify(ctx context.Context, req *auth.LoginOtpVerifyReq) (res *auth.LoginOtpVerifyRes, err error) {
	otp.VerifyAndConsumeOrAssert(
		ctx,
		otp.Key(otp.FlowUserLogin, _interface.GetMerchantId(ctx), req.Email),
		req.VerificationCode,
	)
	var one *entity.UserAccount
	one = query.GetUserAccountByEmail(ctx, _interface.GetMerchantId(ctx), req.Email)
	utility.Assert(one != nil, "Login Failed")
	utility.Assert(one.Status != 2, "Your account has been suspended. Please contact billing admin for further assistance.")
	token, err := jwt.CreatePortalToken(jwt.TOKENTYPEUSER, one.MerchantId, one.Id, req.Email, one.Language)
	utility.AssertError(err, "Server Error")
	utility.Assert(jwt.PutAuthTokenToCache(ctx, token, fmt.Sprintf("User#%d", one.Id)), "Cache Error")
	//g.RequestFromCtx(ctx).Cookie.Set(jwt.USER_TYPE_TOKEN_COOKIE_KEY, token)
	//jwt.AppendRequestCookieWithToken(ctx, token)
	return &auth.LoginOtpVerifyRes{User: bean.SimplifyUserAccountWithMetadataMask(one), Token: token}, nil
}
