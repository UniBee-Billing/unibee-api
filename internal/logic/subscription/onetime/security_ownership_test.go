package onetime

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	"unibee/api/bean"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context"
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

func TestSecurityPurchaseListRejectsForeignUserBeforeQuery(t *testing.T) {
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{PreloadData: &model.PreloadData{Users: map[uint64]*entity.UserAccount{9: {Id: 9, MerchantId: 2}, 8: {Id: 8, MerchantId: 1}}}})
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"user not found", func() {
		SubscriptionOnetimeAddonPurchaseList(ctx, &SubscriptionOnetimeAddonPurchaseListInternalReq{MerchantId: 1, UserId: 9})
	})
	require.NotPanics(t, func() { assertPurchaseListUser(ctx, 1, 8) })
}
func TestSecurityWireTransferCurrencyBeforePurchase(t *testing.T) {
	preview := &SubscriptionCreateOnetimeAddonPreviewInternalRes{Invoice: &bean.Invoice{TotalAmount: 100, Currency: "USD"}, Gateway: &entity.MerchantGateway{GatewayType: consts.GatewayTypeWireTransfer, Currency: "EUR"}}
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"Invoice currency not match the gateway's currency", func() { assertWireTransferCurrency(preview) })
	preview.Gateway.Currency = "usd"
	require.NotPanics(t, func() { assertWireTransferCurrency(preview) })
	preview.Gateway.Currency = "EUR"
	preview.Invoice.TotalAmount = 0
	require.NotPanics(t, func() { assertWireTransferCurrency(preview) })
	preview.Invoice.TotalAmount = 100
	preview.Gateway.GatewayType = 0
	require.NotPanics(t, func() { assertWireTransferCurrency(preview) })
}
