package utility

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSecurityChannelLogJSONCopy(t *testing.T) {
	params := map[string]interface{}{"order_id": "order-1", "amount": "100.00", "sign": "signature-value", "notify_sig": "notify-value", "params[sign]": "bracket-value", "client_secret": "client-value", "nested": map[string]interface{}{"returnUrl": "https://example.test/back?token=url-value"}}
	before, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	logged := SanitizeJSONForLog(string(before))
	after, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("provider parameters changed")
	}
	for _, value := range []string{"signature-value", "notify-value", "client-value", "url-value", "bracket-value"} {
		if strings.Contains(logged, value) {
			t.Fatal("credential survived log redaction")
		}
	}
	var view map[string]interface{}
	if err := json.Unmarshal([]byte(logged), &view); err != nil {
		t.Fatal(err)
	}
	if view["order_id"] != "order-1" || view["amount"] != "100.00" {
		t.Fatal("business log context missing")
	}
	if !strings.Contains(SanitizeJSONForLog(`{"sign":"invalid-value"`), "omitted") {
		t.Fatal("invalid body logged")
	}
}

func TestSecurityChannelLogPreservesJSONNumbers(t *testing.T) {
	body := `{"order_id":9007199254740993,"amount":1.2300,"secretKey":"hidden-value"}`
	logged := SanitizeJSONForLog(body)
	if !strings.Contains(logged, `"order_id":9007199254740993`) || !strings.Contains(logged, `"amount":1.2300`) {
		t.Fatal("log redaction rounded business identifiers or amounts")
	}
	if strings.Contains(logged, "hidden-value") {
		t.Fatal("credential logged")
	}
	if SanitizeJSONForLog(`{"order_id":1} {"secretKey":"hidden-value"}`) != "<non-json body omitted>" {
		t.Fatal("trailing JSON accepted")
	}
}
