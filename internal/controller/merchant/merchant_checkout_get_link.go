package merchant

import (
	"context"
	"fmt"
	"unibee/internal/cmd/config"
	_interface "unibee/internal/interface/context"
	"unibee/internal/query"
	"unibee/utility"

	"unibee/api/merchant/checkout"
)

func (c *ControllerCheckout) GetLink(ctx context.Context, req *checkout.GetLinkReq) (res *checkout.GetLinkRes, err error) {
	utility.Assert(req.PlanId > 0, "invalid planId")
	requireMerchantPlan(ctx, uint64(req.PlanId))
	utility.Assert(req.CheckoutId > 0, "invalid checkoutId")
	oneCheckout := query.GetMerchantCheckoutById(ctx, _interface.GetMerchantId(ctx), uint64(req.CheckoutId))
	utility.Assert(oneCheckout != nil, "Checkout not found, please setup first")

	link := fmt.Sprintf("%s/checkout?checkoutId=%d&planId=%d&env=%s", config.GetConfigInstance().Server.GetHostedPath(), req.CheckoutId, req.PlanId, config.GetConfigInstance().Env)
	return &checkout.GetLinkRes{Link: link}, nil
}
