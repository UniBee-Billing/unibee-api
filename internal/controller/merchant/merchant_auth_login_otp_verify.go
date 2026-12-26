package merchant

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"unibee/api/bean/detail"
	_interface "unibee/internal/interface/context"
	"unibee/internal/logic/jwt"
	"unibee/internal/logic/otp"
	"unibee/internal/logic/totp/client_activity"
	entity "unibee/internal/model/entity/default"
	"unibee/internal/query"
	"unibee/utility"

	"unibee/api/merchant/auth"
)

func (c *ControllerAuth) LoginOtpVerify(ctx context.Context, req *auth.LoginOtpVerifyReq) (res *auth.LoginOtpVerifyRes, err error) {
	var newOne *entity.MerchantMember
	newOne = query.GetMerchantMemberByEmail(ctx, req.Email)
	utility.Assert(newOne != nil, "Login Failed")
	utility.Assert(newOne.Status != 2, "Your account has been suspended. Please contact billing admin for further assistance.")
	utility.Assert(newOne.TotpValidatorType == 0, "Please login via 2FA")
	otp.VerifyAndConsumeOrAssert(ctx, otp.Key(otp.FlowMerchantLogin, 0, req.Email), req.VerificationCode)

	token, err := jwt.CreateMemberPortalToken(ctx, jwt.TOKENTYPEMERCHANTMember, newOne.MerchantId, newOne.Id, req.Email)
	utility.AssertError(err, "Server Error")
	utility.Assert(jwt.PutAuthTokenToCache(ctx, token, fmt.Sprintf("MerchantMember#%d", newOne.Id)), "Cache Error")
	g.RequestFromCtx(ctx).Cookie.Set(jwt.MERCHANT_TYPE_TOKEN_COOKIE_KEY, token)
	jwt.AppendRequestCookieWithToken(ctx, token)
	client_activity.UpdateClientIdentityLoginTime(ctx, _interface.Context().Get(ctx).ClientIdentity)
	return &auth.LoginOtpVerifyRes{MerchantMember: detail.ConvertMemberToDetail(ctx, newOne), Token: token}, nil
}
