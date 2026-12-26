package service

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context"
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

func TestSecurityRenewGatewayMerchant(t *testing.T) {
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{PreloadData: &model.PreloadData{Gateways: map[uint64]*entity.MerchantGateway{9: {Id: 9, MerchantId: 2}, 8: {Id: 8, MerchantId: 1}}}})
	for _, id := range []uint64{0, 9} {
		require.PanicsWithValue(t, utility.SystemAssertPrefix+"invalid gatewayId", func() { requireRenewGateway(ctx, 1, id) })
	}
	require.Equal(t, uint64(8), requireRenewGateway(ctx, 1, 8).Id)
}
