package subscription

import "unibee/api/bean"

// metadataKeyUSVATCalculateGatewayName mirrors usvat.KeyUSVATCalculateGatewayName.
// It is duplicated as a literal here on purpose so this public DTO layer stays free of
// internal/logic imports. Keep the two in sync if the source constant ever changes.

// CheckoutPreviewInvoice is the public, checkout-only view of a preview invoice.
//
// It deliberately omits bean.Invoice internals (gateway/payment ids, payment method id,
// credit accounts, promo credit transaction, plan snapshot, user id, invoice/payment links,
// raw metadata, etc.).
//
// invoice.lines is dropped entirely: the hosted checkout never renders preview line items,
// and lines are the single heaviest disclosure source on bean.Invoice (each line embeds a
// full plan, metric limit/charge configs and US tax addresses). If a future checkout UI ever
// needs to render line items, add a dedicated trimmed line type here rather than leaking
// bean.InvoiceItemSimplify.
type CheckoutPreviewInvoice struct {
	OriginAmount                   int64  `json:"originAmount" dc:"Original invoice amount before discounts, minor units."`
	TotalAmount                    int64  `json:"totalAmount" dc:"Final payable amount including tax and after discounts, minor units."`
	DiscountAmount                 int64  `json:"discountAmount" dc:"Actual discount deduction applied to this invoice, minor units."`
	SubscriptionAmountExcludingTax int64  `json:"subscriptionAmountExcludingTax" dc:"Subscription amount excluding tax, minor units."`
	TaxAmount                      int64  `json:"taxAmount" dc:"Tax amount, minor units."`
	TaxPercentage                  int64  `json:"taxPercentage" dc:"Tax percentage, 1000 = 10%."`
	Currency                       string `json:"currency" dc:"Invoice currency."`
	PromoCreditDiscountAmount      int64  `json:"promoCreditDiscountAmount" dc:"Promo credit deduction applied to this invoice, minor units."`
}

// CheckoutPreviewInvoiceFromInvoice trims a full bean.Invoice into the public checkout view.
func CheckoutPreviewInvoiceFromInvoice(one *bean.Invoice) *CheckoutPreviewInvoice {
	if one == nil {
		return nil
	}
	res := &CheckoutPreviewInvoice{
		OriginAmount:                   one.OriginAmount,
		TotalAmount:                    one.TotalAmount,
		DiscountAmount:                 one.DiscountAmount,
		SubscriptionAmountExcludingTax: one.SubscriptionAmountExcludingTax,
		TaxAmount:                      one.TaxAmount,
		TaxPercentage:                  one.TaxPercentage,
		Currency:                       one.Currency,
		PromoCreditDiscountAmount:      one.PromoCreditDiscountAmount,
	}

	return res
}

// CheckoutCreateUser is the public, checkout-only view of the user returned by create_submit.
//
// create_submit is a public endpoint, so the full bean.UserAccount (mobile, phone, address,
// social handles, metadata, custom, vat number, etc.) must not be echoed back. Only the
// minimal non-email identifiers a custom-checkout integration needs to reconcile the
// created/updated user are exposed. This also bounds the disclosure if the request targets
// an existing user.
type CheckoutCreateUser struct {
	Id             uint64 `json:"id" dc:"Internal user id."`
	ExternalUserId string `json:"externalUserId" dc:"Merchant-side unique user identifier."`
}

// CheckoutCreateSubscription is the public, checkout-only view of the subscription returned by
// create_submit. It omits bean.Subscription internals (gateway ids/status, metadata, link,
// dunning/test clock, period bookkeeping, multi-trial snapshot, etc.) and keeps only the
// fields a custom-checkout integration needs to record the created subscription.
type CheckoutCreateSubscription struct {
	SubscriptionId string `json:"subscriptionId" dc:"Subscription id."`
	Status         int    `json:"status" dc:"Subscription status, 1-Pending|2-Active|3-PendingInActive|4-Cancel|5-Expire|6-Suspend|7-Incomplete|8-Processing|9-Failed."`
	PlanId         uint64 `json:"planId" dc:"Plan id of the subscription."`
	Currency       string `json:"currency" dc:"Subscription currency."`
	Amount         int64  `json:"amount" dc:"Subscription recurring amount, minor units."`
	UserId         uint64 `json:"userId" dc:"Owner user id."`
}

// CheckoutCreateUserFromUser trims a full bean.UserAccount into the public checkout view.
func CheckoutCreateUserFromUser(one *bean.UserAccount) *CheckoutCreateUser {
	if one == nil {
		return nil
	}
	return &CheckoutCreateUser{
		Id:             one.Id,
		ExternalUserId: one.ExternalUserId,
	}
}

// CheckoutCreateSubscriptionFromSubscription trims a full bean.Subscription into the public checkout view.
func CheckoutCreateSubscriptionFromSubscription(one *bean.Subscription) *CheckoutCreateSubscription {
	if one == nil {
		return nil
	}
	return &CheckoutCreateSubscription{
		SubscriptionId: one.SubscriptionId,
		Status:         one.Status,
		PlanId:         one.PlanId,
		Currency:       one.Currency,
		Amount:         one.Amount,
		UserId:         one.UserId,
	}
}
