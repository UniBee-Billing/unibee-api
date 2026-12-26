package bean

// PublicDiscount is the trimmed, display-only view of an applied discount code.
//
// It is shared by the public checkout and the authenticated user portal. It exposes
// only non-sensitive display values and drops every merchant-internal coupon rule
// carried by MerchantDiscountCode (id, merchantId, name, code, status, metadata,
// planIds, planApplyGroup/planApplyType, userLimit/userScope, upgrade flags, quantity,
// advance, validity window, etc.). Consumers only need presence plus these display fields.
type PublicDiscount struct {
	DiscountType       int    `json:"discountType" dc:"1-percentage, 2-fixed_amount."`
	DiscountAmount     int64  `json:"discountAmount" dc:"Configured discount amount, available when discountType is fixed_amount, minor units."`
	DiscountPercentage int64  `json:"discountPercentage" dc:"Configured discount percentage, 100 = 1%, available when discountType is percentage."`
	Currency           string `json:"currency" dc:"Discount currency, available when discountType is fixed_amount."`
	CycleLimit         int    `json:"cycleLimit" dc:"Subscription cycle count limit for this discount, 0 = no limit."`
}

// PublicDiscountFromMerchantDiscountCode trims a MerchantDiscountCode into the public view.
func PublicDiscountFromMerchantDiscountCode(one *MerchantDiscountCode) *PublicDiscount {
	if one == nil {
		return nil
	}
	return &PublicDiscount{
		DiscountType:       one.DiscountType,
		DiscountAmount:     one.DiscountAmount,
		DiscountPercentage: one.DiscountPercentage,
		Currency:           one.Currency,
		CycleLimit:         one.CycleLimit,
	}
}
