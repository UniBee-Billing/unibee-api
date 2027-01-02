package merchant

import (
	"context"
	"encoding/json"
	"testing"

	go_redismq "github.com/jackyang-hk/go-redismq"
	"github.com/stretchr/testify/require"

	"unibee/api/merchant/profile"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context"
	"unibee/internal/model"
)

func TestGetLicenseCustomerPortalUrlUsesAuthenticatedMerchantOnly(t *testing.T) {
	original := invokeLicenseCustomerPortalURL
	defer func() { invokeLicenseCustomerPortalURL = original }()

	var captured *go_redismq.InvoiceRequest
	invokeLicenseCustomerPortalURL = func(ctx context.Context, req *go_redismq.InvoiceRequest, timeoutSeconds int) *go_redismq.InvoiceResponse {
		captured = req
		return &go_redismq.InvoiceResponse{Status: true, Response: "https://portal.example.test/session"}
	}

	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{MerchantId: 15656})
	res, err := (&ControllerProfile{}).GetLicenseCustomerPortalUrl(ctx, &profile.GetLicenseCustomerPortalUrlReq{
		ReturnUrl: "https://portal.example.test/home",
		CancelUrl: "https://portal.example.test/home",
	})
	require.NoError(t, err)
	require.Equal(t, "https://portal.example.test/session", res.Url)
	require.NotNil(t, captured)
	require.Equal(t, "GID_UniBee_License", captured.Group)
	require.Equal(t, "GetLicenseCustomerPortalUrl", captured.Method)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(captured.Request.(string)), &body))
	require.Equal(t, float64(15656), body["merchantId"])
	require.Equal(t, "https://portal.example.test/home", body["returnUrl"])
	require.Equal(t, "https://portal.example.test/home", body["cancelUrl"])
	_, hasOwnerEmail := body["ownerEmail"]
	_, hasUserId := body["userId"]
	require.False(t, hasOwnerEmail, "ownerEmail must never be forwarded to the license service")
	require.False(t, hasUserId, "userId must never be forwarded to the license service")
}

func TestGetLicenseCustomerPortalUrlPropagatesInvokeError(t *testing.T) {
	original := invokeLicenseCustomerPortalURL
	defer func() { invokeLicenseCustomerPortalURL = original }()

	invokeLicenseCustomerPortalURL = func(ctx context.Context, req *go_redismq.InvoiceRequest, timeoutSeconds int) *go_redismq.InvoiceResponse {
		return &go_redismq.InvoiceResponse{Status: false, Response: "License Owner Error"}
	}

	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{MerchantId: 15656})
	_, err := (&ControllerProfile{}).GetLicenseCustomerPortalUrl(ctx, &profile.GetLicenseCustomerPortalUrlReq{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "License Owner Error")
}
