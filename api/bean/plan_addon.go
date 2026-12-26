package bean

type PlanProductParam struct {
	Name        string `json:"name" dc:"Name" `
	Description string `json:"description" dc:"Description"`
}

type PlanAddonParam struct {
	Quantity    int64  `json:"quantity" dc:"Quantity，Default 1" `
	AddonPlanId uint64 `json:"addonPlanId" dc:"AddonPlanId"`
}

type PlanAddonDetail struct {
	Quantity  int64 `json:"quantity" dc:"Quantity" `
	AddonPlan *Plan `json:"addonPlan" dc:"addonPlan" `
}

// PublicPlanAddonDetail is the public-facing addon line for checkout responses.
// An addon is just a plan, so AddonPlan reuses PublicPlan instead of introducing a
// separate public addon struct.
type PublicPlanAddonDetail struct {
	Quantity  int64       `json:"quantity" dc:"Quantity" `
	AddonPlan *PublicPlan `json:"addonPlan" dc:"addonPlan (public plan view)" `
}

// PublicPlanAddonDetailList trims a list of PlanAddonDetail into the public view.
func PublicPlanAddonDetailList(list []*PlanAddonDetail) []*PublicPlanAddonDetail {
	result := make([]*PublicPlanAddonDetail, 0, len(list))
	for _, one := range list {
		if one == nil {
			continue
		}
		result = append(result, &PublicPlanAddonDetail{
			Quantity:  one.Quantity,
			AddonPlan: PublicPlanFromPlan(one.AddonPlan),
		})
	}
	return result
}

func CustomerPlanAddonList(list []*PlanAddonDetail) []*PlanAddonDetail {
	result := make([]*PlanAddonDetail, 0, len(list))
	for _, one := range list {
		if one != nil {
			result = append(result, &PlanAddonDetail{Quantity: one.Quantity, AddonPlan: CustomerPlanView(one.AddonPlan)})
		}
	}
	return result
}
