package detail

import (
	"context"
	"unibee/api/bean"
)

type PublicPlanDetail struct {
	Product         *bean.PublicProduct `json:"product" dc:"Product"`
	Plan            *bean.PublicPlan    `json:"plan" dc:"Plan"`
	Addons          []*bean.PublicPlan  `json:"addons" dc:"Addons"`
	AddonIds        []int64             `json:"addonIds" dc:"AddonIds"`
	OnetimeAddons   []*bean.PublicPlan  `json:"onetimeAddons" dc:"OneTimeAddons"`
	OnetimeAddonIds []int64             `json:"onetimeAddonIds" dc:"OneTimeAddonIds"`
}

func ConvertToPublicPlanDetail(ctx context.Context, one *PlanDetail) *PublicPlanDetail {
	if one == nil {
		return nil
	}
	addons := make([]*bean.PublicPlan, 0, len(one.Addons))
	for _, p := range one.Addons {
		if p != nil {
			addons = append(addons, bean.PublicPlanFromPlan(p))
		}
	}
	onetime := make([]*bean.PublicPlan, 0, len(one.OnetimeAddons))
	for _, p := range one.OnetimeAddons {
		if p != nil {
			onetime = append(onetime, bean.PublicPlanFromPlan(p))
		}
	}
	return &PublicPlanDetail{Product: bean.PublicProductFromProduct(one.Product), Plan: bean.PublicPlanFromPlan(one.Plan), Addons: addons, AddonIds: one.AddonIds, OnetimeAddons: onetime, OnetimeAddonIds: one.OnetimeAddonIds}
}
