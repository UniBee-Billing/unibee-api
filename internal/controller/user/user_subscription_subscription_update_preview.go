package user

import (
	"context"
	"unibee/api/bean"
	"unibee/api/user/subscription"
	"unibee/internal/logic/subscription/service"
	"unibee/utility"
)

func (c *ControllerSubscription) UpdatePreview(ctx context.Context, req *subscription.UpdatePreviewReq) (res *subscription.UpdatePreviewRes, err error) {
	utility.Assert(req != nil, "req not found")
	utility.Assert(req.NewPlanId > 0, "PlanId invalid")
	utility.Assert(len(req.SubscriptionId) > 0, "SubscriptionId invalid")
	utility.Assert(req.EffectImmediate == 0, "EffectImmediate not support in user_portal")
	assertCurrentUserSubscription(ctx, req.SubscriptionId)
	prepare, err := service.SubscriptionUpdatePreview(ctx, &service.UpdatePreviewInternalReq{
		SubscriptionId:         req.SubscriptionId,
		NewPlanId:              req.NewPlanId,
		Quantity:               req.Quantity,
		GatewayId:              req.GatewayId,
		EffectImmediate:        req.EffectImmediate,
		AddonParams:            req.AddonParams,
		DiscountCode:           req.DiscountCode,
		ApplyPromoCredit:       req.ApplyPromoCredit,
		ApplyPromoCreditAmount: req.ApplyPromoCreditAmount,
	}, 0, 0)
	if err != nil {
		return nil, err
	}
	return &subscription.UpdatePreviewRes{
		OriginAmount:      prepare.OriginAmount,
		TotalAmount:       prepare.TotalAmount,
		DiscountAmount:    prepare.DiscountAmount,
		Currency:          prepare.Currency,
		Invoice:           prepare.Invoice,
		NextPeriodInvoice: prepare.NextPeriodInvoice,
		ProrationDate:     prepare.ProrationDate,
		Discount:          bean.PublicDiscountFromMerchantDiscountCode(prepare.Discount),
		DiscountMessage:   prepare.DiscountMessage,
		ApplyPromoCredit:  prepare.ApplyPromoCredit,
	}, nil
}
