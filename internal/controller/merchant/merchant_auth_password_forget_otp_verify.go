package merchant

import (
	"context"
	"unibee/api/merchant/auth"
	auth2 "unibee/internal/logic/member"
	"unibee/internal/logic/otp"
	entity "unibee/internal/model/entity/default"
	"unibee/internal/query"
	"unibee/utility"
)

func (c *ControllerAuth) PasswordForgetOtpVerify(ctx context.Context, req *auth.PasswordForgetOtpVerifyReq) (res *auth.PasswordForgetOtpVerifyRes, err error) {
	var newOne *entity.MerchantMember
	newOne = query.GetMerchantMemberByEmail(ctx, req.Email)
	utility.Assert(newOne != nil, "Member Not Found")

	otp.VerifyAndConsumeOrAssert(
		ctx,
		otp.Key(otp.FlowMerchantPasswordForget, newOne.MerchantId, req.Email),
		req.VerificationCode,
	)

	auth2.ChangeMerchantMemberPasswordWithOutOldVerify(ctx, req.Email, req.NewPassword)
	return &auth.PasswordForgetOtpVerifyRes{}, nil
}
