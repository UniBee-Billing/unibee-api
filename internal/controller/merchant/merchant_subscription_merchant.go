package merchant

import (
	"context"

	"unibee/api/bean/detail"
	_interface "unibee/internal/interface/context"
	"unibee/internal/query"
	"unibee/utility"
)

// requireMerchantSubscription rejects a missing subscription and a subscription
// owned by another merchant with the same message, so the caller cannot tell them apart.
func requireMerchantSubscription(ctx context.Context, subscriptionId string) {
	one := query.GetSubscriptionBySubscriptionId(ctx, subscriptionId)
	utility.Assert(one != nil && one.MerchantId == _interface.GetMerchantId(ctx), "subscription not found")
}

// pendingUpdateVisibleToMerchant hides a missing pending update and one owned by
// another merchant the same way: both come back as no row.
func pendingUpdateVisibleToMerchant(ctx context.Context, one *detail.SubscriptionPendingUpdateDetail) *detail.SubscriptionPendingUpdateDetail {
	if one == nil || one.MerchantId != _interface.GetMerchantId(ctx) {
		return nil
	}
	return one
}
