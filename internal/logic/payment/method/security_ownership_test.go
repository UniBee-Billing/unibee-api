package method

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context"
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

func ownershipAssertPanics(t *testing.T, want string, call func()) {
	t.Helper()
	defer func() {
		value := recover()
		if value == nil || fmt.Sprint(value) != utility.SystemAssertPrefix+want {
			t.Fatalf("expected ownership assertion %q, got %v", want, value)
		}
	}()
	call()
}

func TestSecurityOwnershipPaymentMethodRejectsForeignUserBeforeProvider(t *testing.T) {
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{
		MerchantId:  1,
		PreloadData: &model.PreloadData{Users: map[uint64]*entity.UserAccount{10: {Id: 10, MerchantId: 2}}},
	})
	for name, call := range map[string]func(){
		"new":    func() { NewPaymentMethod(ctx, &NewPaymentMethodInternalReq{MerchantId: 1, UserId: 10, GatewayId: 20}) },
		"delete": func() { _ = DeletePaymentMethod(ctx, 1, 10, 20, "pm_example") },
		"get":    func() { QueryPaymentMethod(ctx, 1, 10, 20, "pm_example") },
		"list": func() {
			QueryPaymentMethodList(ctx, &PaymentMethodListInternalReq{MerchantId: 1, UserId: 10, GatewayId: 20})
		},
	} {
		t.Run(name, func(t *testing.T) { ownershipAssertPanics(t, "user not found", call) })
	}
}

func TestSecurityOwnershipPaymentMethodUserAllowsOwnerAndOmittedUser(t *testing.T) {
	user := &entity.UserAccount{Id: 10, MerchantId: 1}
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{
		MerchantId: 1, PreloadData: &model.PreloadData{Users: map[uint64]*entity.UserAccount{10: user}},
	})
	require.Same(t, user, assertPaymentMethodUser(ctx, 1, 10))
	require.Nil(t, assertPaymentMethodUser(context.Background(), 1, 0))
}

func TestSecurityOwnershipPaymentMethodPaymentScope(t *testing.T) {
	for _, tc := range []struct {
		name    string
		payment *entity.Payment
		user    uint64
		denied  bool
	}{
		{"owner", &entity.Payment{MerchantId: 1, UserId: 10, GatewayId: 20}, 10, false},
		{"merchant payment-only request", &entity.Payment{MerchantId: 1, UserId: 10, GatewayId: 20}, 0, false},
		{"foreign merchant", &entity.Payment{MerchantId: 2, UserId: 10, GatewayId: 20}, 10, true},
		{"foreign merchant without user", &entity.Payment{MerchantId: 2, UserId: 10, GatewayId: 20}, 0, true},
		{"wrong gateway", &entity.Payment{MerchantId: 1, UserId: 10, GatewayId: 21}, 10, true},
		{"wrong user", &entity.Payment{MerchantId: 1, UserId: 11, GatewayId: 20}, 10, true},
		{"missing optional payment preserves fallback", nil, 10, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			call := func() { assertPaymentMethodPaymentOwner(tc.payment, 1, tc.user, 20) }
			if tc.denied {
				ownershipAssertPanics(t, "payment not found", call)
			} else {
				require.NotPanics(t, call)
			}
		})
	}
}
