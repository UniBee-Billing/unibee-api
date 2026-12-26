package integrations

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"net/http"
	"unibee/internal/logic/analysis/quickbooks"
)

func QuickBooksAuthorizationEntry(r *ghttp.Request) {
	code := r.GetQuery("code")
	realmId := r.GetQuery("realmId")
	state := r.GetQuery("state")
	if code == nil || realmId == nil || state == nil {
		g.Log().Errorf(r.Context(), "QuickBooksAuthorizationEntry no code or realmId or state")
		r.Response.Status = http.StatusForbidden
		r.Exit()
		return
	}
	if len(code.String()) == 0 || len(realmId.String()) == 0 || len(state.String()) == 0 {
		g.Log().Errorf(r.Context(), "QuickBooksAuthorizationEntry no code or realmId or state")
		r.Response.Status = http.StatusForbidden
		r.Exit()
		return
	}
	merchantId, config := quickbooks.FindMerchantIdByQuickBooksOAuthState(r.Context(), state.String())
	if merchantId == 0 || config == nil {
		r.Response.WriteStatus(http.StatusForbidden, "Invalid OAuth state")
		return
	}
	if !quickbooks.ConsumeQuickBooksOAuthState(r.Context(), merchantId, state.String()) {
		r.Response.WriteStatus(http.StatusForbidden, "Invalid OAuth state")
		return
	}
	g.Log().Infof(r.Context(), "QuickBooksAuthorizationEntry realmId:%s, merchantId:%d", realmId, merchantId)
	var returnUrl = ""
	if config != nil && config.SetupReturnUrl != "" {
		returnUrl = config.SetupReturnUrl
	}

	err := quickbooks.SetupMerchantQuickBooksConfig(r.Context(), merchantId, &quickbooks.MerchantQuickBooksConfig{
		SetupReturnUrl: returnUrl,
		OAuthState:     "",
		Code:           code.String(),
		RealmId:        realmId.String(),
	})
	if err != nil {
		g.Log().Errorf(r.Context(), "SetupMerchantQuickBooksConfig err:%s", err.Error())
		r.Response.Status = http.StatusForbidden
		r.Exit()
		return
	}
	r.Response.Status = http.StatusOK
	if len(returnUrl) > 0 {
		r.Response.RedirectTo(returnUrl)
	} else {
		r.Response.Write("success")
	}
}
