package merchant

import (
	"context"
	"unibee/internal/cmd/config"
	"unibee/internal/controller/link"
	_interface "unibee/internal/interface/context"
	"unibee/internal/logic/analysis/quickbooks"
	"unibee/internal/logic/analysis/quickbooks/quickbooksdk"
	"unibee/internal/logic/merchant_config/update"
	"unibee/utility"

	"unibee/api/merchant/integration"
)

func (c *ControllerIntegration) ConnectionQuickBooks(ctx context.Context, req *integration.ConnectionQuickBooksReq) (res *integration.ConnectionQuickBooksRes, err error) {
	merchantId := _interface.GetMerchantId(ctx)
	oauthState := quickbooks.CreateQuickBooksOAuthState()
	qbConfig := quickbooks.GetMerchantQuickBooksConfig(ctx, merchantId)
	if qbConfig == nil {
		qbConfig = &quickbooks.MerchantQuickBooksConfig{}
	}
	qbConfig.OAuthState = oauthState
	if len(req.ReturnUrl) > 0 {
		qbConfig.SetupReturnUrl = req.ReturnUrl
	}
	err = update.SetMerchantConfig(ctx, merchantId, quickbooks.KeyMerchantQuickBooksConfig, utility.MarshalToJsonString(qbConfig))
	utility.AssertError(err, "Unable to prepare QuickBooks authorization")
	utility.AssertError(quickbooks.RegisterQuickBooksOAuthState(ctx, merchantId, oauthState), "Unable to prepare QuickBooks authorization")

	apiKeys, err := quickbooks.GetCloudQuickBooksPartnerAPIKeys(ctx)
	utility.AssertError(err, "Get QuickBooks APIKeys Error")
	qbClient, err := quickbooksdk.NewClient(apiKeys.ClientId, apiKeys.ClientSecret, "", config.GetConfigInstance().IsProd(), "", nil)
	utility.AssertError(err, "Connection QuickBooks Client Error")
	url, err := qbClient.FindAuthorizationUrl("com.intuit.quickbooks.accounting", oauthState, link.GetQuickbooksAuthorizationLink())
	utility.AssertError(err, "Get QuickBooks Authorization URL Error")
	return &integration.ConnectionQuickBooksRes{AuthorizationURL: url}, nil
}
