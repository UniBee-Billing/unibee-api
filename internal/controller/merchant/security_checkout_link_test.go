package merchant

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	checkoutapi "unibee/api/merchant/checkout"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context"
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

func TestSecurityCheckoutLinkRejectsForeignPlan(t *testing.T) {
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{MerchantId: 1, PreloadData: &model.PreloadData{Plans: map[uint64]*entity.Plan{4: {Id: 4, MerchantId: 2}}}})
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"plan not found", func() { _, _ = (&ControllerCheckout{}).GetLink(ctx, &checkoutapi.GetLinkReq{PlanId: 4, CheckoutId: 1}) })
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"invalid planId", func() {
		_, _ = (&ControllerCheckout{}).GetLink(ctx, &checkoutapi.GetLinkReq{PlanId: -1, CheckoutId: 1})
	})
}
