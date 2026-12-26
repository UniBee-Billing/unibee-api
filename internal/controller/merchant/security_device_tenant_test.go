package merchant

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

func TestSecurityDeviceRemovalCannotCrossMerchants(t *testing.T) {
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{MerchantId: 1})
	owner := &entity.MerchantMember{Id: 10, MerchantId: 1, Role: "Owner"}
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"member not found", func() { requireMerchantDeviceTarget(ctx, owner, &entity.MerchantMember{Id: 20, MerchantId: 2}) })
	member := &entity.MerchantMember{Id: 11, MerchantId: 1}
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"Only Owner or yourself can delete device", func() { requireMerchantDeviceTarget(ctx, member, owner) })
	require.NotPanics(t, func() { requireMerchantDeviceTarget(ctx, member, member) })
	require.NotPanics(t, func() { requireMerchantDeviceTarget(ctx, owner, member) })
}
