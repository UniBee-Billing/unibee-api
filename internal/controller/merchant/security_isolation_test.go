package merchant

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	gatewayapi "unibee/api/merchant/gateway"
	invoiceapi "unibee/api/merchant/invoice"
	paymentapi "unibee/api/merchant/payment"
	planapi "unibee/api/merchant/plan"
	subscriptionapi "unibee/api/merchant/subscription"
	userapi "unibee/api/merchant/user"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context"
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

// The preload contains synthetic records for a different tenant. Every call
// must reject before attempting database writes, payments, locks or messaging.
func TestSecurityMerchantControllersRejectForeignResources(t *testing.T) {
	userID, gatewayID := uint64(9), uint64(3)
	externalID := "must-not-be-written"
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{
		MerchantId: 1,
		PreloadData: &model.PreloadData{
			Users:         map[uint64]*entity.UserAccount{9: {Id: 9, MerchantId: 2}},
			Gateways:      map[uint64]*entity.MerchantGateway{3: {Id: 3, MerchantId: 2}},
			Plans:         map[uint64]*entity.Plan{4: {Id: 4, MerchantId: 2}},
			Payments:      map[string]*entity.Payment{"payment": {PaymentId: "payment", MerchantId: 2}},
			Refunds:       map[string]*entity.Refund{"refund": {RefundId: "refund", MerchantId: 2}},
			Invoices:      map[string]*entity.Invoice{"invoice": {InvoiceId: "invoice", MerchantId: 2}},
			Subscriptions: map[string]*entity.Subscription{"subscription": {SubscriptionId: "subscription", MerchantId: 2}},
		},
	})
	tests := []struct {
		name, message string
		call          func()
	}{
		{"user update", "user not found", func() {
			_, _ = (&ControllerUser{}).Update(ctx, &userapi.UpdateReq{UserId: &userID, ExternalUserId: &externalID})
		}},
		{"clear payment method", "user not found", func() {
			_, _ = (&ControllerUser{}).ClearAutoChargeMethod(ctx, &userapi.ClearAutoChargeMethodReq{UserId: userID})
		}},
		{"gateway detail", "Gateway not found", func() { _, _ = (&ControllerGateway{}).Detail(ctx, &gatewayapi.DetailReq{GatewayId: &gatewayID}) }},
		{"payment capture", "payment not found", func() { _, _ = (&ControllerPayment{}).Capture(ctx, &paymentapi.CaptureReq{PaymentId: "payment"}) }},
		{"refund cancel", "refund not found", func() {
			_, _ = (&ControllerPayment{}).RefundCancel(ctx, &paymentapi.RefundCancelReq{RefundId: "refund"})
		}},
		{"invoice create", "send user not found:9", func() { _, _ = (&ControllerInvoice{}).New(ctx, &invoiceapi.NewReq{UserId: 9, GatewayId: 3}) }},
		{"invoice cancel", "invoice not found", func() { _, _ = (&ControllerInvoice{}).Cancel(ctx, &invoiceapi.CancelReq{InvoiceId: "invoice"}) }},
		{"invoice refund", "invoice not found", func() { _, _ = (&ControllerInvoice{}).Refund(ctx, &invoiceapi.RefundReq{InvoiceId: "invoice"}) }},
		{"onetime addon purchase", "subscription not found", func() {
			_, _ = (&ControllerSubscription{}).OnetimeAddonNew(ctx, &subscriptionapi.OnetimeAddonNewReq{SubscriptionId: "subscription", AddonId: 4})
		}},
		{"onetime addon preview", "subscription not found", func() {
			_, _ = (&ControllerSubscription{}).OnetimeAddonPreview(ctx, &subscriptionapi.OnetimeAddonPreviewReq{SubscriptionId: "subscription", AddonId: 4})
		}},
		{"subscription cancel", "subscription not found", func() {
			_, _ = (&ControllerSubscription{}).Cancel(ctx, &subscriptionapi.CancelReq{SubscriptionId: "subscription"})
		}},
		{"subscription preview", "subscription not found", func() {
			_, _ = (&ControllerSubscription{}).UpdatePreview(ctx, &subscriptionapi.UpdatePreviewReq{SubscriptionId: "subscription"})
		}},
		{"plan archive", "plan not found", func() { _, _ = (&ControllerPlan{}).Archive(ctx, &planapi.ArchiveReq{PlanId: 4}) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { require.PanicsWithValue(t, utility.SystemAssertPrefix+tt.message, tt.call) })
	}
}

func TestSecurityMerchantHelpersAllowOwnedResources(t *testing.T) {
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{MerchantId: 1, PreloadData: &model.PreloadData{
		Users:         map[uint64]*entity.UserAccount{9: {Id: 9, MerchantId: 1}},
		Plans:         map[uint64]*entity.Plan{4: {Id: 4, MerchantId: 1}},
		Payments:      map[string]*entity.Payment{"payment": {MerchantId: 1}},
		Invoices:      map[string]*entity.Invoice{"invoice": {MerchantId: 1}},
		Subscriptions: map[string]*entity.Subscription{"subscription": {MerchantId: 1}},
	}})
	require.NotPanics(t, func() {
		requireMerchantUser(ctx, 9)
		requireMerchantPlan(ctx, 4)
		requireMerchantPayment(ctx, "payment")
		requireMerchantInvoice(ctx, "invoice")
		requireMerchantSubscription(ctx, "subscription")
	})
}

func TestSecuritySubscriptionUpdateRejectsPlanFromDifferentTenant(t *testing.T) {
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{MerchantId: 1, PreloadData: &model.PreloadData{
		Subscriptions: map[string]*entity.Subscription{"subscription": {SubscriptionId: "subscription", MerchantId: 1}},
		Plans:         map[uint64]*entity.Plan{4: {Id: 4, MerchantId: 2}},
	}})
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"new plan not found", func() {
		_, _ = (&ControllerSubscription{}).UpdatePreview(ctx, &subscriptionapi.UpdatePreviewReq{SubscriptionId: "subscription", NewPlanId: 4})
	})
}

func TestSecurityInvoiceCreateRejectsForeignGateway(t *testing.T) {
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{MerchantId: 1, PreloadData: &model.PreloadData{
		Users:    map[uint64]*entity.UserAccount{9: {Id: 9, MerchantId: 1, Email: "customer@example.test"}},
		Gateways: map[uint64]*entity.MerchantGateway{3: {Id: 3, MerchantId: 2}},
	}})
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"invalid gatewayId", func() { _, _ = (&ControllerInvoice{}).New(ctx, &invoiceapi.NewReq{UserId: 9, GatewayId: 3}) })
}
