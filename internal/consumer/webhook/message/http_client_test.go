package message

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	domainpolicy "unibee/internal/logic/webhook/domainpolicy"
	entity "unibee/internal/model/entity/default"

	"github.com/stretchr/testify/require"
)

const publicTestWebhookURL = "http://hooks.example.test/notify"

// stubOutboundTestClient redirects a public-looking URL to a local httptest
// server. The public-only client refuses private addresses, so tests that need
// a local server inject a transport with an explicit dial target.
func stubOutboundTestClient(t *testing.T, server *httptest.Server) {
	t.Helper()
	orig := webhookHTTPClient
	t.Cleanup(func() { webhookHTTPClient = orig })
	addr := server.Listener.Addr().String()
	webhookHTTPClient = &http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, network, addr)
			},
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 32,
		},
	}
}

func TestSendWebhookHTTPRequestReusesConnection(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	var newConnections atomic.Int64
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		require.Equal(t, "application/json", request.Header.Get("Content-Type"))
		_, _ = writer.Write([]byte("success"))
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			newConnections.Add(1)
		}
	}
	server.Start()
	defer server.Close()
	stubOutboundTestClient(t, server)

	for range 2 {
		statusCode, response, err := sendWebhookHTTPRequest(
			context.Background(),
			publicTestWebhookURL,
			http.MethodPost,
			[]byte(`{"event":"test"}`),
			map[string]string{"Content-Type": "application/json"},
		)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, statusCode)
		require.Equal(t, []byte("success"), response)
	}

	require.Equal(t, int64(1), newConnections.Load())
}

func TestSendWebhookHTTPRequestRejectsNonOKStatus(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusBadGateway)
		_, _ = writer.Write([]byte("secret internal upstream body"))
	}))
	defer server.Close()
	stubOutboundTestClient(t, server)

	statusCode, response, err := sendWebhookHTTPRequest(context.Background(), publicTestWebhookURL, http.MethodPost, nil, nil)

	require.Error(t, err)
	require.Equal(t, http.StatusBadGateway, statusCode)
	require.Nil(t, response)
	require.NotContains(t, err.Error(), "secret internal upstream body")
	require.Contains(t, err.Error(), "HTTP 502")
}

func TestDefaultWebhookClientRespectsPublicOnlySwitch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte("success"))
	}))
	defer server.Close()

	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	_, _, err := sendWebhookHTTPRequest(context.Background(), server.URL, http.MethodPost, nil, nil)
	require.EqualError(t, err, "webhook delivery failed")

	// With the switch off, the client keeps its previous internal-target behavior.
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "false")
	t.Setenv(domainpolicy.WebhookAllowedDomainsEnv, "")
	statusCode, response, err := sendWebhookHTTPRequest(context.Background(), server.URL, http.MethodPost, nil, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, statusCode)
	require.Equal(t, []byte("success"), response)
}

func TestSendWebhookRequestPreservesPayloadSignatureAndACK(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	origInsert := insertWebhookLog
	t.Cleanup(func() { insertWebhookLog = origInsert })
	insertWebhookLog = func(context.Context, *entity.MerchantWebhookLog) error { return nil }
	const apiKey = "merchant-api-key"
	var capturedBody string
	var capturedHeaders http.Header
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		b, _ := io.ReadAll(request.Body)
		capturedBody = string(b)
		capturedHeaders = request.Header.Clone()
		_, _ = writer.Write([]byte("success"))
	}))
	defer server.Close()
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7, ApiKey: apiKey}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 0, WebhookUrl: publicTestWebhookURL,
	}, nil)
	stubOutboundTestClient(t, server)

	require.True(t, SendWebhookRequest(context.Background(), testWebhookMessage(publicTestWebhookURL), 0))
	signature, algorithm := SignHMACWebhook(capturedBody, apiKey)
	require.Equal(t, "application/json", capturedHeaders.Get("Content-Type"))
	require.Equal(t, "Bearer "+apiKey, capturedHeaders.Get("Authorization"))
	require.Equal(t, signature, capturedHeaders.Get("X-Signature"))
	require.Equal(t, algorithm, capturedHeaders.Get("X-Signature-Algorithm"))
	require.Equal(t, capturedHeaders.Get("Msg-id"), mustGetJSONField(t, capturedBody, "msgId"))
	require.Equal(t, capturedHeaders.Get("EventId"), mustGetJSONField(t, capturedBody, "eventId"))
	require.Equal(t, string(testWebhookMessage(publicTestWebhookURL).Event), capturedHeaders.Get("EventType"))
	require.Equal(t, "invoice.paid", mustGetJSONField(t, capturedBody, "eventType"))
	require.NotEmpty(t, capturedHeaders.Get("Datetime"))

	// Non-"success" body with HTTP 200 must not be treated as ACK.
	server.Config.Handler = http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte("ok"))
	})
	require.False(t, SendWebhookRequest(context.Background(), testWebhookMessage(publicTestWebhookURL), 1))
}

