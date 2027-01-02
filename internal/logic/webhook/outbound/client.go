// Package outbound centralizes outbound merchant webhook HTTP delivery so
// queued messages, automatic retries and manual resends share consistent
// response handling and optional deployment-level SSRF protection.
package outbound

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	domainpolicy "unibee/internal/logic/webhook/domainpolicy"
)

const (
	clientTimeout = 30 * time.Second
	// MaxLoggedResponseBodyBytes bounds merchant-visible log text derived from a
	// webhook response. ACK judgment uses the full response body from Send and
	// is never affected by this display limit.
	MaxLoggedResponseBodyBytes = 512
	errUpstreamHTTPStatus      = "webhook upstream returned non-200 status"
	ackSuccessText             = "ACK success"
	noValidACKSuffix           = " (no valid ACK)"
)

var (
	errDeliveryFailed  = errors.New("webhook delivery failed")
	errDeliveryTimeout = errors.New("webhook delivery timeout")
	defaultDialer      = &net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
)

// NewClient constructs the shared webhook HTTP client. When
// WEBHOOK_PUBLIC_ONLY=true, DialContext validates resolved public IPs before
// connecting, environment proxies are ignored and redirects are not followed.
// When the switch is off, dialing, proxy and redirect behavior matches the
// pre-change implementation. TLS verification settings are unchanged in both
// modes and are handled separately.
func NewClient() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			Proxy: func(req *http.Request) (*url.URL, error) {
				if domainpolicy.IsWebhookPublicOnly() {
					return nil, nil
				}
				return http.ProxyFromEnvironment(req)
			},
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				if domainpolicy.IsWebhookPublicOnly() {
					return domainpolicy.SafeWebhookDialContext(ctx, network, addr)
				}
				return defaultDialer.DialContext(ctx, network, addr)
			},
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   32,
			MaxConnsPerHost:       100,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: 20 * time.Second,
			ExpectContinueTimeout: time.Second,
			// Preserve the existing webhook TLS behavior for compatibility.
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec
		},
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if domainpolicy.IsWebhookPublicOnly() {
				// 3xx must not be followed; a redirect could point to an internal address.
				return http.ErrUseLastResponse
			}
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			return nil
		},
		Timeout: clientTimeout,
	}
}

// NewZapierClient constructs the Zapier-specific HTTP client. Zapier previously
// used utility.SendRequest, which had no environment proxy, no client/header
// timeouts and Go's default redirects; WEBHOOK_ALLOWED_DOMAINS did not apply to
// it. With WEBHOOK_PUBLIC_ONLY=false those behaviors are preserved exactly.
// With WEBHOOK_PUBLIC_ONLY=true, DialContext validates resolved public IPs and
// redirects are not followed. TLS verification settings remain unchanged.
func NewZapierClient() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				if domainpolicy.IsWebhookPublicOnly() {
					return domainpolicy.SafeWebhookDialContext(ctx, network, addr)
				}
				return (&net.Dialer{}).DialContext(ctx, network, addr)
			},
		},
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if domainpolicy.IsWebhookPublicOnly() {
				return http.ErrUseLastResponse
			}
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			return nil
		},
	}
}

// Send validates the target URL (according to the configured allowlist and
// WEBHOOK_PUBLIC_ONLY), performs one HTTP request and returns the status code
// plus the full response body so the existing "success" ACK contract is
// preserved. Errors are deliberately generic so internal addresses, connection
// details and upstream bodies cannot be echoed back to merchants through
// webhook logs or resend responses.
func Send(ctx context.Context, client *http.Client, rawURL, method string, data []byte, headers map[string]string) (int, []byte, error) {
	return SendWithURLValidation(ctx, client, rawURL, method, data, headers, true)
}

// SendWithURLValidation behaves like Send, but allows callers with legacy
// compatibility constraints (Zapier) to skip URL validation when
// WEBHOOK_PUBLIC_ONLY is off. When validation is enabled, both the domain
// allowlist and public-address checks apply.
func SendWithURLValidation(ctx context.Context, client *http.Client, rawURL, method string, data []byte, headers map[string]string, validateURL bool) (int, []byte, error) {
	if validateURL {
		if err := domainpolicy.ValidateWebhookURL(rawURL); err != nil {
			return 0, nil, errDeliveryFailed
		}
	}
	request, err := http.NewRequestWithContext(ctx, method, rawURL, bytes.NewReader(data))
	if err != nil {
		return 0, nil, errDeliveryFailed
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	if client == nil {
		client = NewClient()
	}
	response, err := client.Do(request)
	if err != nil {
		return 0, nil, sanitizeTransportError(err)
	}
	defer func() {
		_ = response.Body.Close()
	}()

	// Do not truncate here: the legacy ACK check compares the trimmed full body
	// against "success", and truncation can change an otherwise valid ACK into
	// a retry. Merchant-visible logs are bounded separately by SanitizeResponse.
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return response.StatusCode, nil, sanitizeTransportError(err)
	}
	if response.StatusCode != http.StatusOK {
		// Never return upstream bodies for non-OK responses: an SSRF attempt
		// against an internal service must not be echoed anywhere.
		return response.StatusCode, nil, fmt.Errorf("%s (HTTP %d)", errUpstreamHTTPStatus, response.StatusCode)
	}
	return response.StatusCode, responseBody, nil
}

// SanitizeResponse returns a safe, bounded merchant-visible status that
// distinguishes ACK success, a 200 response without a valid ACK, and delivery
// failures, without exposing raw bodies or internal connection details.
func SanitizeResponse(statusCode int, err error, ackSuccess bool) string {
	return boundLoggedText(sanitizeResponse(statusCode, err, ackSuccess))
}

func sanitizeResponse(statusCode int, err error, ackSuccess bool) string {
	if ackSuccess {
		return ackSuccessText
	}
	if err != nil {
		msg := err.Error()
		switch {
		case msg == errDeliveryFailed.Error(), msg == errDeliveryTimeout.Error():
			return msg
		case strings.HasPrefix(msg, errUpstreamHTTPStatus+" (HTTP ") && strings.HasSuffix(msg, ")"):
			return "delivery failed" + strings.TrimPrefix(msg, errUpstreamHTTPStatus)
		default:
			return errDeliveryFailed.Error()
		}
	}
	if statusCode > 0 {
		return fmt.Sprintf("HTTP %d%s", statusCode, noValidACKSuffix)
	}
	return errDeliveryFailed.Error()
}

func boundLoggedText(text string) string {
	if len(text) <= MaxLoggedResponseBodyBytes {
		return text
	}
	return text[:MaxLoggedResponseBodyBytes]
}

func sanitizeTransportError(err error) error {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return errDeliveryTimeout
	}
	return errDeliveryFailed
}
