package outbound

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	domainpolicy "unibee/internal/logic/webhook/domainpolicy"

	"github.com/stretchr/testify/require"
)

const publicTargetURL = "http://hooks.example.test/notify"

func localRedirectClient(t *testing.T, server *httptest.Server, tlsConfig *tls.Config) *http.Client {
	t.Helper()
	addr := server.Listener.Addr().String()
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, addr)
		},
		TLSClientConfig: tlsConfig,
	}
	return &http.Client{Transport: transport}
}

func TestNewClientSwitchOffPreservesLegacyTransport(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "false")
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:3128")
	client := NewClient()
	transport, ok := client.Transport.(*http.Transport)
	require.True(t, ok)
	require.NotNil(t, transport.Proxy, "legacy mode keeps ProxyFromEnvironment")
	proxyURL, err := transport.Proxy(&http.Request{URL: mustParseURL(t, publicTargetURL)})
	require.NoError(t, err)
	require.Equal(t, "http://127.0.0.1:3128", proxyURL.String())
	// TLS behavior is unchanged in this change.
	require.NotNil(t, transport.TLSClientConfig)
	require.True(t, transport.TLSClientConfig.InsecureSkipVerify)
	// Redirects are still followed in legacy mode.
	require.NoError(t, client.CheckRedirect(nil, []*http.Request{{}, {}}))
	// Internal addresses are still dialable in legacy mode.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("success"))
	}))
	defer server.Close()
	status, body, err := Send(context.Background(), client, server.URL, http.MethodPost, nil, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, []byte("success"), body)
}

func TestNewClientSwitchOnHardensTransport(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:3128")
	client := NewClient()
	transport, ok := client.Transport.(*http.Transport)
	require.True(t, ok)
	proxyURL, err := transport.Proxy(&http.Request{URL: mustParseURL(t, publicTargetURL)})
	require.NoError(t, err)
	require.Nil(t, proxyURL, "public-only mode must not use environment proxy")
	require.ErrorIs(t, client.CheckRedirect(nil, nil), http.ErrUseLastResponse)
	// TLS behavior is unchanged in this change and handled separately.
	require.NotNil(t, transport.TLSClientConfig)
	require.True(t, transport.TLSClientConfig.InsecureSkipVerify)
	_, err = transport.DialContext(context.Background(), "tcp", "127.0.0.1:80")
	require.ErrorIs(t, err, domainpolicy.ErrWebhookTargetBlocked)
}

func TestSendWithSwitchOffFollowsRedirectAndAllowsPrivateTarget(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "false")
	t.Setenv("HTTP_PROXY", "")
	var redirected atomic.Int64
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		redirected.Add(1)
		_, _ = w.Write([]byte("success"))
	}))
	defer target.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer origin.Close()

	status, body, err := Send(context.Background(), NewClient(), origin.URL, http.MethodPost, nil, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, []byte("success"), body)
	require.Equal(t, int64(1), redirected.Load())
}

func TestSendWithSwitchOnBlocksPrivateTargets(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("success"))
	}))
	defer server.Close()

	_, _, err := Send(context.Background(), NewClient(), server.URL, http.MethodPost, nil, nil)
	require.EqualError(t, err, errDeliveryFailed.Error())
	require.NotContains(t, err.Error(), "127.0.0.1")
}

func TestSendWithSwitchOnDoesNotFollowRedirect(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	var redirected atomic.Int64
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		redirected.Add(1)
		_, _ = w.Write([]byte("success"))
	}))
	defer target.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer origin.Close()

	client := localRedirectClient(t, origin, nil)
	client.CheckRedirect = NewClient().CheckRedirect
	status, body, err := Send(context.Background(), client, publicTargetURL, http.MethodPost, nil, nil)
	require.Error(t, err)
	require.Equal(t, http.StatusFound, status)
	require.Nil(t, body)
	require.Equal(t, int64(0), redirected.Load(), "3xx must not be followed")
}

func TestSendWithSwitchOnRequiresDomainAllowlistAsWell(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	t.Setenv(domainpolicy.WebhookAllowedDomainsEnv, "hooks.example.com")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("success"))
	}))
	defer server.Close()
	client := localRedirectClient(t, server, nil)
	_, _, err := Send(context.Background(), client, publicTargetURL, http.MethodPost, nil, nil)
	require.EqualError(t, err, errDeliveryFailed.Error())
}

