package message

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"unibee/internal/consumer/webhook/event"
	domainpolicy "unibee/internal/logic/webhook/domainpolicy"
	entity "unibee/internal/model/entity/default"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/stretchr/testify/require"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func stubWebhookDeliveryLookups(t *testing.T, merchant *entity.Merchant, endpoint *entity.MerchantWebhook, logEntry *entity.MerchantWebhookLog) {
	t.Helper()
	origMerchant, origEndpoint, origLog := loadMerchantForWebhook, loadWebhookEndpoint, loadWebhookLogForResend
	origClient := webhookHTTPClient
	t.Cleanup(func() {
		loadMerchantForWebhook, loadWebhookEndpoint, loadWebhookLogForResend = origMerchant, origEndpoint, origLog
		webhookHTTPClient = origClient
	})
	loadMerchantForWebhook = func(context.Context, uint64) *entity.Merchant { return merchant }
	loadWebhookEndpoint = func(context.Context, uint64) (*entity.MerchantWebhook, error) {
		return endpoint, nil
	}
	loadWebhookLogForResend = func(context.Context, uint64) (*entity.MerchantWebhookLog, error) {
		return logEntry, nil
	}
	// Any unexpected HTTP delivery fails loudly instead of hitting the network.
	webhookHTTPClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		panic("webhook HTTP request should not be sent")
	})}
}

func stubWebhookEndpointLookupError(t *testing.T, logEntry *entity.MerchantWebhookLog, lookupErr error) {
	t.Helper()
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7}, nil, logEntry)
	orig := loadWebhookEndpoint
	t.Cleanup(func() { loadWebhookEndpoint = orig })
	loadWebhookEndpoint = func(context.Context, uint64) (*entity.MerchantWebhook, error) {
		return nil, lookupErr
	}
}

func testWebhookMessage(url string) *WebhookMessage {
	return &WebhookMessage{
		MerchantId: 7,
		EndpointId: 99,
		Url:        url,
		Event:      event.WebhookEvent("invoice.paid"),
		Data:       gjson.New(`{"event":"invoice.paid"}`),
	}
}

func TestWebhookEndpointMatches(t *testing.T) {
	const merchantId uint64 = 7
	const rawURL = "https://hooks.example.com/notify"
	for _, tc := range []struct {
		name     string
		endpoint *entity.MerchantWebhook
		expected bool
	}{
		{"active", &entity.MerchantWebhook{MerchantId: merchantId, IsDeleted: 0, WebhookUrl: rawURL}, true},
		{"nil", nil, false},
		{"soft deleted", &entity.MerchantWebhook{MerchantId: merchantId, IsDeleted: 1, WebhookUrl: rawURL}, false},
		{"url changed", &entity.MerchantWebhook{MerchantId: merchantId, IsDeleted: 0, WebhookUrl: "https://hooks.example.com/new"}, false},
		{"wrong merchant", &entity.MerchantWebhook{MerchantId: 8, IsDeleted: 0, WebhookUrl: rawURL}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, webhookEndpointMatches(tc.endpoint, merchantId, rawURL))
		})
	}
}

func TestSendWebhookRequestStopsRetryForDeletedEndpoint(t *testing.T) {
	const rawURL = "https://hooks.example.com/notify"
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 1, WebhookUrl: rawURL,
	}, nil)
	// true commits the queued message so RedisMQ stops reconsume retries.
	require.True(t, SendWebhookRequest(context.Background(), testWebhookMessage(rawURL), 3))
}

func TestSendWebhookRequestStopsRetryWhenEndpointURLChanged(t *testing.T) {
	const rawURL = "https://hooks.example.com/notify"
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 0, WebhookUrl: "https://hooks.example.com/updated",
	}, nil)
	require.True(t, SendWebhookRequest(context.Background(), testWebhookMessage(rawURL), 2))
}

func TestSendWebhookRequestRejectsDisallowedDomain(t *testing.T) {
	t.Setenv("WEBHOOK_ALLOWED_DOMAINS", "hooks.example.com, *.example.com")
	const rawURL = "https://evil.test/hook"
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 0, WebhookUrl: rawURL,
	}, nil)
	require.True(t, SendWebhookRequest(context.Background(), testWebhookMessage(rawURL), 1))
}

func TestResentWebhookStopsForDeletedEndpoint(t *testing.T) {
	const rawURL = "https://hooks.example.com/notify"
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 1, WebhookUrl: rawURL,
	}, &entity.MerchantWebhookLog{
		Id: 500, MerchantId: 7, EndpointId: 99, WebhookUrl: rawURL,
	})
	require.False(t, ResentWebhook(context.Background(), 500))
}

func TestResentWebhookStopsWhenEndpointURLChanged(t *testing.T) {
	const rawURL = "https://hooks.example.com/notify"
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 0, WebhookUrl: "https://hooks.example.com/new",
	}, &entity.MerchantWebhookLog{
		Id: 500, MerchantId: 7, EndpointId: 99, WebhookUrl: rawURL,
	})
	require.False(t, ResentWebhook(context.Background(), 500))
}

