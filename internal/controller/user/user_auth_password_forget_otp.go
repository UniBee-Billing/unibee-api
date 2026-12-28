package user

import (
	"context"
	"unibee/api/bean"
	"unibee/api/user/auth"
	"unibee/internal/cmd/i18n"
	_interface "unibee/internal/interface/context"
	"unibee/internal/logic/email"
	"unibee/internal/logic/otp"
	"unibee/internal/query"
	"unibee/utility"
)

func (c *ControllerAuth) PasswordForgetOtp(ctx context.Context, req *auth.PasswordForgetOtpReq) (res *auth.PasswordForgetOtpRes, err error) {
	redisKey := otp.Key(otp.FlowUserPasswordForget, _interface.GetMerchantId(ctx), req.Email) + ":send"
	if !utility.TryLock(ctx, redisKey, 10) {
		utility.Assert(false, i18n.LocalizationFormat(ctx, "{#ClickTooFast}"))
	}

	user := query.GetUserAccountByEmail(ctx, _interface.GetMerchantId(ctx), req.Email)
	utility.Assert(user != nil, "user not found")
	utility.Assert(user.Status != 2, "Your account has been suspended. Please contact billing admin for further assistance.")

	verificationCode := utility.GenerateRandomCode(6)
	err = otp.Store(ctx, otp.Key(otp.FlowUserPasswordForget, user.MerchantId, req.Email), verificationCode)
	utility.AssertError(err, "Server Error")

	err = email.SendTemplateEmail(ctx, user.MerchantId, req.Email, user.TimeZone, user.Language, email.TemplateUserOTPLogin, "", &bean.EmailTemplateVariable{
		UserName:         user.FirstName + " " + user.LastName,
		CodeExpireMinute: "3",
		Code:             verificationCode,
	})
	utility.AssertError(err, "Server Error")
	return &auth.PasswordForgetOtpRes{}, nil
}