func TestSendWebhookRequestLogSanitizationDistinguishesACKStates(t *testing.T) {
	t.Setenv(domainpolicy.WebhookPublicOnlyEnv, "true")
	origInsert := insertWebhookLog
	t.Cleanup(func() { insertWebhookLog = origInsert })
	var logged []*entity.MerchantWebhookLog
	insertWebhookLog = func(_ context.Context, one *entity.MerchantWebhookLog) error {
		logged = append(logged, one)
		return nil
	}
	stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7, ApiKey: "key"}, &entity.MerchantWebhook{
		Id: 99, MerchantId: 7, IsDeleted: 0, WebhookUrl: publicTestWebhookURL,
	}, nil)

	for _, tc := range []struct {
		name         string
		status       int
		body         string
		ack          bool
		wantResponse string
	}{
		{"ack success", http.StatusOK, "success", true, "ACK success"},
		{"200 without ack", http.StatusOK, "internal secret body", false, "HTTP 200 (no valid ACK)"},
		{"http failure", http.StatusBadGateway, "internal secret body", false, "delivery failed (HTTP 502)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.WriteHeader(tc.status)
				_, _ = writer.Write([]byte(tc.body))
			}))
			defer server.Close()
			stubOutboundTestClient(t, server)
			logged = nil
			require.Equal(t, tc.ack, SendWebhookRequest(context.Background(), testWebhookMessage(publicTestWebhookURL), 0))
			require.Len(t, logged, 1)
			require.Equal(t, tc.wantResponse, logged[0].Response)
			require.NotContains(t, logged[0].Response, "internal secret body")
			require.NotContains(t, logged[0].Response, "127.0.0.1")
		})
	}
}

func TestSendWebhookRequestACKUsesFullResponseBeyondDisplayLimit(t *testing.T) {
	for _, tc := range []struct {
		name       string
		publicOnly string
		body       string
		ack        bool
		wantLog    string
	}{
		{"switch off padded success", "false", strings.Repeat(" ", 600) + "success", true, "ACK success"},
		{"switch on padded success", "true", strings.Repeat(" ", 600) + "success", true, "ACK success"},
		{"switch off padded non-ack", "false", strings.Repeat(" ", 600) + "ok", false, "HTTP 200 (no valid ACK)"},
		{"switch on padded non-ack", "true", strings.Repeat(" ", 600) + "ok", false, "HTTP 200 (no valid ACK)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(domainpolicy.WebhookPublicOnlyEnv, tc.publicOnly)
			t.Setenv(domainpolicy.WebhookAllowedDomainsEnv, "")
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				_, _ = writer.Write([]byte(tc.body))
			}))
			defer server.Close()
			stubWebhookDeliveryLookups(t, &entity.Merchant{Id: 7, ApiKey: "key"}, &entity.MerchantWebhook{
				Id: 99, MerchantId: 7, IsDeleted: 0, WebhookUrl: publicTestWebhookURL,
			}, nil)
			stubOutboundTestClient(t, server)
			origInsert := insertWebhookLog
			t.Cleanup(func() { insertWebhookLog = origInsert })
			var logged []*entity.MerchantWebhookLog
			insertWebhookLog = func(_ context.Context, one *entity.MerchantWebhookLog) error {
				logged = append(logged, one)
				return nil
			}

			require.Equal(t, tc.ack, SendWebhookRequest(context.Background(), testWebhookMessage(publicTestWebhookURL), 0))
			require.Len(t, logged, 1)
			require.Equal(t, tc.wantLog, logged[0].Response)
			require.NotContains(t, logged[0].Response, strings.Repeat(" ", 600))
			require.LessOrEqual(t, len(logged[0].Response), 64)
		})
	}
}

func mustGetJSONField(t *testing.T, raw, field string) string {
	t.Helper()
	var parsed map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(raw), &parsed))
	value, ok := parsed[field]
	require.True(t, ok, "missing field %s in %s", field, raw)
	return value.(string)
}
