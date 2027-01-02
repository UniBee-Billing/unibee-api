package merchant

import (
	"context"
	"testing"

	"unibee/api/merchant/webhook"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context" // Register the request context implementation.
	"unibee/internal/logic/jwt"
	"unibee/internal/model"
	"unibee/utility"

	"github.com/stretchr/testify/require"
)

var webhookSensitiveActions = []struct {
	name string
	call func(context.Context)
}{
	{"new endpoint", func(ctx context.Context) {
		_, _ = (&ControllerWebhook{}).NewEndpoint(ctx, &webhook.NewEndpointReq{})
	}},
	{"update endpoint", func(ctx context.Context) {
		_, _ = (&ControllerWebhook{}).UpdateEndpoint(ctx, &webhook.UpdateEndpointReq{})
	}},
	{"delete endpoint", func(ctx context.Context) {
		_, _ = (&ControllerWebhook{}).DeleteEndpoint(ctx, &webhook.DeleteEndpointReq{})
	}},
	{"get webhook secret", func(ctx context.Context) {
		_, _ = (&ControllerWebhook{}).GetWebhookSecret(ctx, &webhook.GetWebhookSecretReq{})
	}},
}

func TestWebhookSensitiveOperationsRequireOwner(t *testing.T) {
	const merchantId uint64 = 1
	callers := []struct {
		name string
		data *model.Context
	}{
		{"no session", nil},
		{"API key", &model.Context{MerchantId: merchantId, IsOpenApiCall: true, OpenApiKey: "sk_test"}},
		{"non-owner member", &model.Context{
			MerchantId:     merchantId,
			MerchantMember: &model.ContextMerchantMember{Id: 10, MerchantId: merchantId, Token: jwt.TOKEN_PREFIX + "member"},
		}},
		{"owner from another merchant", &model.Context{
			MerchantId:     merchantId,
			MerchantMember: &model.ContextMerchantMember{Id: 10, MerchantId: 2, IsOwner: true, Token: jwt.TOKEN_PREFIX + "owner"},
		}},
	}
	for _, action := range webhookSensitiveActions {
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

func TestWebhookSensitiveOperationsRequireAuthorizationHeader(t *testing.T) {
	const merchantId uint64 = 1
	const token = jwt.TOKEN_PREFIX + "owner-session-token"
	owner := &model.ContextMerchantMember{Id: 1, MerchantId: merchantId, IsOwner: true, Token: token}
	callers := []struct {
		name string
		data *model.Context
	}{
		{"owner with cookie fallback only", &model.Context{MerchantId: merchantId, MerchantMember: owner}},
		{"owner with mismatched header token", &model.Context{
			MerchantId:     merchantId,
			Authorization:  "Bearer " + jwt.TOKEN_PREFIX + "another-token",
			MerchantMember: owner,
		}},
		{"owner with api key header", &model.Context{
			MerchantId:     merchantId,
			Authorization:  "Bearer sk_test",
			MerchantMember: owner,
		}},
	}
	for _, action := range webhookSensitiveActions {
		t.Run(action.name, func(t *testing.T) {
			for _, caller := range callers {
				t.Run(caller.name, func(t *testing.T) {
					ctx := context.WithValue(context.Background(), consts.ContextKey, caller.data)
					require.PanicsWithValue(t, utility.SystemAssertPrefix+"Owner portal session must be sent in the Authorization header", func() {
						action.call(ctx)
					})
				})
			}
		})
	}
}

func TestOwnerPortalSessionAllowsExplicitHeader(t *testing.T) {
	const merchantId uint64 = 1
	const token = jwt.TOKEN_PREFIX + "session-token"
	callers := []struct {
		name string
		data *model.Context
	}{
		{"owner", &model.Context{
			MerchantId:     merchantId,
			Authorization:  "Bearer " + token,
			MerchantMember: &model.ContextMerchantMember{Id: 1, MerchantId: merchantId, IsOwner: true, Token: token},
		}},
		{"owner case insensitive bearer with spaces", &model.Context{
			MerchantId:     merchantId,
			Authorization:  "bearer   " + token + "  ",
			MerchantMember: &model.ContextMerchantMember{Id: 1, MerchantId: merchantId, IsOwner: true, Token: token},
		}},
	}
	for _, caller := range callers {
		t.Run(caller.name, func(t *testing.T) {
			ctx := context.WithValue(context.Background(), consts.ContextKey, caller.data)
			require.NotPanics(t, func() { requireOwnerOrSecurityAdminPortalSession(ctx) })
		})
	}
}
