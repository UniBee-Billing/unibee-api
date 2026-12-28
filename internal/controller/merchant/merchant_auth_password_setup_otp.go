package merchant

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"unibee/api/bean/detail"
	_interface "unibee/internal/interface/context"
	"unibee/internal/logic/jwt"
	"unibee/internal/logic/operation_log"
	"unibee/internal/logic/totp/client_activity"
	"unibee/internal/query"
	"unibee/utility"

	"unibee/api/merchant/auth"
)

func (c *ControllerAuth) PasswordSetupOtp(ctx context.Context, req *auth.PasswordSetupOtpReq) (res *auth.PasswordSetupOtpRes, err error) {
	merchantMember := query.GetMerchantMemberByEmail(ctx, req.Email)
	utility.Assert(merchantMember != nil, "User Not Found")
	utility.Assert(merchantMember.TotpValidatorSecret == req.SetupToken, "Invalid setupToken")
	assertMemberCanInitializeInvitation(merchantMember, req.SetupToken)
	updated, err := trySetInvitationPassword(ctx, merchantMember, req.SetupToken, req.NewPassword)
	if err != nil || updated {
		operation_log.AppendOptLog(ctx, &operation_log.OptLogRequest{
			MerchantId: merchantMember.MerchantId,
			Target:     fmt.Sprintf("Member(%v)", merchantMember.Id),
			Content:    "ChangePasswordByVerifyCode",
		}, err)
	}
	utility.AssertError(err, "setup failed")
	utility.Assert(updated, "Invalid setupToken")
	g.Log().Infof(ctx, "MemberAuth_Email:%s ChangeMerchantMemberPasswordWithOutOldVerify", merchantMember.Email)
	// 9. Generate system JWT token
	token, err := jwt.CreateMemberPortalToken(ctx, jwt.TOKENTYPEMERCHANTMember, merchantMember.MerchantId, merchantMember.Id, merchantMember.Email)
	utility.AssertError(err, "Server Error")
	utility.Assert(jwt.PutAuthTokenToCache(ctx, token, fmt.Sprintf("MerchantMember#%d", merchantMember.Id)), "Cache Error")

	// 10. Set cookies
	g.RequestFromCtx(ctx).Cookie.Set(jwt.MERCHANT_TYPE_TOKEN_COOKIE_KEY, token)
	jwt.AppendRequestCookieWithToken(ctx, token)
	client_activity.UpdateClientIdentityLoginTime(ctx, _interface.Context().Get(ctx).ClientIdentity)
	return &auth.PasswordSetupOtpRes{MerchantMember: detail.ConvertMemberToDetail(ctx, merchantMember), Token: token}, nil
}
