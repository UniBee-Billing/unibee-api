package merchant

import (
	"context"
	"fmt"
	"unibee/api/bean"
	"unibee/api/merchant/auth"
	"unibee/internal/cmd/i18n"
	"unibee/internal/logic/email"
	"unibee/internal/logic/otp"
	"unibee/internal/logic/platform"
	"unibee/internal/query"
	"unibee/utility"
)

func (c *ControllerAuth) LoginOtp(ctx context.Context, req *auth.LoginOtpReq) (res *auth.LoginOtpRes, err error) {
	redisKey := fmt.Sprintf("MerchantAuth-Login-Email:%s", req.Email)

	if !utility.TryLock(ctx, redisKey, 10) {
		utility.Assert(false, i18n.LocalizationFormat(ctx, "{#ClickTooFast}"))
	}

	merchantMember := query.GetMerchantMemberByEmail(ctx, req.Email)
	utility.Assert(merchantMember != nil, "merchant member not found")
	utility.Assert(merchantMember.Status != 2, "Your account has been suspended. Please contact billing admin for further assistance.")
	utility.Assert(merchantMember.TotpValidatorType == 0, "Please login via 2FA")

	verificationCode := utility.GenerateRandomCode(6)
	err = otp.Store(ctx, otp.Key(otp.FlowMerchantLogin, merchantMember.MerchantId, req.Email), verificationCode)
	utility.AssertError(err, "Server Error")

	_, emailGatewayKey := email.GetDefaultMerchantEmailConfig(ctx, merchantMember.MerchantId)
	if len(emailGatewayKey) > 0 {
		err = email.SendTemplateEmail(ctx, merchantMember.MerchantId, req.Email, "", "", email.TemplateMerchantOTPLogin, "", &bean.EmailTemplateVariable{
			UserName:         merchantMember.FirstName + " " + merchantMember.LastName,
			CodeExpireMinute: "3",
			Code:             verificationCode,
		})
	} else {
		merchant := query.GetMerchantById(ctx, merchantMember.MerchantId)
		utility.Assert(merchant != nil, "merchant not found")
		ownerEmail := merchant.Email
		ownerMember := query.GetMerchantOwnerMember(ctx, merchant.Id)
		if ownerMember != nil {
			ownerEmail = ownerMember.Email
		}
		// send to UniBee platform api
		err = platform.SentPlatformMerchantOTP(map[string]string{
			"ownerEmail":  ownerEmail,
			"memberEmail": req.Email,
			"firstName":   merchantMember.FirstName,
			"lastName":    merchantMember.LastName,
			"code":        verificationCode,
		})
	}
	utility.AssertError(err, "Server Error")
	return &auth.LoginOtpRes{}, nil
}