func TestSendReturnsFullResponseBodyForACK(t *testing.T) {
	for _, publicOnly := range []string{"false", "true"} {
		t.Run("WEBHOOK_PUBLIC_ONLY="+publicOnly, func(t *testing.T) {
			t.Setenv(domainpolicy.WebhookPublicOnlyEnv, publicOnly)
			// Leading spaces beyond the old 512-byte display limit must not
			// truncate the body used for the legacy ACK contract.
			paddedACK := strings.Repeat(" ", MaxLoggedResponseBodyBytes*2) + "success"
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(paddedACK))
			}))
			defer server.Close()

			status, body, err := Send(context.Background(), localRedirectClient(t, server, nil), publicTargetURL, http.MethodPost, nil, nil)
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, status)
			require.Equal(t, paddedACK, string(body))
			require.True(t, strings.Trim(string(body), " ") == "success")
			require.Equal(t, ackSuccessText, SanitizeResponse(status, err, true))
		})
	}
}

func TestNewZapierClientSwitchOffPreservesLegacyTransport(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "false")
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:3128")
	client := NewZapierClient()
	transport, ok := client.Transport.(*http.Transport)
	require.True(t, ok)
	require.Nil(t, transport.Proxy, "legacy Zapier client must not use environment proxy")
	require.Zero(t, client.Timeout, "legacy Zapier client has no total timeout")
	require.Zero(t, transport.ResponseHeaderTimeout, "legacy Zapier client has no response header timeout")
	require.NotNil(t, transport.DialContext)
	require.NotNil(t, transport.TLSClientConfig)
	require.True(t, transport.TLSClientConfig.InsecureSkipVerify)
	require.NoError(t, client.CheckRedirect(nil, []*http.Request{{}, {}}))
	require.Error(t, client.CheckRedirect(nil, make([]*http.Request, 11)))

	// Internal addresses remain dialable, and no environment proxy is used.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("success"))
	}))
	defer server.Close()
	status, body, err := SendWithURLValidation(context.Background(), client, server.URL, http.MethodPost, nil, nil, false)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, []byte("success"), body)
}

func TestNewZapierClientSwitchOnHardensTransport(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	client := NewZapierClient()
	transport, ok := client.Transport.(*http.Transport)
	require.True(t, ok)
	require.Nil(t, transport.Proxy)
	require.Zero(t, client.Timeout)
	require.ErrorIs(t, client.CheckRedirect(nil, nil), http.ErrUseLastResponse)
	_, err := transport.DialContext(context.Background(), "tcp", "127.0.0.1:80")
	require.ErrorIs(t, err, domainpolicy.ErrWebhookTargetBlocked)
}

func TestSendWithURLValidationSkipsDomainAllowlistWhenDisabled(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "false")
	t.Setenv(domainpolicy.WebhookAllowedDomainsEnv, "hooks.example.com")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("success"))
	}))
	defer server.Close()

	_, _, err := SendWithURLValidation(context.Background(), NewZapierClient(), server.URL, http.MethodPost, nil, nil, false)
	require.NoError(t, err)
	_, _, err = SendWithURLValidation(context.Background(), NewZapierClient(), server.URL, http.MethodPost, nil, nil, true)
	require.EqualError(t, err, errDeliveryFailed.Error())
}

func TestSanitizeResponseBoundsLoggedText(t *testing.T) {
	long := strings.Repeat("x", MaxLoggedResponseBodyBytes*4)
	require.Len(t, boundLoggedText(long), MaxLoggedResponseBodyBytes)
	require.Equal(t, "short", boundLoggedText("short"))
}

func TestSanitizeResponseDistinguishesACKStates(t *testing.T) {
	require.Equal(t, ackSuccessText, SanitizeResponse(http.StatusOK, nil, true))
	require.Equal(t, "HTTP 200 (no valid ACK)", SanitizeResponse(http.StatusOK, nil, false))
	require.Equal(t, "delivery failed (HTTP 502)", SanitizeResponse(http.StatusBadGateway,
		fmt.Errorf("%s (HTTP %d)", errUpstreamHTTPStatus, http.StatusBadGateway), false))
	require.Equal(t, "webhook delivery failed", SanitizeResponse(0, errDeliveryFailed, false))
	require.Equal(t, "webhook delivery timeout", SanitizeResponse(0, errDeliveryTimeout, false))
	// Unsanitized transport errors and response bodies must never leak.
	require.Equal(t, "webhook delivery failed", SanitizeResponse(0, &net.OpError{
		Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.ParseIP("10.68.0.1"), Port: 443},
		Err: domainpolicy.ErrWebhookTargetBlocked,
	}, false))
	require.NotContains(t, SanitizeResponse(http.StatusOK, nil, false), "internal secret body")
	for _, text := range []string{
		SanitizeResponse(http.StatusOK, nil, true),
		SanitizeResponse(http.StatusOK, nil, false),
		SanitizeResponse(http.StatusBadGateway, fmt.Errorf("%s (HTTP %d)", errUpstreamHTTPStatus, http.StatusBadGateway), false),
		SanitizeResponse(0, errDeliveryFailed, false),
	} {
		require.NotContains(t, text, "10.68.0.1")
		require.NotContains(t, text, "127.0.0.1")
	}
}

func mustParseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	require.NoError(t, err)
	return u
}
