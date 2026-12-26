package user

import (
	"unibee/api/bean"
	beandetail "unibee/api/bean/detail"
)

// scrubPendingUpdateMerchantMember removes merchant staff details from a pending-update
// payload before returning it to an end subscriber. The subscriber portal never consumes
// this field, and it carries operator PII and security-sensitive signals (2FA state, blank
// password flag, device IPs, roles/permissions, OAuth accounts).
func scrubPendingUpdateMerchantMember(pu *beandetail.SubscriptionPendingUpdateDetail) {
	if pu != nil {
		pu.MerchantMember = nil
		pu.Plan = bean.CustomerPlanView(pu.Plan)
		pu.UpdatePlan = bean.CustomerPlanView(pu.UpdatePlan)
		pu.Addons = bean.CustomerPlanAddonList(pu.Addons)
		pu.UpdateAddons = bean.CustomerPlanAddonList(pu.UpdateAddons)
	}
}

// scrubSubscriptionDetailMerchantMember strips merchant staff details nested inside a
// subscription detail returned to an end subscriber.
func scrubSubscriptionDetailMerchantMember(sd *beandetail.SubscriptionDetail) {
	if sd != nil {
		scrubPendingUpdateMerchantMember(sd.UnfinishedSubscriptionPendingUpdate)
		sd.Gateway = beandetail.CustomerGatewayView(sd.Gateway)
		sd.Plan = bean.CustomerPlanView(sd.Plan)
		sd.Addons = bean.CustomerPlanAddonList(sd.Addons)
		if sd.Discount != nil {
			d := sd.Discount
			sd.Discount = &bean.MerchantDiscountCode{DiscountType: d.DiscountType, DiscountAmount: d.DiscountAmount, DiscountPercentage: d.DiscountPercentage, Currency: d.Currency, CycleLimit: d.CycleLimit}
		}
	}
}
