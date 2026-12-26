package bean

import (
	"context"
	entity "unibee/internal/model/entity/default"
)

type PublicPlan struct {
	Id                     uint64                     `json:"id"                        description:""`
	MerchantId             uint64                     `json:"merchantId"                description:"merchant id"`
	ProductId              int64                      `json:"productId"                 description:"product id"`
	PlanName               string                     `json:"planName"                  description:"PlanName"`
	Amount                 int64                      `json:"amount"                    description:"amount, cent, without tax"`
	Currency               string                     `json:"currency"                  description:"currency"`
	IntervalUnit           string                     `json:"intervalUnit"              description:"period unit,day|month|year|week"`
	IntervalCount          int                        `json:"intervalCount"             description:"period unit count"`
	Description            string                     `json:"description"               description:"description"`
	ImageUrl               string                     `json:"imageUrl"                  description:"image_url"`
	HomeUrl                string                     `json:"homeUrl"                   description:"home_url"`
	TaxPercentage          int                        `json:"taxPercentage"             description:"TaxPercentage 1000 = 10%"`
	Type                   int                        `json:"type"                      description:"type，1-main plan，2-addon plan"`
	Status                 int                        `json:"status"                    description:"status，1-editing，2-active，3-inactive，4-soft archive, 5-hard archive"`
	BindingAddonIds        string                     `json:"bindingAddonIds"           description:"binded recurring addon planIds，split with , (non-sensitive relation ids)"`
	BindingOnetimeAddonIds string                     `json:"bindingOnetimeAddonIds"    description:"binded onetime addon planIds，split with , (non-sensitive relation ids)"`
	CheckoutUrl            string                     `json:"checkoutUrl"               description:"CheckoutUrl built from checkoutTemplateId and planId"`
	TrialAmount            int64                      `json:"trialAmount"               description:"price of trial period; may be overridden by multiTrials[0].trialPrice"`
	TrialDurationTime      int64                      `json:"trialDurationTime"         description:"duration of trial (seconds); may be overridden by multiTrials[0].trialDuration"`
	TrialDemand            string                     `json:"trialDemand"               description:""`
	MultiCurrencies        []*PublicPlanMultiCurrency `json:"multiCurrencies"           dc:"Plan's public MultiCurrencies"`
}

type PublicPlanMultiCurrency struct {
	Currency string `json:"currency" description:"target currency"`
	Amount   int64  `json:"amount"   description:"exchanged amount preview for this plan & currency"`
}

func SimplifyPublicPlan(one *entity.Plan) *PublicPlan { return PublicPlanFromPlan(SimplifyPlan(one)) }
func SimplifyPublicPlanWithContext(ctx context.Context, one *entity.Plan) *PublicPlan {
	if one == nil {
		return nil
	}
	return PublicPlanFromPlan(SimplifyPlanWithContext(ctx, one))
}
func PublicPlanFromPlan(one *Plan) *PublicPlan {
	if one == nil {
		return nil
	}
	currencies := make([]*PublicPlanMultiCurrency, 0, len(one.MultiCurrencies))
	for _, c := range one.MultiCurrencies {
		if c != nil && !c.Disable {
			currencies = append(currencies, &PublicPlanMultiCurrency{Currency: c.Currency, Amount: c.Amount})
		}
	}
	return &PublicPlan{
		Id:                     one.Id,
		MerchantId:             one.MerchantId,
		ProductId:              one.ProductId,
		PlanName:               one.PlanName,
		Amount:                 one.Amount,
		Currency:               one.Currency,
		IntervalUnit:           one.IntervalUnit,
		IntervalCount:          one.IntervalCount,
		Description:            one.Description,
		ImageUrl:               one.ImageUrl,
		HomeUrl:                one.HomeUrl,
		TaxPercentage:          one.TaxPercentage,
		Type:                   one.Type,
		Status:                 one.Status,
		BindingAddonIds:        one.BindingAddonIds,
		BindingOnetimeAddonIds: one.BindingOnetimeAddonIds,
		CheckoutUrl:            one.CheckoutUrl,
		TrialAmount:            one.TrialAmount,
		TrialDurationTime:      one.TrialDurationTime,
		TrialDemand:            one.TrialDemand,
		MultiCurrencies:        currencies,
	}
}

type PublicProduct struct {
	Id          uint64 `json:"id"          description:""`
	MerchantId  uint64 `json:"merchantId"  description:"merchant id"`
	ProductName string `json:"productName" description:"ProductName"`
	Description string `json:"description" description:"description"`
	ImageUrl    string `json:"imageUrl"    description:"image_url"`
	HomeUrl     string `json:"homeUrl"     description:"home_url"`
	Status      int    `json:"status"      description:"status，1-active，2-inactive, default active"`
}

func SimplifyPublicProduct(one *entity.Product) *PublicProduct {
	return PublicProductFromProduct(SimplifyProduct(one))
}
func PublicProductFromProduct(one *Product) *PublicProduct {
	if one == nil {
		return nil
	}
	return &PublicProduct{Id: one.Id, MerchantId: one.MerchantId, ProductName: one.ProductName, Description: one.Description, ImageUrl: one.ImageUrl, HomeUrl: one.HomeUrl, Status: one.Status}
}

func CustomerPlanView(one *Plan) *Plan {
	if one == nil {
		return nil
	}
	currencies := make([]*PlanMultiCurrency, 0, len(one.MultiCurrencies))
	for _, c := range one.MultiCurrencies {
		if c != nil && !c.Disable {
			currencies = append(currencies, &PlanMultiCurrency{Currency: c.Currency, Amount: c.Amount})
		}
	}
	return &Plan{Id: one.Id, MerchantId: one.MerchantId, ProductId: one.ProductId, PlanName: one.PlanName, Amount: one.Amount, Currency: one.Currency, IntervalUnit: one.IntervalUnit, IntervalCount: one.IntervalCount, Description: one.Description, ImageUrl: one.ImageUrl, HomeUrl: one.HomeUrl, TaxPercentage: one.TaxPercentage, Type: one.Type, Status: one.Status, BindingAddonIds: one.BindingAddonIds, BindingOnetimeAddonIds: one.BindingOnetimeAddonIds, CheckoutUrl: one.CheckoutUrl, TrialAmount: one.TrialAmount, TrialDurationTime: one.TrialDurationTime, TrialDemand: one.TrialDemand, MultiCurrencies: currencies}
}
