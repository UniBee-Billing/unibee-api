package user

import (
	"context"
	"github.com/gogf/gf/v2/os/gtime"
	"unibee/api/bean"
	"unibee/internal/cmd/i18n"
	"unibee/internal/consts"
	_interface "unibee/internal/interface/context"
	discount2 "unibee/internal/logic/discount"
	"unibee/internal/logic/subscription/service"
	"unibee/internal/query"
	"unibee/utility"

	"unibee/api/user/plan"
)

func (c *ControllerPlan) CodeApplyPreview(ctx context.Context, req *plan.CodeApplyPreviewReq) (res *plan.CodeApplyPreviewRes, err error) {
	if req.PlanId == 0 && len(req.ExternalPlanId) > 0 {
		one := query.GetPlanByExternalPlanId(ctx, _interface.GetMerchantId(ctx), req.ExternalPlanId)
		if one != nil {
			req.PlanId = int64(one.Id)
		}
	}
	utility.Assert(req.PlanId > 0, "Invalid planId")
	one := query.GetPlanById(ctx, uint64(req.PlanId))
	utility.Assert(one != nil, "Plan Not Found")
	utility.Assert(one.MerchantId == _interface.GetMerchantId(ctx), "wrong merchant account")
	utility.Assert(one.Status == consts.PlanStatusActive, "Plan Not Active")
	utility.Assert(one.Type == consts.PlanTypeMain, "Not Main Plan")
	utility.Assert(len(req.Code) > 0, "Invalid Code")
	currency := one.Currency
	if len(req.Currency) > 0 {
		currency = req.Currency
	}
	oneDiscount := query.GetDiscountByCode(ctx, one.MerchantId, req.Code)
	if oneDiscount == nil {
		return &plan.CodeApplyPreviewRes{
			Valid:          false,
			DiscountAmount: 0,
			DiscountCode:   bean.PublicDiscountFromMerchantDiscountCode(nil),
			FailureReason:  i18n.LocalizationFormat(ctx, "{#DiscountCodeInvalid}"),
		}, nil
	}
	//utility.Assert(oneDiscount != nil, i18n.LocalizationFormat(ctx, "{#DiscountCodeInvalid}"))
	isUpgrade := true
	if req.IsUpgrade != nil {
		isUpgrade = *req.IsUpgrade
	}
	isChangeToLongPlan := true
	if req.IsChangeToLongPlan != nil {
		isChangeToLongPlan = *req.IsChangeToLongPlan
	}
	isChangeToSameIntervalPlan := true
	if req.IsChangeToSameIntervalPlan != nil {
		isChangeToSameIntervalPlan = *req.IsChangeToSameIntervalPlan
	}
	canApply, _, message := discount2.UserDiscountApplyPreview(ctx, &discount2.UserDiscountApplyReq{
		MerchantId:                 one.MerchantId,
		PLanId:                     uint64(req.PlanId),
		DiscountCode:               req.Code,
		Currency:                   currency,
		TimeNow:                    gtime.Now().Timestamp(),
		IsUpgrade:                  isUpgrade,
		IsChangeToSameIntervalPlan: isChangeToSameIntervalPlan,
		IsChangeToLongPlan:         isChangeToLongPlan,
		IsRenew:                    false,
		IsNewUser:                  service.IsNewSubscriptionUser(ctx, _interface.GetMerchantId(ctx), _interface.Context().Get(ctx).User.Email),
	})
	discountAmount := utility.MinInt64(discount2.ComputeDiscountAmount(ctx, query.GetDiscountByCode(ctx, one.MerchantId, req.Code), one.CurrencyAmount(ctx, currency), currency, gtime.Now().Timestamp()), one.CurrencyAmount(ctx, currency))
	return &plan.CodeApplyPreviewRes{
		Valid:          canApply,
		DiscountAmount: discountAmount,
		DiscountCode:   bean.PublicDiscountFromMerchantDiscountCode(bean.SimplifyMerchantDiscountCodeWithTargetCurrency(ctx, oneDiscount, currency)),
		FailureReason:  message,
	}, nil
}
