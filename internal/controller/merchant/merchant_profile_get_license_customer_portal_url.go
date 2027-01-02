package merchant

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	go_redismq "github.com/jackyang-hk/go-redismq"

	"unibee/api/merchant/profile"
	_interface "unibee/internal/interface/context"
	"unibee/utility"
)

type NewLicenseCustomerPortalUrlReq struct {
	MerchantId uint64 `json:"merchantId"`
	ReturnUrl  string `json:"returnUrl"`
	CancelUrl  string `json:"cancelUrl"`
}

// invokeLicenseCustomerPortalURL is a seam for unit tests; production uses RedisMQ.
var invokeLicenseCustomerPortalURL = go_redismq.Invoke

func (c *ControllerProfile) GetLicenseCustomerPortalUrl(ctx context.Context, req *profile.GetLicenseCustomerPortalUrlReq) (res *profile.GetLicenseCustomerPortalUrlRes, err error) {
	// Only the authenticated merchant context is trusted. Never accept ownerEmail
	// or userId from the caller: the license service resolves the merchant owner
	// from merchantId inside its own environment.
	merchantId := _interface.GetMerchantId(ctx)
	portalUrlRes := invokeLicenseCustomerPortalURL(ctx, &go_redismq.InvoiceRequest{
		Group:  "GID_UniBee_License",
		Method: "GetLicenseCustomerPortalUrl",
		Request: utility.MarshalToJsonString(&NewLicenseCustomerPortalUrlReq{
			MerchantId: merchantId,
			ReturnUrl:  req.ReturnUrl,
			CancelUrl:  req.CancelUrl,
		}),
	}, 0)
	if !portalUrlRes.Status {
		return nil, gerror.New(fmt.Sprintf("Server error:%s", portalUrlRes.Response))
	}
	return &profile.GetLicenseCustomerPortalUrlRes{Url: fmt.Sprintf("%s", portalUrlRes.Response)}, nil
}
