package totp

import (
	"context"
	"testing"
	"time"

	otpcode "github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/require"
	"unibee/internal/cmd/config"
	entity "unibee/internal/model/entity/default"
	"unibee/internal/securitytest"
	"unibee/utility"
)

func TestSecurityProduction2FARejectsInvalidCodesAndEmptySecrets(t *testing.T) {
	cfg := config.GetConfigInstance()
	old := cfg.Env
	cfg.Env = "prod"
	t.Cleanup(func() { cfg.Env = old })
	require.False(t, validateTotpCode(TotpTypeGeneral, "", "666666"))
	require.False(t, validateTotpCode(TotpTypeGeneral, "JBSWY3DPEHPK3PXP", ""))
	require.False(t, validateTotpCode(0, "JBSWY3DPEHPK3PXP", "666666"))
	require.False(t, validateTotpCode(TotpTypeGeneral, "JBSWY3DPEHPK3PXP", "bad"))
}

func TestSecurity2FALimitBlocksCorrectCodeDuringCooldown(t *testing.T) {
	securitytest.Redis(t)
	ctx := context.Background()
	member := &entity.MerchantMember{Id: 7, MerchantId: 1, Email: "member@example.test", TotpValidatorType: TotpTypeGeneral, TotpValidatorSecret: "JBSWY3DPEHPK3PXP"}
	code, err := otpcode.GenerateCode(member.TotpValidatorSecret, time.Now())
	require.NoError(t, err)
	require.True(t, ValidateMerchantMemberTotp(ctx, member, code, "test-device"))
	for i := 0; i < merchantTotpFailureLimit-1; i++ {
		require.False(t, ValidateMerchantMemberTotp(ctx, member, "invalid-code", "test-device"))
	}
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"Too many 2FA attempts, please try again later", func() { ValidateMerchantMemberTotp(ctx, member, "invalid-code", "test-device") })
	require.Panics(t, func() { ValidateMerchantMemberTotp(ctx, member, code, "test-device") })
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	require.Panics(t, func() { enforceMerchantMemberTotpLimit(cancelled, &entity.MerchantMember{Id: 8, MerchantId: 1}, false) })
}
