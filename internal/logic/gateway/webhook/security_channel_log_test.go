package webhook

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sort"
	"strings"
	"testing"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

func TestSecurityChannelLogFireKassaVerificationUnchanged(t *testing.T) {
	var captured bytes.Buffer
	logger := g.Log()
	writer, level := logger.GetWriter(), logger.GetLevel()
	logger.SetWriter(&captured)
	logger.SetLevel(glog.LEVEL_ALL)
	t.Cleanup(func() { logger.SetWriter(writer); logger.SetLevel(level) })
	params := url.Values{"id": {"transaction-1"}, "order_id": {"order-1"}, "amount": {"100.00"}, "currency": {"USD"}, "status": {"success"}}
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var signed strings.Builder
	for _, key := range keys {
		signed.WriteString(strings.ToLower(params.Get(key)))
	}
	signed.WriteString("1700000000")
	secret := utility.GenerateSecureRandomAlphanumeric(32)
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write([]byte(strings.ToLower(signed.String())))
	signature := hex.EncodeToString(mac.Sum(nil))
	gateway := &entity.MerchantGateway{Id: 71, GatewayKey: secret}
	for _, valid := range []bool{true, false} {
		request := httptest.NewRequest("POST", "https://example.test/webhook?"+params.Encode(), nil)
		request.Header.Set("X-Time", "1700000000")
		value := signature
		if !valid {
			value = "invalid-signature-value"
		}
		request.Header.Set("X-Sign", value)
		originalURL, originalHeader := request.URL.String(), request.Header.Clone()
		actual := (&FireKassaWebhook{}).verifyWebhookSignature(&ghttp.Request{Request: request, Server: g.Server("security-channel-log-test")}, gateway, nil)
		if actual != valid {
			t.Fatalf("verification changed: got %v want %v", actual, valid)
		}
		if request.URL.String() != originalURL || !reflect.DeepEqual(request.Header, originalHeader) || gateway.GatewayKey != secret {
			t.Fatal("verification input mutated")
		}
	}
	output := captured.String()
	if !strings.Contains(output, "signature verification failed") {
		t.Fatal("failure context missing")
	}
	for _, value := range []string{secret, signature, "invalid-signature-value", signed.String()} {
		if strings.Contains(output, value) {
			t.Fatal("signature material leaked into log")
		}
	}
}