func TestResentWebhookRejectsDisallowedDomain(t *testing.T) {
	t.Setenv("WEBHOOK_ALLOWED_DOMAINS", "allowed.example.test")
	const rawURL = "https://hooks.example.com/notify"
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 0, WebhookUrl: rawURL,
	}, &entity.MerchantWebhookLog{
		Id: 500, MerchantId: 7, EndpointId: 99, WebhookUrl: rawURL,
	})
	require.False(t, ResentWebhook(context.Background(), 500))
}

func TestSendWebhookRequestRejectsInternalTargetWhenPublicOnlyEnabled(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	t.Setenv(domainpolicy.WebhookAllowedDomainsEnv, "")
	const rawURL = "http://127.0.0.1:6060/debug/pprof/"
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 0, WebhookUrl: rawURL,
	}, nil)
	// Commit the queued message so internal targets stop retrying.
	require.True(t, SendWebhookRequest(context.Background(), testWebhookMessage(rawURL), 1))
}

func TestResentWebhookRejectsInternalTargetWhenPublicOnlyEnabled(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	t.Setenv(domainpolicy.WebhookAllowedDomainsEnv, "")
	const rawURL = "http://169.254.169.254/latest/meta-data/"
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 0, WebhookUrl: rawURL,
	}, &entity.MerchantWebhookLog{
		Id: 500, MerchantId: 7, EndpointId: 99, WebhookUrl: rawURL,
	})
	require.False(t, ResentWebhook(context.Background(), 500))
}

func TestSendWebhookRequestWithSwitchOffKeepsLegacyNetworkBehavior(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "false")
	t.Setenv(domainpolicy.WebhookAllowedDomainsEnv, "")
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte("success"))
	}))
	defer server.Close()
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7, ApiKey: "key"}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 0, WebhookUrl: server.URL,
	}, nil)
	stubOutboundTestClient(t, server)
	origInsert := insertWebhookLog
	t.Cleanup(func() { insertWebhookLog = origInsert })
	insertWebhookLog = func(context.Context, *entity.MerchantWebhookLog) error { return nil }

	// With the switch off, an internal target is still delivered as before.
	require.True(t, SendWebhookRequest(context.Background(), testWebhookMessage(server.URL), 0))
}

func TestSendWebhookRequestWithSwitchOffStillEnforcesDomainAllowlist(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "false")
	t.Setenv(domainpolicy.WebhookAllowedDomainsEnv, "allowed.example.test")
	const rawURL = "https://hooks.example.com/notify"
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 0, WebhookUrl: rawURL,
	}, nil)
	require.True(t, SendWebhookRequest(context.Background(), testWebhookMessage(rawURL), 1))
}

func TestResentWebhookWithSwitchOffStillEnforcesDomainAllowlist(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "false")
	t.Setenv(domainpolicy.WebhookAllowedDomainsEnv, "allowed.example.test")
	const rawURL = "https://hooks.example.com/notify"
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 0, WebhookUrl: rawURL,
	}, &entity.MerchantWebhookLog{
		Id: 500, MerchantId: 7, EndpointId: 99, WebhookUrl: rawURL,
	})
	require.False(t, ResentWebhook(context.Background(), 500))
}

func TestSendAndResendEnforcePublicOnlyAndDomainAllowlistTogether(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	t.Setenv(domainpolicy.WebhookAllowedDomainsEnv, "hooks.example.com")
	// Public IP but not in the domain allowlist.
	const rawURL = "http://93.184.216.34/notify"
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 0, WebhookUrl: rawURL,
	}, &entity.MerchantWebhookLog{
		Id: 500, MerchantId: 7, EndpointId: 99, WebhookUrl: rawURL,
	})
	require.True(t, SendWebhookRequest(context.Background(), testWebhookMessage(rawURL), 1))
	require.False(t, ResentWebhook(context.Background(), 500))
}

func TestActiveWebhookEndpointAllowsActive(t *testing.T) {
	const rawURL = "https://hooks.example.com/notify"
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 0, WebhookUrl: rawURL,
	}, nil)
	active, err := activeWebhookEndpoint(context.Background(), 7, 99, rawURL)
	require.NoError(t, err)
	require.True(t, active)
}

func TestActiveWebhookEndpointDistinguishesLookupError(t *testing.T) {
	dbErr := errors.New("db unavailable")
	stubWebhookEndpointLookupError(t, nil, dbErr)
	active, err := activeWebhookEndpoint(context.Background(), 7, 99, "https://hooks.example.com/notify")
	require.False(t, active)
	require.ErrorIs(t, err, dbErr)
}

func TestSendWebhookRequestRetriesOnEndpointLookupError(t *testing.T) {
	stubWebhookEndpointLookupError(t, nil, errors.New("db unavailable"))
	// false means ReconsumeLater: keep the queued message for retry after DB recovery.
	require.False(t, SendWebhookRequest(context.Background(), testWebhookMessage("https://hooks.example.com/notify"), 3))
}

func TestResentWebhookReturnsFalseOnEndpointLookupError(t *testing.T) {
	const rawURL = "https://hooks.example.com/notify"
	stubWebhookEndpointLookupError(t, &entity.MerchantWebhookLog{
		Id: 500, MerchantId: 7, EndpointId: 99, WebhookUrl: rawURL,
	}, errors.New("db unavailable"))
	require.False(t, ResentWebhook(context.Background(), 500))
}
