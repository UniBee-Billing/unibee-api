package api

import (
	"bytes"
	"context"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"strings"
	"testing"
	"unibee/utility"
)

func captureGatewayAPILog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var output bytes.Buffer
	logger := g.Log()
	writer, level := logger.GetWriter(), logger.GetLevel()
	logger.SetWriter(&output)
	logger.SetLevel(glog.LEVEL_ALL)
	t.Cleanup(func() { logger.SetWriter(writer); logger.SetLevel(level) })
	return &output
}

func TestSecurityOutboundLogUnitpaySignatureUnchanged(t *testing.T) {
	output := captureGatewayAPILog(t)
	for _, tc := range []struct{ account, currency, desc, sum, want string }{
		{"order-1", "USD", "test purchase", "100.00", "5f0d5cba03246329cbb30f3c0abbefe4e576fad7ff39621948671e0071d20c44"},
		{"order-2", "EUR", "测试订单", "9.99", "cf4d8d4f61b98ebdbf25f8837fc679163e9fe5b0200b4395ac61134831d152f8"},
	} {
		got := getUnitPayFormSignature(tc.account, tc.currency, tc.desc, tc.sum, "synthetic-unitpay-key")
		if got != tc.want {
			t.Fatal("Unitpay signature changed")
		}
		if strings.Contains(output.String(), got) || strings.Contains(output.String(), "synthetic-unitpay-key") {
			t.Fatal("signature material logged")
		}
	}
}

func TestSecurityOutboundLogUnitpayFailureCopy(t *testing.T) {
	output := captureGatewayAPILog(t)
	secret := utility.GenerateSecureRandomAlphanumeric(32)
	params := map[string]interface{}{"account": "order-1", "sum": "100.00", "returnUrl": "https://example.test/back?token=callback-value"}
	// A newline is an invalid HTTP method: NewRequest returns before any connection.
	result, err := SendUnitPayPaymentRequest(context.Background(), secret, "\n", "/api?method=pay", params, true)
	if err == nil || result != nil {
		t.Fatal("invalid method must fail before network I/O")
	}
	// Keep the sender's existing secretKey insertion; only its log copy is hidden.
	if params["secretKey"] != secret || params["account"] != "order-1" || params["sum"] != "100.00" || params["returnUrl"] != "https://example.test/back?token=callback-value" {
		t.Fatal("sender parameters changed")
	}
	logged := output.String()
	if !strings.Contains(logged, "UnitPay_Start") || !strings.Contains(logged, "UnitPay_End") {
		t.Fatal("request log context lost")
	}
	if strings.Contains(logged, secret) || strings.Contains(logged, "callback-value") {
		t.Fatal("request credentials logged")
	}
}

func TestSecurityOutboundLogCryptadiumFailureCopy(t *testing.T) {
	output := captureGatewayAPILog(t)
	secret := utility.GenerateSecureRandomAlphanumeric(32)
	params := map[string]interface{}{"order_id": "order-1", "returnUrl": "https://example.test/back?token=callback-value"}
	result, err := SendCryptadiumPaymentRequest(context.Background(), "shop-1", secret, "\n", "/api?token=path-value", params)
	if err == nil || result != nil {
		t.Fatal("invalid method must fail before network I/O")
	}
	if params["ShopId"] != "shop-1" || params["order_id"] != "order-1" || params["returnUrl"] != "https://example.test/back?token=callback-value" {
		t.Fatal("sender parameters changed")
	}
	logged := output.String()
	if !strings.Contains(logged, "Cryptadium_Start") || !strings.Contains(logged, "Cryptadium_End") {
		t.Fatal("request log context lost")
	}
	for _, value := range []string{secret, "callback-value", "path-value"} {
		if strings.Contains(logged, value) {
			t.Fatal("request credential logged")
		}
	}
}

func TestSecurityOutboundLogResponseCopy(t *testing.T) {
	raw := []byte(`{"token":"response-token-value","result":{"paymentId":"payment-1","redirectUrl":"https://example.test/pay?session=response-session-value","amount":"100.00"}}`)
	original := string(raw)
	response, err := gjson.LoadJson(raw)
	if err != nil {
		t.Fatal(err)
	}
	before := response.String()
	logged := utility.SanitizeJSONForLog(response.String())
	if string(raw) != original || response.String() != before || response.Get("token").String() != "response-token-value" || response.Get("result.redirectUrl").String() != "https://example.test/pay?session=response-session-value" {
		t.Fatal("business response changed")
	}
	if strings.Contains(logged, "response-token-value") || strings.Contains(logged, "response-session-value") {
		t.Fatal("response credential logged")
	}
	if response.Get("result.paymentId").String() != "payment-1" || response.Get("result.amount").String() != "100.00" {
		t.Fatal("payment fields changed")
	}
}

func TestSecurityOutboundLogBlockonomicsFailureCopy(t *testing.T) {
	output := captureGatewayAPILog(t)
	secret := utility.GenerateSecureRandomAlphanumeric(32)
	params := map[string]interface{}{"order_id": "order-1", "returnUrl": "https://example.test/back?token=callback-value"}
	before, err := gjson.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	// An invalid path escape makes http.NewRequest fail before connecting.
	result, err := SendBlockonomicsRequest(context.Background(), secret, "POST", "/%zz?token=path-value", params)
	if err == nil || result != nil {
		t.Fatal("invalid URL must fail before network I/O")
	}
	after, marshalErr := gjson.Marshal(params)
	if marshalErr != nil || string(before) != string(after) {
		t.Fatal("request parameters changed")
	}
	logged := output.String()
	if !strings.Contains(logged, "Blockonomics_Start") || !strings.Contains(logged, "Blockonomics_End") {
		t.Fatal("request log context missing")
	}
	for _, value := range []string{secret, "path-value", "callback-value"} {
		if strings.Contains(logged, value) {
			t.Fatal("request credential logged")
		}
	}
	if !strings.Contains(err.Error(), "path-value") {
		t.Fatal("original request error unexpectedly rewritten")
	}
}
