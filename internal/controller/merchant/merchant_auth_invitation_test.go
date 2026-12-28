package merchant

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	entity "unibee/internal/model/entity/default"
)

func TestInvitationStateRejectsInactiveOrNonInvitationCredentials(t *testing.T) {
	cases := []struct {
		name    string
		member  *entity.MerchantMember
		input   string
		message string
	}{
		{"missing member", nil, "invitation", "Member Not Found"},
		{"empty request", &entity.MerchantMember{TotpValidatorSecret: "invitation"}, "", "Invalid setupToken"},
		{"empty stored credential", &entity.MerchantMember{}, "invitation", "Invalid setupToken"},
		{"both empty", &entity.MerchantMember{}, "", "Invalid setupToken"},
		{"deleted", &entity.MerchantMember{IsDeleted: 1, TotpValidatorSecret: "invitation"}, "invitation", "Member Not Found"},
		{"suspended", &entity.MerchantMember{Status: 2, TotpValidatorSecret: "invitation"}, "invitation", "suspended"},
		{"enrolled 2FA", &entity.MerchantMember{TotpValidatorType: 1, TotpValidatorSecret: "fixture-totp-secret"}, "fixture-totp-secret", "2FA"},
		{"another enrolled type", &entity.MerchantMember{TotpValidatorType: 2, TotpValidatorSecret: "fixture-totp-secret"}, "fixture-totp-secret", "2FA"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var before entity.MerchantMember
			if tc.member != nil {
				before = *tc.member
			}
			defer func() {
				err := recover()
				require.NotNil(t, err)
				require.Contains(t, fmt.Sprint(err), tc.message)
				require.NotContains(t, fmt.Sprint(err), "runtime error")
				if tc.member != nil {
					require.Equal(t, before, *tc.member)
				}
			}()
			assertMemberCanInitializeInvitation(tc.member, tc.input)
		})
	}
}

func TestInvitationStatePreservesExistingSetupCompatibility(t *testing.T) {
	cases := []struct {
		name   string
		member entity.MerchantMember
	}{
		{"old nonempty credential", entity.MerchantMember{TotpValidatorSecret: "legacy-invitation-value", CreateTime: 1}},
		{"current invitation", entity.MerchantMember{TotpValidatorSecret: "mmtpr-local-invitation-fixture"}},
		{"password set through recovery", entity.MerchantMember{TotpValidatorSecret: "invitation", Password: "existing-password-hash"}},
		{"OAuth already linked", entity.MerchantMember{TotpValidatorSecret: "invitation", AuthJs: `{"identity":"google##fixture"}`}},
		{"password and OAuth already present", entity.MerchantMember{TotpValidatorSecret: "invitation", Password: "existing-password-hash", AuthJs: `{"identity":"google##fixture"}`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := tc.member
			// Repeating this state check must not consume an OAuth invitation.
			for i := 0; i < 2; i++ {
				require.NotPanics(t, func() { assertMemberCanInitializeInvitation(&tc.member, tc.member.TotpValidatorSecret) })
				require.Equal(t, before, tc.member)
			}
		})
	}
}
