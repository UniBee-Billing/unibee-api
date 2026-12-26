package merchant

import (
	"context"
	_interface "unibee/internal/interface/context"
	"unibee/utility"
)

func requireMerchantOwner(ctx context.Context) {
	data := _interface.Context().Get(ctx)
	utility.Assert(data != nil && !data.IsOpenApiCall && data.MerchantId > 0 &&
		data.MerchantMember != nil && data.MerchantMember.IsOwner &&
		data.MerchantMember.MerchantId == data.MerchantId, "Only merchant Owner can perform this operation")
}
