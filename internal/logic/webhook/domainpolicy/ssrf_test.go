package domainpolicy

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsWebhookPublicOnly(t *testing.T) {
	for _, tc := range []struct {
		raw      string
		set      bool
		expected bool
	}{
		{"", false, false},
		{"", true, false},
		{"false", true, false},
		{"0", true, false},
		{"invalid", true, false},
		{"true", true, true},
		{"TRUE", true, true},
		{"1", true, true},
	} {
		if tc.set {
			t.Setenv(WebhookPublicOnlyEnv, tc.raw)
		} else {
			t.Setenv(WebhookPublicOnlyEnv, "")
			require.NoError(t, os.Unsetenv(WebhookPublicOnlyEnv))
		}
		require.Equal(t, tc.expected, IsWebhookPublicOnly(), "env=%q", tc.raw)
	}
}

func TestValidateWebhookURLSwitchOffPreservesExistingBehavior(t *testing.T) {
	t.Setenv(WebhookPublicOnlyEnv, "false")
	t.Setenv(WebhookAllowedDomainsEnv, "")
	// Internal URLs are not rejected by the new SSRF checks when the switch is off.
	for _, rawURL := range []string{
		"http://127.0.0.1:6060/debug/pprof/",
		"http://10.68.0.1/cloud/license/get",
		"http://169.254.169.254/latest/meta-data/",
		"http://unibee-nginx-svc/cloud/license/get",
		"https://hooks.example.com/notify",
	} {
		require.NoError(t, ValidateWebhookURL(rawURL), rawURL)
	}
	// Existing WEBHOOK_ALLOWED_DOMAINS still applies when the switch is off.
	t.Setenv(WebhookAllowedDomainsEnv, "hooks.example.com, *.example.com")
	require.ErrorContains(t, ValidateWebhookURL("https://evil.test/hook"), WebhookAllowedDomainsEnv)
	require.NoError(t, ValidateWebhookURL("https://a.example.com/hook"))
	require.ErrorContains(t, ValidateWebhookURL("http://127.0.0.1/hook"), WebhookAllowedDomainsEnv)
}

func TestValidateWebhookURLBothControlsApply(t *testing.T) {
	t.Setenv(WebhookPublicOnlyEnv, "true")
	t.Setenv(WebhookAllowedDomainsEnv, "hooks.example.com, *.example.com")
	require.NoError(t, ValidateWebhookURL("https://a.example.com/hook"))
	require.NoError(t, ValidateWebhookURL("https://hooks.example.com/hook"))
	// Public but not in allowlist.
	require.ErrorContains(t, ValidateWebhookURL("https://evil.test/hook"), WebhookAllowedDomainsEnv)
	// In allowlist but private/internal.
	require.Error(t, ValidateWebhookURL("http://127.0.0.1/hook"))
	require.Error(t, ValidateWebhookURL("http://a.example.com.local/hook"))
	require.Error(t, ValidateWebhookURL("http://unibee-nginx-svc/hook"))
}

func TestIsDisallowedIP(t *testing.T) {
	for _, s := range []string{
		"0.0.0.0", "10.0.0.1", "100.64.0.1", "127.0.0.1", "127.255.255.254",
		"169.254.169.254", "172.16.0.1", "172.31.255.255", "192.168.1.1",
		"192.0.0.1", "192.0.2.1", "198.18.0.1", "198.51.100.1", "203.0.113.1",
		"224.0.0.1", "240.0.0.1", "255.255.255.255",
		"::", "::1", "fc00::1", "fd12:3456::1", "fe80::1", "ff02::1",
		"64:ff9b::10.0.0.1", "2001:db8::1", "2002:0a00:0001::1",
		"::ffff:127.0.0.1", "::ffff:10.0.0.1", "::ffff:169.254.169.254",
	} {
		ip := net.ParseIP(s)
		require.NotNil(t, ip, s)
		require.True(t, IsDisallowedIP(ip), "must block %s", s)
	}
	for _, s := range []string{"8.8.8.8", "1.1.1.1", "104.16.1.1", "2606:4700:4700::1111"} {
		ip := net.ParseIP(s)
		require.NotNil(t, ip, s)
		require.False(t, IsDisallowedIP(ip), "must allow %s", s)
	}
}

func TestValidateWebhookURLAcceptsPublicTargets(t *testing.T) {
	t.Setenv(WebhookPublicOnlyEnv, "true")
	t.Setenv(WebhookAllowedDomainsEnv, "")
	for _, rawURL := range []string{
		"https://hooks.example.com/notify",
		"http://hooks.example.test:8080/hook?a=1",
		"https://8.8.8.8/hook",
		"https://[2606:4700:4700::1111]/hook",
		"https://API.EXAMPLE.COM./notify",
	} {
		require.NoError(t, ValidateWebhookURL(rawURL), rawURL)
	}
}

