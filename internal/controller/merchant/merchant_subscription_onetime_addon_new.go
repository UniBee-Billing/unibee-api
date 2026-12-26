package merchant

import (
	"context"
	"fmt"
	_interface "unibee/internal/interface/context"
	"unibee/internal/logic/subscription/onetime"
	"unibee/internal/query"
	"unibee/utility"

	"unibee/api/merchant/subscription"
)

func (c *ControllerSubscription) OnetimeAddonNew(ctx context.Context, req *subscription.OnetimeAddonNewReq) (res *subscription.OnetimeAddonNewRes, err error) {
	if len(req.SubscriptionId) > 0 {
		requireMerchantSubscription(ctx, req.SubscriptionId)
	} else {
		requireMerchantUser(ctx, req.UserId)
		utility.Assert(req.UserId > 0, "one of SubscriptionId and UserId should provide")
		utility.Assert(req.AddonId > 0, "addonId should provide while SubscriptionId is blank")
		requireMerchantPlan(ctx, req.AddonId)
		plan := query.GetPlanById(ctx, req.AddonId)
		utility.Assert(plan != nil, fmt.Sprintf("addon not found:%v", req.AddonId))
		one := query.GetLatestSubscriptionByUserId(ctx, req.UserId, _interface.GetMerchantId(ctx), plan.ProductId)
		utility.Assert(one != nil, "no subscription found")
		req.SubscriptionId = one.SubscriptionId
	}
	result, err := onetime.CreateSubOneTimeAddon(ctx, &onetime.SubscriptionCreateOnetimeAddonInternalReq{
		MerchantId:             _interface.GetMerchantId(ctx),
		SubscriptionId:         req.SubscriptionId,
		AddonId:                req.AddonId,
		Currency:               req.Currency,
		Quantity:               req.Quantity,
		ReturnUrl:              req.ReturnUrl,
		CancelUrl:              req.CancelUrl,
		Metadata:               req.Metadata,
		DiscountCode:           req.DiscountCode,
		DiscountAmount:         req.DiscountAmount,
		DiscountPercentage:     req.DiscountPercentage,
		TaxPercentage:          req.TaxPercentage,
		GatewayId:              req.GatewayId,
		GatewayPaymentType:     req.GatewayPaymentType,
		ApplyPromoCredit:       req.ApplyPromoCredit,
		ApplyPromoCreditAmount: req.ApplyPromoCreditAmount,
	})
	if err != nil {
		return nil, err
	}
	return &subscription.OnetimeAddonNewRes{
		SubscriptionOnetimeAddon: result.SubscriptionOnetimeAddon,
		Paid:                     result.Paid,
		Link:                     result.Link,
		Invoice:                  result.Invoice,
	}, nil
}
