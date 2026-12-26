package merchant

import (
	"context"
	"testing"

	"unibee/api/merchant/gateway"
	"unibee/api/merchant/member"
	"unibee/api/merchant/profile"
	"unibee/api/merchant/role"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context" // Register the request context implementation.
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"

	"github.com/stretchr/testify/require"
)

func TestSecurityMerchantOwnerRequiredForSensitiveSettings(t *testing.T) {
	gateways := &ControllerGateway{}
	settings := &ControllerProfile{}
	actions := []struct {
		name string
		call func(context.Context)
	}{
		{"setup gateway", func(ctx context.Context) { _, _ = gateways.Setup(ctx, &gateway.SetupReq{}) }},
		{"edit gateway", func(ctx context.Context) { _, _ = gateways.Edit(ctx, &gateway.EditReq{}) }},
		{"setup gateway webhook", func(ctx context.Context) { _, _ = gateways.SetupWebhook(ctx, &gateway.SetupWebhookReq{}) }},
		{"setup wire transfer", func(ctx context.Context) { _, _ = gateways.WireTransferSetup(ctx, &gateway.WireTransferSetupReq{}) }},
		{"edit wire transfer", func(ctx context.Context) { _, _ = gateways.WireTransferEdit(ctx, &gateway.WireTransferEditReq{}) }},
		{"create role", func(ctx context.Context) { _, _ = (&ControllerRole{}).New(ctx, &role.NewReq{}) }},
		{"edit role", func(ctx context.Context) { _, _ = (&ControllerRole{}).Edit(ctx, &role.EditReq{}) }},
		{"delete role", func(ctx context.Context) { _, _ = (&ControllerRole{}).Delete(ctx, &role.DeleteReq{}) }},
		{"invite member", func(ctx context.Context) { _, _ = (&ControllerMember{}).NewMember(ctx, &member.NewMemberReq{}) }},
		{"change member role", func(ctx context.Context) {
			_, _ = (&ControllerMember{}).UpdateMemberRole(ctx, &member.UpdateMemberRoleReq{})
		}},
		{"freeze member", func(ctx context.Context) { _, _ = (&ControllerMember{}).Frozen(ctx, &member.FrozenReq{}) }},
		{"release member", func(ctx context.Context) { _, _ = (&ControllerMember{}).Release(ctx, &member.ReleaseReq{}) }},
		{"rotate API key", func(ctx context.Context) { _, _ = settings.NewApiKey(ctx, &profile.NewApiKeyReq{}) }},
	}
	callers := []struct {
		name string
		data *model.Context
	}{
		{"no session", nil},
		{"API key", &model.Context{MerchantId: 1, IsOpenApiCall: true}},
		{"non-owner member", &model.Context{MerchantId: 1, MerchantMember: &model.ContextMerchantMember{Id: 10, MerchantId: 1}}},
		{"owner from another merchant", &model.Context{MerchantId: 1, MerchantMember: &model.ContextMerchantMember{Id: 10, MerchantId: 2, IsOwner: true}}},
	}
	for _, action := range actions {
		t.Run(action.name, func(t *testing.T) {
			for _, caller := range callers {
				t.Run(caller.name, func(t *testing.T) {
					ctx := context.WithValue(context.Background(), consts.ContextKey, caller.data)
					require.PanicsWithValue(t, utility.SystemAssertPrefix+"Only merchant Owner can perform this operation", func() {
						action.call(ctx)
					})
				})
			}
		})
	}
}

func TestSecurityMerchantOwnerStillCannotEditAnotherMerchantsGateway(t *testing.T) {
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{
		MerchantId:     1,
		MerchantMember: &model.ContextMerchantMember{Id: 10, MerchantId: 1, IsOwner: true},
		PreloadData: &model.PreloadData{
			Gateways: map[uint64]*entity.MerchantGateway{20: {Id: 20, MerchantId: 2}},
		},
	})
	require.NotPanics(t, func() { requireMerchantOwner(ctx) })
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"merchant not match", func() {
		_, _ = (&ControllerGateway{}).Edit(ctx, &gateway.EditReq{GatewayId: 20})
	})
}