func TestValidateWebhookURLRejectsSSRFVariants(t *testing.T) {
	t.Setenv(WebhookPublicOnlyEnv, "true")
	t.Setenv(WebhookAllowedDomainsEnv, "")
	for _, rawURL := range []string{
		"ftp://hooks.example.com/hook",
		"file:///etc/passwd",
		"gopher://127.0.0.1:6379/_INFO",
		"https:///hook",
		"https://hooks.example.com:99999/hook",
		"https://user:pass@hooks.example.com/hook",
		"https://hooks.example.com@127.0.0.1/hook",
		"http://localhost/hook",
		"http://localhost.localdomain/hook",
		"http://api.local/hook",
		"http://unibee-nginx-svc/cloud/license/get",
		"http://kubernetes.default.svc/api",
		"http://unibee-cloud-api-svc.cluster.local/cloud/license/get",
		"http://metadata.google.internal/computeMetadata/v1/",
		"http://printer.lan/hook",
		"http://127.0.0.1:6060/debug/pprof/",
		"http://10.68.0.1:443/api",
		"http://172.16.0.1/hook",
		"http://192.168.1.1/hook",
		"http://169.254.169.254/latest/meta-data/",
		"http://100.64.0.1/hook",
		"http://0.0.0.0/hook",
		"http://[::1]:6060/debug/pprof/",
		"http://[fc00::1]/hook",
		"http://[fe80::1]/hook",
		"http://[::ffff:127.0.0.1]/hook",
		"http://[::ffff:10.0.0.1]/hook",
		"http://2130706433/hook",
		"http://0177.0.0.1/hook",
		"http://0x7f000001/hook",
		"http://127.1/hook",
	} {
		err := ValidateWebhookURL(rawURL)
		require.Error(t, err, "must reject %s", rawURL)
	}
}

func TestAssertWebhookURLAllowedFollowsSwitch(t *testing.T) {
	t.Setenv(WebhookPublicOnlyEnv, "true")
	t.Setenv(WebhookAllowedDomainsEnv, "")
	require.NotPanics(t, func() { AssertWebhookURLAllowed("https://hooks.example.com/notify") })
	require.Panics(t, func() { AssertWebhookURLAllowed("http://127.0.0.1:6060/debug/pprof/") })
	t.Setenv(WebhookPublicOnlyEnv, "false")
	require.NotPanics(t, func() { AssertWebhookURLAllowed("http://127.0.0.1:6060/debug/pprof/") })
}

func TestSafeWebhookDialContextBlocksInternalAddresses(t *testing.T) {
	for _, addr := range []string{
		"127.0.0.1:6060", "10.68.0.1:443", "169.254.169.254:80",
		"[::1]:6060", "[fc00::1]:80", "localhost:80", "webhook-nginx-svc:80",
		"unibee-cloud-api-svc.cluster.local:80", "kubernetes.default.svc:443",
	} {
		_, err := SafeWebhookDialContext(context.Background(), "tcp", addr)
		require.ErrorIs(t, err, ErrWebhookTargetBlocked, addr)
	}
}

func TestSafeWebhookDialContextFallsBackAcrossPublicIPs(t *testing.T) {
	origLookup, origDial := lookupWebhookIPs, dialWebhookIP
	t.Cleanup(func() { lookupWebhookIPs, dialWebhookIP = origLookup, origDial })

	first := netip.MustParseAddr("8.8.8.8")
	second := netip.MustParseAddr("1.1.1.1")
	lookupWebhookIPs = func(context.Context, string) ([]netip.Addr, error) {
		return []netip.Addr{first, second}, nil
	}
	var tried []string
	clientConn, serverConn := net.Pipe()
	t.Cleanup(func() { _ = clientConn.Close(); _ = serverConn.Close() })
	dialWebhookIP = func(_ context.Context, _ string, ip netip.Addr, port string) (net.Conn, error) {
		tried = append(tried, net.JoinHostPort(ip.String(), port))
		if ip == first {
			return nil, errors.New("first address unreachable")
		}
		return clientConn, nil
	}

	conn, err := SafeWebhookDialContext(context.Background(), "tcp", "hooks.example.com:443")
	require.NoError(t, err)
	require.NotNil(t, conn)
	require.Equal(t, []string{"8.8.8.8:443", "1.1.1.1:443"}, tried)
}

func TestSafeWebhookDialContextRejectsMixedDNSAnswers(t *testing.T) {
	origLookup, origDial := lookupWebhookIPs, dialWebhookIP
	t.Cleanup(func() { lookupWebhookIPs, dialWebhookIP = origLookup, origDial })
	lookupWebhookIPs = func(context.Context, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("127.0.0.1")}, nil
	}
	dialCalled := false
	dialWebhookIP = func(context.Context, string, netip.Addr, string) (net.Conn, error) {
		dialCalled = true
		return nil, errors.New("should not dial")
	}
	_, err := SafeWebhookDialContext(context.Background(), "tcp", "hooks.example.com:443")
	require.ErrorIs(t, err, ErrWebhookTargetBlocked)
	require.False(t, dialCalled)
}

func TestSafeWebhookDialContextReportsFailureAfterAllIPs(t *testing.T) {
	origLookup, origDial := lookupWebhookIPs, dialWebhookIP
	t.Cleanup(func() { lookupWebhookIPs, dialWebhookIP = origLookup, origDial })
	lookupWebhookIPs = func(context.Context, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("1.1.1.1")}, nil
	}
	var tried int
	dialErr := errors.New("connection refused")
	dialWebhookIP = func(context.Context, string, netip.Addr, string) (net.Conn, error) {
		tried++
		return nil, dialErr
	}
	_, err := SafeWebhookDialContext(context.Background(), "tcp", "hooks.example.com:443")
	require.ErrorIs(t, err, dialErr)
	require.Equal(t, 2, tried)
}
