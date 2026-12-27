package user

import (
	"context"
	"fmt"
	"testing"

	metricapi "unibee/api/user/metric"
	planapi "unibee/api/user/plan"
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

func TestSecurityOwnershipDiscountPlanMerchant(t *testing.T) {
	for _, tc := range []struct {
		name     string
		merchant uint64
		status   int
		want     string
	}{
		{"foreign merchant", 2, consts.PlanStatusActive, "wrong merchant account"},
		{"own merchant reaches existing status check", 1, consts.PlanStatusActive + 1, "Plan Not Active"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{
				MerchantId: 1, User: &model.ContextUser{Id: 10, MerchantId: 1},
				PreloadData: &model.PreloadData{Plans: map[uint64]*entity.Plan{
					21: {Id: 21, MerchantId: tc.merchant, Status: tc.status, Type: consts.PlanTypeMain},
				}},
			})
			ownershipAssertPanics(t, tc.want, func() {
				_, _ = (&ControllerPlan{}).CodeApplyPreview(ctx, &planapi.CodeApplyPreviewReq{PlanId: 21, Code: "example"})
			})
		})
	}
}

func TestSecurityOwnershipSubscriptionMetricMerchant(t *testing.T) {
	for _, tc := range []struct {
		name           string
		merchant, user uint64
		want           string
	}{
		{"foreign merchant with same user id", 2, 10, "wrong merchant account"},
		{"own merchant still rejects another user", 1, 11, "no permission"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{
				MerchantId: 1, User: &model.ContextUser{Id: 10, MerchantId: 1},
				PreloadData: &model.PreloadData{
					Subscriptions: map[string]*entity.Subscription{"sub_example": {MerchantId: tc.merchant, UserId: tc.user}},
					Users:         map[uint64]*entity.UserAccount{tc.user: {Id: tc.user, MerchantId: 1}},
				},
			})
			ownershipAssertPanics(t, tc.want, func() {
				_, _ = (&ControllerMetric{}).UserSubscriptionMetric(ctx, &metricapi.UserSubscriptionMetricReq{SubscriptionId: "sub_example"})
			})
		})
	}
}
