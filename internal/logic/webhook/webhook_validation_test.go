package webhook

import (
	"context"
	"strings"
	"testing"

	domainpolicy "unibee/internal/logic/webhook/domainpolicy"
	"unibee/utility"

	"github.com/stretchr/testify/require"
)

// assertEndpointRejected checks that endpoint creation/update fails at URL
// validation, before any database access. utility.Assert panics with a
// system_assert-prefixed message and is converted to a client error by middleware.
func assertEndpointRejected(t *testing.T, fn func()) {
	t.Helper()
	var recovered interface{}
	func() {
		defer func() { recovered = recover() }()
		fn()
	}()
	require.NotNil(t, recovered, "expected URL validation to reject the target")
	msg, ok := recovered.(string)
	require.True(t, ok, "unexpected panic value: %v", recovered)
	require.True(t, strings.HasPrefix(msg, utility.SystemAssertPrefix), "unexpected assert message: %s", msg)
}

func TestMerchantWebhookEndpointCreationRejectsInternalTargetWhenPublicOnlyEnabled(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	t.Setenv(domainpolicy.WebhookAllowedDomainsEnv, "")
	for _, rawURL := range []string{
		"http://127.0.0.1:6060/debug/pprof/",
		"http://169.254.169.254/latest/meta-data/",
		"http://[::1]/admin",
		"http://api-service.internal/hook",
	} {
		t.Run(rawURL, func(t *testing.T) {
			assertEndpointRejected(t, func() {
				_, _ = NewMerchantWebhookEndpoint(context.Background(), 7, rawURL, nil)
			})
		})
	}
}

func TestMerchantWebhookEndpointUpdateRejectsInternalTargetWhenPublicOnlyEnabled(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	t.Setenv(domainpolicy.WebhookAllowedDomainsEnv, "")
	for _, rawURL := range []string{
		"http://10.0.0.5/hook",
		"http://169.254.169.254/latest/meta-data/",
		"http://[fd00::1]/hook",
	} {
		t.Run(rawURL, func(t *testing.T) {
			assertEndpointRejected(t, func() {
				_ = UpdateMerchantWebhookEndpoint(context.Background(), 7, 99, rawURL, nil)
			})
		})
	}
}

func TestMerchantWebhookEndpointValidationAppliesBothControls(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	t.Setenv(domainpolicy.WebhookAllowedDomainsEnv, "hooks.example.com")
	// Public IP but not in the domain allowlist.
	assertEndpointRejected(t, func() {
		_, _ = NewMerchantWebhookEndpoint(context.Background(), 7, "http://93.184.216.34/notify", nil)
	})
	assertEndpointRejected(t, func() {
		_ = UpdateMerchantWebhookEndpoint(context.Background(), 7, 99, "http://93.184.216.34/notify", nil)
	})
	// In the domain allowlist but resolving to a private address is rejected
	// only if the hostname literally resolves to a private IP; here we use an
	// allowlisted private IP literal to avoid external DNS in unit tests.
	assertEndpointRejected(t, func() {
		_, _ = NewMerchantWebhookEndpoint(context.Background(), 7, "http://127.0.0.1/notify", nil)
	})
}
