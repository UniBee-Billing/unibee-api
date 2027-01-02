package merchant

import (
	"context"
	_interface "unibee/internal/interface/context"
	"unibee/internal/logic/jwt"
	"unibee/utility"
)

func requireMerchantOwner(ctx context.Context) {
	data := _interface.Context().Get(ctx)
	utility.Assert(data != nil && !data.IsOpenApiCall && data.MerchantId > 0 &&
		data.MerchantMember != nil && data.MerchantMember.IsOwner &&
		data.MerchantMember.MerchantId == data.MerchantId, "Only merchant Owner can perform this operation")
}

// requireOwnerOrSecurityAdminPortalSession restricts sensitive webhook writes to
// the merchant Owner, and requires the portal session token to be sent explicitly
// in the Authorization header rather than implicitly via a browser session cookie.
func requireOwnerOrSecurityAdminPortalSession(ctx context.Context) {
	requireMerchantOwner(ctx)
	caller := _interface.Context().Get(ctx)
	token := jwt.PortalTokenFromAuthorization(caller.Authorization)
	utility.Assert(token != "" && token == caller.MerchantMember.Token,
		"Owner portal session must be sent in the Authorization header")
}
