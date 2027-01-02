package merchant

import (
	"context"
	"testing"

	"unibee/api/merchant/member"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context" // Register the request context implementation.
	"unibee/internal/model"
	"unibee/utility"

	"github.com/stretchr/testify/require"
)

const ownerOnlyAssertMessage = utility.SystemAssertPrefix + "Only merchant Owner can perform this operation"

func TestNewMemberRejectsNonOwner(t *testing.T) {
	const merchantId uint64 = 1
	callers := []struct {
		name string
		data *model.Context
	}{
		{"no session", nil},
		{"open api call", &model.Context{MerchantId: merchantId, IsOpenApiCall: true}},
		{"api key identity", &model.Context{MerchantId: merchantId, OpenApiKey: "sk_test"}},
		{"open api call with owner member", &model.Context{
			MerchantId:     merchantId,
			IsOpenApiCall:  true,
			MerchantMember: &model.ContextMerchantMember{Id: 1, MerchantId: merchantId, IsOwner: true},
		}},
		{"portal member", &model.Context{
			MerchantId:     merchantId,
			MerchantMember: &model.ContextMerchantMember{Id: 2, MerchantId: merchantId},
		}},
		{"owner of another merchant", &model.Context{
			MerchantId:     merchantId,
			MerchantMember: &model.ContextMerchantMember{Id: 4, MerchantId: merchantId + 1, IsOwner: true},
		}},
	}
	controller := &ControllerMember{}
	for _, caller := range callers {
		t.Run(caller.name, func(t *testing.T) {
			ctx := context.WithValue(context.Background(), consts.ContextKey, caller.data)
			require.PanicsWithValue(t, ownerOnlyAssertMessage, func() {
				_, _ = controller.NewMember(ctx, &member.NewMemberReq{Email: "new@example.test", RoleIds: []uint64{1}})
			})
		})
	}
}

func TestOwnerGuardAllowsMerchantOwner(t *testing.T) {
	const merchantId uint64 = 1
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{
		MerchantId:     merchantId,
		MerchantMember: &model.ContextMerchantMember{Id: 1, MerchantId: merchantId, IsOwner: true},
	})
	require.NotPanics(t, func() { requireMerchantOwner(ctx) })
}
