package user

import (
	"context"
	"unibee/api/user/auth"
	_interface "unibee/internal/interface/context"
	"unibee/internal/logic/otp"
	auth2 "unibee/internal/logic/user"
)

func (c *ControllerAuth) PasswordForgetOtpVerify(ctx context.Context, req *auth.PasswordForgetOtpVerifyReq) (res *auth.PasswordForgetOtpVerifyRes, err error) {
	otp.VerifyAndConsumeOrAssert(
		ctx,
		otp.Key(otp.FlowUserPasswordForget, _interface.GetMerchantId(ctx), req.Email),
		req.VerificationCode,
	)

	auth2.ChangeUserPasswordWithOutOldVerify(ctx, _interface.GetMerchantId(ctx), req.Email, req.NewPassword)

	return &auth.PasswordForgetOtpVerifyRes{}, nil
}
