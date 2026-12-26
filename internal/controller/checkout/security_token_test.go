package checkout

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	"unibee/api/checkout/subscription"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context"
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

func TestSecurityPublicCreateDisablesPortalTokenBeforeDelegation(t *testing.T) {
	data := &model.Context{PreloadData: &model.PreloadData{Plans: map[uint64]*entity.Plan{4: {Id: 4, MerchantId: 1}}, Users: map[uint64]*entity.UserAccount{9: {Id: 9, MerchantId: 2}}}}
	ctx := context.WithValue(context.Background(), consts.ContextKey, data)
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"user not found", func() { _, _ = (&ControllerSubscription{}).Create(ctx, &subscription.CreateReq{PlanId: 4, UserId: 9}) })
	require.Equal(t, true, data.Data["skipUserPortalToken"])
}
