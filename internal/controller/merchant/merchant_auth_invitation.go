package merchant

import (
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

// assertMemberCanInitializeInvitation checks invitation state without consuming it.
func assertMemberCanInitializeInvitation(member *entity.MerchantMember, setupToken string) {
	utility.Assert(member != nil, "Member Not Found")
	utility.Assert(len(setupToken) > 0 && len(member.TotpValidatorSecret) > 0, "Invalid setupToken")
	utility.Assert(member.IsDeleted == 0, "Member Not Found")
	utility.Assert(member.Status != 2, "Your account has been suspended. Please contact billing admin for further assistance.")
	utility.Assert(member.TotpValidatorType == 0, "Invitation setup is not available after 2FA is enabled")
}
