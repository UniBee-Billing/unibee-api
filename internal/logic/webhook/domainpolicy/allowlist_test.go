package domainpolicy

import (
	"os"
	"testing"

	"unibee/utility"

	"github.com/stretchr/testify/require"
)

func TestValidateWebhookDomainUnsetOrEmptyDoesNotRestrict(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  string
		set  bool
	}{
		{"unset", "", false},
		{"empty", "", true},
		{"whitespace and commas only", " ,  , ", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.set {
				t.Setenv(WebhookAllowedDomainsEnv, tc.env)
			} else {
				t.Setenv(WebhookAllowedDomainsEnv, "")
				require.NoError(t, os.Unsetenv(WebhookAllowedDomainsEnv))
			}
			for _, rawURL := range []string{
				"http://127.0.0.1:8080/hook",
				"https://api.example.com/webhook",
				"https://anything.example.test/callback",
			} {
				require.NoError(t, ValidateWebhookDomain(rawURL))
			}
		})
	}
}

func TestValidateWebhookDomainExactEntries(t *testing.T) {
	t.Setenv(WebhookAllowedDomainsEnv, " hooks.example.com , API.EXAMPLE.COM , , ")
	for _, rawURL := range []string{
		"https://hooks.example.com/webhook",
		"https://HOOKS.EXAMPLE.COM:8443/hook?a=1",
		"http://api.example.com/callback",
		"https://API.EXAMPLE.COM./notify",
	} {
		require.NoError(t, ValidateWebhookDomain(rawURL), rawURL)
	}
	for _, rawURL := range []string{
		"https://evil.test/hook",
		"https://sub.hooks.example.com/hook",
		"https://hooks.example.com.evil.test/hook",
		"https://api.example.com.evil.test/hook",
	} {
		err := ValidateWebhookDomain(rawURL)
		require.Error(t, err, rawURL)
		require.Contains(t, err.Error(), WebhookAllowedDomainsEnv)
	}
}

func TestValidateWebhookDomainWildcardSubdomains(t *testing.T) {
	t.Setenv(WebhookAllowedDomainsEnv, "*.example.com")
	for _, rawURL := range []string{
		"https://a.example.com/hook",
		"https://A.EXAMPLE.COM:443/hook",
		"https://a.b.example.com/hook",
	} {
		require.NoError(t, ValidateWebhookDomain(rawURL), rawURL)
	}
	for _, rawURL := range []string{
		"https://example.com/hook",
		"https://evil-example.com/hook",
		"https://example.com.evil.test/hook",
	} {
		err := ValidateWebhookDomain(rawURL)
		require.Error(t, err, rawURL)
		require.Contains(t, err.Error(), WebhookAllowedDomainsEnv)
	}
}

func TestValidateWebhookDomainMixedExactAndWildcard(t *testing.T) {
	t.Setenv(WebhookAllowedDomainsEnv, "hooks.example.com, *.example.com, api.example.com")
	require.NoError(t, ValidateWebhookDomain("https://hooks.example.com/hook"))
	require.NoError(t, ValidateWebhookDomain("https://a.example.com/hook"))
	require.NoError(t, ValidateWebhookDomain("https://api.example.com/hook"))
	require.Error(t, ValidateWebhookDomain("https://evil.test/hook"))
}

func TestValidateWebhookDomainRejectsEmptyHost(t *testing.T) {
	t.Setenv(WebhookAllowedDomainsEnv, "*.example.com")
	err := ValidateWebhookDomain("https:///hook")
	require.Error(t, err)
	require.Contains(t, err.Error(), "host is empty")
}

func TestAssertWebhookDomainAllowed(t *testing.T) {
	t.Setenv(WebhookAllowedDomainsEnv, "hooks.example.com, *.example.com")
	require.NotPanics(t, func() { AssertWebhookDomainAllowed("https://hooks.example.com/hook") })
	require.PanicsWithValue(t, utility.SystemAssertPrefix+`webhook domain "evil.test" is not allowed by WEBHOOK_ALLOWED_DOMAINS`, func() {
		AssertWebhookDomainAllowed("https://evil.test/hook")
	})
}
