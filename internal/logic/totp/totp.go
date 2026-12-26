package totp

import (
	"context"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"strings"
	"time"
	"unibee/internal/cmd/config"
	"unibee/internal/logic/merchant_config"
	"unibee/internal/logic/merchant_config/update"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

const (
	KeyMerchantTotpGlobalStatus = "KEY_MERCHANT_TOTP_GLOBAL_STATUS"
	TotpTypeGeneral             = 1 //Google Authenticator | Microsoft Authenticator | Authy | 1Password / LastPass | FreeOTP | Other TOTP
)

func GetMerchantTotpGlobalConfig(ctx context.Context, merchantId uint64) bool {
	keyConfig := merchant_config.GetMerchantConfig(ctx, merchantId, KeyMerchantTotpGlobalStatus)
	if keyConfig != nil {
		value := keyConfig.ConfigValue
		if value == "true" {
			return true
		}
	}
	return false
}

func UpdateMerchantTotpGlobalConfig(ctx context.Context, merchantId uint64, activate bool) {
	if activate {
		_ = update.SetMerchantConfig(ctx, merchantId, KeyMerchantTotpGlobalStatus, "true")
	} else {
		_ = update.SetMerchantConfig(ctx, merchantId, KeyMerchantTotpGlobalStatus, "false")
	}
}

func GetMerchantMemberTotpSecret(ctx context.Context, totpType int, email string) (secret string, url string, err error) {
	issuer := fmt.Sprintf("UniBee (%s)", email)
	if strings.Contains(config.GetConfigInstance().Server.GetServerPath(), "beta") {
		issuer = fmt.Sprintf("UniBee-beta (%s)", email)
	} else if !config.GetConfigInstance().IsProd() {
		issuer = fmt.Sprintf("UniBee-%s (%s)", config.GetConfigInstance().Env, email)
	}
	if totpType > 0 {
		key, err := totp.Generate(totp.GenerateOpts{
			Issuer:      issuer, // Application Name
			AccountName: email,  // Account
		})
		if err != nil {
			return "", "", err
		}
		secret = key.Secret()
		url = key.URL()
	} else {
		return "", "", errors.New("2FA type not supported")
	}
	g.Log().Debugf(ctx, "2FA enrollment secret generated for type %d", totpType)
	return secret, url, nil
}

func ValidateMerchantMemberTotp(ctx context.Context, member *entity.MerchantMember, code, clientIdentity string) bool {
	utility.Assert(member != nil && member.Id > 0, "member not found")
	enforceMerchantMemberTotpLimit(ctx, member, false)
	valid := validateTotpCode(member.TotpValidatorType, member.TotpValidatorSecret, code)
	enforceMerchantMemberTotpLimit(ctx, member, !valid)
	if valid {
		SaveClientIdentity(ctx, member.Email, clientIdentity)
	}
	return valid
}
func ValidateMerchantMemberTotpEnrollment(ctx context.Context, totpType int, email, secret, code string) bool {
	return validateTotpCode(totpType, secret, code)
}
func validateTotpCode(totpType int, secret, code string) bool {
	if secret == "" || code == "" {
		return false
	}
	if !config.GetConfigInstance().IsProd() && code == "666666" {
		return true
	}
	if totpType != TotpTypeGeneral {
		return false
	}
	valid, err := totp.ValidateCustom(code, secret, time.Now(), totp.ValidateOpts{Period: 30, Skew: 1, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
	return err == nil && valid
}
