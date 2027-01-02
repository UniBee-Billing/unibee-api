package detail

import (
	"encoding/json"
	"testing"

	"github.com/gogf/gf/v2/encoding/gjson"

	_interface "unibee/internal/interface"
)

func testFullGatewayForPortal() *Gateway {
	return &Gateway{
		Id:                            101,
		Name:                          "Stripe",
		Description:                   "Card payments",
		GatewayName:                   "stripe",
		DisplayName:                   "Credit Card",
		GatewayIcons:                  []string{"visa.svg"},
		GatewayWebsiteLink:            "https://stripe.com",
		GatewayWebhookIntegrationLink: "https://docs.example.test/webhooks",
		GatewayLogo:                   "stripe.svg",
		GatewayKey:                    "pk_****",
		GatewaySecret:                 "sk_****",
		SubGateway:                    "card",
		GatewayType:                   1,
		CountryConfig:                 map[string]bool{"US": true},
		CreateTime:                    1700000000,
		MinimumAmount:                 1000,
		Currency:                      "USD",
		Bank: &GatewayBank{
			AccountHolder: "Seller LLC",
			AccountNumber: "123456",
			IBAN:          "IBAN123",
		},
		WebhookEndpointUrl:      "https://api.example.test/webhook",
		WebhookSecret:           "whsec_****",
		Sort:                    1,
		IsSetupFinished:         true,
		CurrencyExchange:        []*GatewayCurrencyExchange{{FromCurrency: "USD", ToCurrency: "EUR", ExchangeRate: 0.9}},
		CurrencyExchangeEnabled: true,
		GatewayPaymentTypes: []*_interface.GatewayPaymentType{
			{Name: "Card", PaymentType: "card", CountryName: "Global", Category: "card"},
		},
		SetupGatewayPaymentTypes: []*_interface.GatewayPaymentType{{Name: "Setup only", PaymentType: "setup"}},
		PublicKeyName:            "Publishable key",
		PrivateSecretName:        "Secret key",
		SubGatewayName:           "Sub gateway",
		AutoChargeEnabled:        true,
		IsDefault:                true,
		CompanyIssuer:            &GatewayCompanyIssuer{IssueCompanyName: "Example Seller LLC"},
		Metadata:                 map[string]interface{}{"secret": "value"},
	}
}

func TestUserPortalAccountDetailNarrowsGateway(t *testing.T) {
	account := &UserPortalAccountDetail{
		UserAccountDetail: UserAccountDetail{
			Id:         42,
			MerchantId: 7,
			Email:      "user@example.test",
			GatewayId:  101,
		},
		Gateway: UserGatewayFromGateway(testFullGatewayForPortal()),
	}

	// Both standard JSON and GoFrame's marshaler (used by API responses) must
	// expose the narrowed gateway with no duplicate "gateway" key from the
	// embedded UserAccountDetail.
	for name, marshal := range map[string]func(interface{}) ([]byte, error){
		"encoding/json": json.Marshal,
		"gjson":         gjson.Marshal,
	} {
		t.Run(name, func(t *testing.T) {
			raw, err := marshal(account)
			if err != nil {
				t.Fatalf("marshal failed: %v", err)
			}
			fields := map[string]interface{}{}
			if err := json.Unmarshal(raw, &fields); err != nil {
				t.Fatalf("unmarshal failed: %v", err)
			}
			for _, key := range []string{"id", "merchantId", "email", "gatewayId", "gateway"} {
				if _, ok := fields[key]; !ok {
					t.Errorf("user portal account should keep %q", key)
				}
			}
			gatewayFields, ok := fields["gateway"].(map[string]interface{})
			if !ok {
				t.Fatalf("gateway should be a JSON object, got %T", fields["gateway"])
			}
			for _, key := range []string{"gatewayId", "name", "gatewayName", "displayName", "gatewayIcons", "gatewayLogo", "gatewayType", "gatewayPaymentTypes", "minimumAmount", "currency", "bank"} {
				if _, ok := gatewayFields[key]; !ok {
					t.Errorf("user portal gateway should keep %q", key)
				}
			}
			for _, key := range []string{"description", "gatewayKey", "gatewaySecret", "webhookSecret", "webhookEndpointUrl", "gatewayWebsiteLink", "gatewayWebhookIntegrationLink", "subGateway", "countryConfig", "createTime", "sort", "IsSetupFinished", "currencyExchange", "currencyExchangeEnabled", "setupGatewayPaymentTypes", "archive", "publicKeyName", "privateSecretName", "subGatewayName", "autoChargeEnabled", "isDefault", "companyIssuer", "metadata"} {
				if _, ok := gatewayFields[key]; ok {
					t.Errorf("user portal gateway must not disclose %q", key)
				}
			}
		})
	}
}

func TestMerchantUserAccountDetailKeepsFullGateway(t *testing.T) {
	// Merchant admin / API key responses still use UserAccountDetail with full Gateway.
	account := &UserAccountDetail{Gateway: testFullGatewayForPortal()}
	raw, err := json.Marshal(account)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	fields := map[string]interface{}{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	gatewayFields, ok := fields["gateway"].(map[string]interface{})
	if !ok {
		t.Fatalf("gateway should be a JSON object, got %T", fields["gateway"])
	}
	for _, key := range []string{"webhookEndpointUrl", "companyIssuer", "gatewayKey", "gatewaySecret", "webhookSecret"} {
		if _, ok := gatewayFields[key]; !ok {
			t.Errorf("merchant user detail gateway should keep %q", key)
		}
	}
}
