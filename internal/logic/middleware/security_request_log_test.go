package middleware

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"unibee/internal/model"
	"unibee/utility"
)

func TestSecurityLogBodyNestedURLs(t *testing.T) {
	body := `{"planId":31,"code":"oauth-value","state":"state-value","returnUrl":"https://example.test/back?token=url-value&ok=1","nested":["/invoice?st=invoice-value",{"next":"/back?session=nested-value"}],"email":"contact@example.test"}`
	original := body
	redacted := sanitizeRequestBodyForLog(body)
	if body != original {
		t.Fatal("original body changed")
	}
	for _, value := range []string{"oauth-value", "state-value", "url-value", "invoice-value", "nested-value"} {
		if strings.Contains(redacted, value) {
			t.Fatal("sensitive body value survived")
		}
	}
	var decoded map[string]interface{}
	if err := json.Unmarshal([]byte(redacted), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["planId"] != float64(31) || decoded["email"] != "contact@example.test" {
		t.Fatal("ordinary context lost")
	}
	if sanitizeRequestBodyForLog(`"scalar-secret"`) != "<scalar body omitted>" {
		t.Fatal("scalar body logged")
	}
}
func TestSecurityLogIdentitySummary(t *testing.T) {
	token := &model.TokenClaims{TokenType: "merchant", MerchantId: 1, Id: 9, Email: "private@example.test", PermissionKey: "permission-value", Lang: "en"}
	original := *token
	summary := requestLogTokenSummary(token)
	if strings.Contains(summary, token.Email) || strings.Contains(summary, token.PermissionKey) {
		t.Fatal("identity details logged")
	}
	if summary != "type=merchant merchantId=1 id=9" {
		t.Fatalf("unexpected summary %q", summary)
	}
	if !reflect.DeepEqual(*token, original) {
		t.Fatal("claims mutated")
	}
	if requestLogTokenSummary(nil) != "none" {
		t.Fatal("nil token unsupported")
	}
}

func TestSecurityLogPreservesHTTPBusinessInputs(t *testing.T) {
	const body = `{"code":"body-code","planId":31,"returnUrl":"https://example.test/back?st=body-st"}`
	request, err := http.NewRequest("POST", "https://example.test/callback?code=a%2Bb&state=original-state&x=1&x=2&returnUrl=https%3A%2F%2Fexample.test%2Fback%3Ftoken%3Dredirect-token", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer original-authorization")
	request.Header.Set("Cookie", "session=original-cookie")
	beforeURL, beforeQuery, beforeHeader, beforeLength := request.URL.String(), request.URL.RawQuery, request.Header.Clone(), request.ContentLength
	_ = utility.SanitizeURLForLog(request.URL.String())
	_ = sanitizeRequestBodyForLog(body)
	if request.URL.String() != beforeURL || request.URL.RawQuery != beforeQuery || !reflect.DeepEqual(request.Header, beforeHeader) || request.ContentLength != beforeLength {
		t.Fatal("HTTP request metadata changed")
	}
	received, err := io.ReadAll(request.Body)
	if err != nil || string(received) != body {
		t.Fatalf("business handler received changed body: %v", err)
	}
	if request.URL.Query().Get("code") != "a+b" || request.URL.Query().Get("state") != "original-state" || len(request.URL.Query()["x"]) != 2 {
		t.Fatal("callback or duplicate query parameters changed")
	}
}
