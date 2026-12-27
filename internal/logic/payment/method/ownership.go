package method

import (
	"context"

	entity "unibee/internal/model/entity/default"
	"unibee/internal/query"
	"unibee/utility"
)

func assertPaymentMethodUser(ctx context.Context, merchantId, userId uint64) *entity.UserAccount {
	// Merchant payment-scoped requests may omit the user id.
	if userId == 0 {
		return nil
	}
	user := query.GetUserAccountById(ctx, userId)
	utility.Assert(user != nil && user.MerchantId == merchantId, "user not found")
	return user
}

func assertPaymentMethodPaymentOwner(payment *entity.Payment, merchantId, userId, gatewayId uint64) {
	// Preserve the existing fallback when an optional payment id was not found.
	if payment == nil {
		return
	}
	utility.Assert(payment.MerchantId == merchantId && payment.GatewayId == gatewayId &&
		(userId == 0 || payment.UserId == userId), "payment not found")
}
