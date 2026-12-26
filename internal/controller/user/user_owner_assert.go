package user

import (
	"context"

	_interface "unibee/internal/interface/context"
	entity "unibee/internal/model/entity/default"
	"unibee/internal/query"
	"unibee/utility"
)

// currentUserId returns the logged-in user id from the request context.
//
// IMPORTANT: these assert helpers must only be called within a user-portal API request
// scope, where the auth middleware has populated the context user. They MUST NOT be used
// inside background goroutines that carry context.Background() (or any context without the
// portal user), otherwise there is no logged-in user to scope the check against.
//
// To avoid panics from nil dereference when the context user is missing, this helper
// validates the context chain and fails with a clean business assertion instead of crashing.
func currentUserId(ctx context.Context) uint64 {
	ctxData := _interface.Context().Get(ctx)
	utility.Assert(ctxData != nil && ctxData.User != nil && ctxData.User.Id > 0, "not login")
	return ctxData.User.Id
}

func assertCurrentUserSubscription(ctx context.Context, subscriptionId string) *entity.Subscription {
	utility.Assert(len(subscriptionId) > 0, "subscriptionId not found")
	sub := query.GetSubscriptionBySubscriptionId(ctx, subscriptionId)
	utility.Assert(sub != nil, "subscription not found")
	utility.Assert(sub.MerchantId == _interface.GetMerchantId(ctx), "wrong merchant account")
	utility.Assert(sub.UserId == currentUserId(ctx), "no permission")
	return sub
}

func assertCurrentUserPayment(ctx context.Context, paymentId string) *entity.Payment {
	utility.Assert(len(paymentId) > 0, "paymentId not found")
	pay := query.GetPaymentByPaymentId(ctx, paymentId)
	utility.Assert(pay != nil, "payment not found")
	utility.Assert(pay.MerchantId == _interface.GetMerchantId(ctx), "wrong merchant account")
	utility.Assert(pay.UserId == currentUserId(ctx), "no permission")
	return pay
}

func assertCurrentMerchantGateway(ctx context.Context, gatewayId uint64) *entity.MerchantGateway {
	utility.Assert(gatewayId > 0, "gatewayId invalid")
	gateway := query.GetGatewayById(ctx, gatewayId)
	utility.Assert(gateway != nil, "gateway not found")
	utility.Assert(gateway.MerchantId == _interface.GetMerchantId(ctx), "wrong merchant account")
	return gateway
}
