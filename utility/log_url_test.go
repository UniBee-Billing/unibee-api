package utility

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestSecurityLogURLRedaction(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		hidden      []string
	}{
		{"query", "https://example.test/path?token=token-value&setupToken=invite-value&st=invoice-value&state=state-value&code=code-value&api_key=api-value&sign=sign-value&planId=31", []string{"token-value", "invite-value", "invoice-value", "state-value", "code-value", "api-value", "sign-value"}},
		{"form signature", "/callback?params%5Bsign%5D=form-value&params%5Baccount%5D=order-1", []string{"form-value"}},
		{"relative encoded key", "/path?%74oken=encoded-value&token=second-value&planId=31", []string{"encoded-value", "second-value"}},
		{"userinfo fragment", "https://user-value:password-value@example.test/path#fragment-value", []string{"user-value", "password-value", "fragment-value"}},
		{"nested", "/path?returnUrl=" + url.QueryEscape("https://example.test/back?session=nested-value&ok=1"), []string{"nested-value"}},
		{"double encoded", "/path?returnUrl=" + url.QueryEscape(url.QueryEscape("https://example.test/back?st=double-value")), []string{"double-value"}},
		{"malformed query", "/path?token=query-value&bad=%zz", []string{"query-value"}},
		{"semicolon", "/path?token=semicolon-value;bad=1", []string{"semicolon-value"}},
		{"malformed URL", "https://example.test/%zz?token=bad-value", []string{"bad-value"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			output := SanitizeURLForLog(tc.input)
			decoded := output
			for i := 0; i < 6; i++ {
				value, err := url.QueryUnescape(decoded)
				if err != nil || value == decoded {
					break
				}
				decoded = value
			}
			for _, secret := range tc.hidden {
				if strings.Contains(decoded, secret) {
					t.Fatalf("sensitive value survived redaction")
				}
			}
			if tc.name == "query" && !strings.Contains(output, "planId=31") {
				t.Fatal("ordinary query disappeared")
			}
		})
	}
}
func TestSecurityLogURLLeavesRequestUntouched(t *testing.T) {
	request, err := http.NewRequest("GET", "https://example.test/callback?state=state-value&code=code-value&x=1&x=2", nil)
	if err != nil {
		t.Fatal(err)
	}
	originalURL, originalQuery := request.URL.String(), request.URL.RawQuery
	_ = SanitizeURLForLog(request.URL.String())
	if request.URL.String() != originalURL || request.URL.RawQuery != originalQuery {
		t.Fatal("request mutated")
	}
	if request.URL.Query().Get("code") != "code-value" {
		t.Fatal("callback credential changed")
	}
	for _, plain := range []string{"", "/plain/path", "ordinary text"} {
		if SanitizeURLForLog(plain) != plain {
			t.Fatal("plain value changed")
		}
	}
	nested := "https://example.test/callback?token=deep-value"
	for i := 0; i < 8; i++ {
		nested = "https://example.test/callback?returnUrl=" + url.QueryEscape(nested)
	}
	if strings.Contains(SanitizeURLForLog(nested), "deep-value") {
		t.Fatal("deep nesting leaked")
	}
}

func FuzzSecurityLogURLNeverPanics(f *testing.F) {
	for _, input := range []string{"", "/path?token=value", "https://example.test/?next=%zz", "http://[::1", "/x?x=1&x=2", "https://user:pass@example.test/#fragment"} {
		f.Add(input)
	}
	f.Fuzz(func(t *testing.T, input string) { _ = SanitizeURLForLog(input) })
}
