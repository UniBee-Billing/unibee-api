package subscription

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"unibee/api/bean"
	"unibee/api/bean/detail"
)

type CreatePreviewReq struct {
	g.Meta                 `path:"/create_preview" tags:"Checkout" method:"post" summary:"CreateSubscriptionPreview"`
	PlanId                 uint64                 `json:"planId" dc:"PlanId" v:"required"`
	Currency               string                 `json:"currency"          dc:"The currency of payment"`
	Email                  string                 `json:"email" dc:"Email, either ExternalUserId&Email or UserId needed"`
	UserId                 uint64                 `json:"userId" dc:"UserId"`
	ExternalUserId         string                 `json:"externalUserId" dc:"ExternalUserId, unique, either ExternalUserId&Email or UserId needed"`
	User                   *bean.NewUser          `json:"user" dc:"User Object"`
	Quantity               int64                  `json:"quantity" dc:"Quantity" `
	GatewayId              *uint64                `json:"gatewayId" dc:"GatewayId" `
	GatewayPaymentType     string                 `json:"gatewayPaymentType" dc:"Gateway Payment Type"`
	AddonParams            []*bean.PlanAddonParam `json:"addonParams" dc:"addonParams" `
	VatCountryCode         string                 `json:"vatCountryCode" dc:"VatCountryCode, CountryName"`
	VatNumber              string                 `json:"vatNumber" dc:"VatNumber" `
	DiscountCode           string                 `json:"discountCode" dc:"DiscountCode"`
	ApplyPromoCredit       *bool                  `json:"applyPromoCredit" `
	ApplyPromoCreditAmount *int64                 `json:"applyPromoCreditAmount"  dc:"apply promo credit amount, auto compute if not specified"`
}

type CreatePreviewRes struct {
	Plan                              *bean.PublicPlan              `json:"plan"`
	TrialEnd                          int64                         `json:"trialEnd"                    description:"trial_end, utc time"` // trial_end, utc time
	Quantity                          int64                         `json:"quantity"`
	Gateway                           *detail.PublicGateway         `json:"gateway"`
	AddonParams                       []*bean.PlanAddonParam        `json:"addonParams"`
	Addons                            []*bean.PublicPlanAddonDetail `json:"addons"`
	OriginAmount                      int64                         `json:"originAmount"                `
	TotalAmount                       int64                         `json:"totalAmount"                `
	DiscountAmount                    int64                         `json:"discountAmount"`
	Currency                          string                        `json:"currency"              `
	Invoice                           *CheckoutPreviewInvoice       `json:"invoice"`
	UserId                            uint64                        `json:"userId" `
	VatCountryCode                    string                        `json:"vatCountryCode"              `
	VatCountryName                    string                        `json:"vatCountryName"              `
	TaxPercentage                     int64                         `json:"taxPercentage"              `
	SubscriptionAmountExcludingTax    int64                         `json:"subscriptionAmountExcludingTax"`
	TaxAmount                         int64                         `json:"taxAmount"`
	VatNumber                         string                        `json:"vatNumber"              `
	VatNumberValidate                 *bean.ValidResult             `json:"vatNumberValidate"   `
	Discount                          *bean.PublicDiscount          `json:"discount" `
	VatNumberValidateMessage          string                        `json:"vatNumberValidateMessage" `
	DiscountMessage                   string                        `json:"discountMessage" `
	HasOtherPendingCryptoSubscription bool                          `json:"hasOtherPendingCryptoSubscription" dc:"Whether the user already has another pending crypto subscription for the same product (checkout-only flag; no subscription details disclosed)."`
	OtherActiveSubscriptionId         string                        `json:"otherActiveSubscriptionId" description:"other active or incomplete subscription id "`
	ApplyPromoCredit                  bool                          `json:"applyPromoCredit" `
	SignIn                            *bean.CheckoutSignIn          `json:"signIn" dc:"Info of sign in"`
}

type CreateReq struct {
	g.Meta                 `path:"/create_submit" tags:"Checkout" method:"post" summary:"CreateSubscription"`
	PlanId                 uint64                 `json:"planId" dc:"PlanId" v:"required"`
	Currency               string                 `json:"currency"          dc:"The currency of payment"`
	UserId                 uint64                 `json:"userId" dc:"UserId"`
	Email                  string                 `json:"email" dc:"Email, one of ExternalUserId&Email, UserId or User needed"`
	ExternalUserId         string                 `json:"externalUserId" dc:"ExternalUserId, unique, one of ExternalUserId&Email, UserId or User needed"`
	User                   *bean.NewUser          `json:"user" dc:"User Object"`
	Quantity               int64                  `json:"quantity" dc:"Quantity，Default 1" `
	GatewayId              *uint64                `json:"gatewayId" dc:"GatewayId" `
	GatewayPaymentType     string                 `json:"gatewayPaymentType" dc:"Gateway Payment Type"`
	AddonParams            []*bean.PlanAddonParam `json:"addonParams" dc:"addonParams" `
	ConfirmTotalAmount     int64                  `json:"confirmTotalAmount"  dc:"TotalAmount to verify if provide"            `
	ConfirmCurrency        string                 `json:"confirmCurrency"  dc:"Currency to verify if provide" `
	ReturnUrl              string                 `json:"returnUrl"  dc:"ReturnUrl, back to returnUrl if checkout completed"  `
	CancelUrl              string                 `json:"cancelUrl" dc:"CancelUrl, back to cancelUrl if checkout cancelled"`
	VatCountryCode         string                 `json:"vatCountryCode" dc:"VatCountryCode, CountryName"`
	VatNumber              string                 `json:"vatNumber" dc:"VatNumber" `
	Metadata               map[string]interface{} `json:"metadata" dc:"Metadata，Map"`
	DiscountCode           string                 `json:"discountCode"        dc:"DiscountCode"`
	PaymentUIMode          string                 `json:"paymentUIMode" dc:"The checkout UI Mode, hosted|embedded|custom, default hosted"`
	ProductData            *bean.PlanProductParam `json:"productData"  dc:"ProductData"  `
	ApplyPromoCredit       bool                   `json:"applyPromoCredit" dc:"apply promo credit or not"`
	ApplyPromoCreditAmount *int64                 `json:"applyPromoCreditAmount"  dc:"apply promo credit amount, auto compute if not specified"`
}

type CreateRes struct {
	Subscription                      *CheckoutCreateSubscription `json:"subscription" dc:"Subscription"`
	User                              *CheckoutCreateUser         `json:"user" dc:"user"`
	PaymentId                         string                      `json:"paymentId" dc:"The unique id of payment"`
	InvoiceId                         string                      `json:"invoiceId" dc:"The unique id of invoice"`
	Paid                              bool                        `json:"paid"`
	Link                              string                      `json:"link"`
	Action                            *gjson.Json                 `json:"action"`
	HasOtherPendingCryptoSubscription bool                        `json:"hasOtherPendingCryptoSubscription" dc:"Whether the user already has another pending crypto subscription for the same product (checkout-only flag; no subscription details disclosed)."`
}
