package merchant

import (
	"context"

	_interface "unibee/internal/interface/context"
	entity "unibee/internal/model/entity/default"
	"unibee/internal/query"
	"unibee/utility"
)

// requireMerchantUser rejects a missing user and a user owned by another
// merchant with the same message, so the caller cannot tell them apart.
func requireMerchantUser(ctx context.Context, userId uint64) {
	one := query.GetUserAccountById(ctx, userId)
	utility.Assert(one != nil && one.MerchantId == _interface.GetMerchantId(ctx), "user not found")
}

// requireMerchantPayment rejects a missing payment and a payment owned by
// another merchant with the same message.
func requireMerchantPayment(ctx context.Context, paymentId string) {
	one := query.GetPaymentByPaymentId(ctx, paymentId)
	utility.Assert(one != nil && one.MerchantId == _interface.GetMerchantId(ctx), "payment not found")
}

// requireMerchantMemberRecord rejects a missing member and a member of another
// merchant with the same message.
func requireMerchantMemberRecord(ctx context.Context, one *entity.MerchantMember) {
	utility.Assert(one != nil && one.MerchantId == _interface.GetMerchantId(ctx), "member not found")
}

// requireMerchantPlan rejects a missing plan and a plan owned by another
// merchant with the same message.
func requireMerchantPlan(ctx context.Context, planId uint64) {
	one := query.GetPlanById(ctx, planId)
	utility.Assert(one != nil && one.MerchantId == _interface.GetMerchantId(ctx), "plan not found")
}

// requireMerchantWebhookLog rejects a missing webhook log and a log owned by
// another merchant with the same message.
func requireMerchantWebhookLog(ctx context.Context, one *entity.MerchantWebhookLog) {
	utility.Assert(one != nil && one.MerchantId == _interface.GetMerchantId(ctx), "webhook log not found")
}

// requireMerchantVatHistory rejects a missing VAT validation history and a
// history owned by another merchant with the same message.
func requireMerchantVatHistory(ctx context.Context, one *entity.MerchantVatNumberVerifyHistory) {
	utility.Assert(one != nil && one.MerchantId == _interface.GetMerchantId(ctx), "Invalid History Id")
}
