package user

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paymentapi "unibee/api/user/payment"
	subscriptionapi "unibee/api/user/subscription"
	"unibee/internal/cmd/config"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context"
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

func TestSecurityPortalRejectsAnotherUsersResourcesEvenInLocalMode(t *testing.T) {
	previous := config.GetConfigInstance().Env
	config.GetConfigInstance().Env = "local"
	t.Cleanup(func() { config.GetConfigInstance().Env = previous })
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{
		MerchantId: 1, User: &model.ContextUser{Id: 10, MerchantId: 1},
		PreloadData: &model.PreloadData{
			Payments:      map[string]*entity.Payment{"payment": {MerchantId: 1, UserId: 11}},
			Subscriptions: map[string]*entity.Subscription{"subscription": {MerchantId: 1, UserId: 11}},
		},
	})
	for name, call := range map[string]func(){
		"onetime addon purchase": func() {
			_, _ = (&ControllerSubscription{}).OnetimeAddonNew(ctx, &subscriptionapi.OnetimeAddonNewReq{SubscriptionId: "subscription", AddonId: 1})
		},
		"payment detail": func() { _, _ = (&ControllerPayment{}).Detail(ctx, &paymentapi.DetailReq{PaymentId: "payment"}) },
		"subscription detail": func() {
			_, _ = (&ControllerSubscription{}).Detail(ctx, &subscriptionapi.DetailReq{SubscriptionId: "subscription"})
		},
		"subscription update": func() {
			_, _ = (&ControllerSubscription{}).Update(ctx, &subscriptionapi.UpdateReq{SubscriptionId: "subscription", NewPlanId: 1})
		},
		"subscription preview": func() {
			_, _ = (&ControllerSubscription{}).UpdatePreview(ctx, &subscriptionapi.UpdatePreviewReq{SubscriptionId: "subscription", NewPlanId: 1})
		},
	} {
		t.Run(name, func(t *testing.T) { require.PanicsWithValue(t, utility.SystemAssertPrefix+"no permission", call) })
	}
}

func TestSecurityPortalOwnerCheckAllowsOwnerAndRejectsDifferentTenant(t *testing.T) {
	sub := &entity.Subscription{MerchantId: 1, UserId: 10}
	pay := &entity.Payment{MerchantId: 1, UserId: 10}
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{
		MerchantId: 1, User: &model.ContextUser{Id: 10, MerchantId: 1},
		PreloadData: &model.PreloadData{Subscriptions: map[string]*entity.Subscription{"subscription": sub}, Payments: map[string]*entity.Payment{"payment": pay}},
	})
	require.Same(t, sub, assertCurrentUserSubscription(ctx, "subscription"))
	require.Same(t, pay, assertCurrentUserPayment(ctx, "payment"))
	sub.MerchantId = 2
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"wrong merchant account", func() { assertCurrentUserSubscription(ctx, "subscription") })
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"not login", func() { currentUserId(context.Background()) })
}
