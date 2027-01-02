package domainpolicy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"unibee/utility"
)

// WebhookPublicOnlyEnv is a deployment-level switch enabling public-only
// outbound webhook protection. It defaults to false so existing deployments
// (NM, MLX) keep their previous webhook network behavior and only rely on
// WEBHOOK_ALLOWED_DOMAINS. Merchants cannot modify it.
const WebhookPublicOnlyEnv = "WEBHOOK_PUBLIC_ONLY"

// ErrWebhookTargetBlocked is returned when a webhook target is not a public
// HTTP(S) endpoint. Callers must not expose the detailed reason to merchants.
var ErrWebhookTargetBlocked = errors.New("webhook target address is not allowed")

// IsWebhookPublicOnly reports whether public-only SSRF protection is enabled.
func IsWebhookPublicOnly() bool {
	raw := strings.TrimSpace(os.Getenv(WebhookPublicOnlyEnv))
	if raw == "" {
		return false
	}
	enabled, err := strconv.ParseBool(raw)
	return err == nil && enabled
}

var blockedIPv4Prefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),       // "this network" / unspecified
	netip.MustParsePrefix("10.0.0.0/8"),      // RFC1918 private
	netip.MustParsePrefix("100.64.0.0/10"),   // CGNAT (RFC6598)
	netip.MustParsePrefix("127.0.0.0/8"),     // loopback
	netip.MustParsePrefix("169.254.0.0/16"),  // link-local / cloud metadata 169.254.169.254
	netip.MustParsePrefix("172.16.0.0/12"),   // RFC1918 private
	netip.MustParsePrefix("192.0.0.0/24"),    // IETF protocol assignments
	netip.MustParsePrefix("192.0.2.0/24"),    // TEST-NET-1
	netip.MustParsePrefix("192.88.99.0/24"),  // 6to4 relay anycast
	netip.MustParsePrefix("192.168.0.0/16"),  // RFC1918 private
	netip.MustParsePrefix("198.18.0.0/15"),   // benchmarking
	netip.MustParsePrefix("198.51.100.0/24"), // TEST-NET-2
	netip.MustParsePrefix("203.0.113.0/24"),  // TEST-NET-3
	netip.MustParsePrefix("224.0.0.0/4"),     // multicast
	netip.MustParsePrefix("240.0.0.0/4"),     // reserved / broadcast
}

var blockedIPv6Prefixes = []netip.Prefix{
	netip.MustParsePrefix("::/128"),        // unspecified
	netip.MustParsePrefix("::1/128"),       // loopback
	netip.MustParsePrefix("64:ff9b::/96"),  // NAT64 (embeds IPv4, can reach private IPv4)
	netip.MustParsePrefix("2001:db8::/32"), // documentation
	netip.MustParsePrefix("2002::/16"),     // 6to4 (embeds IPv4, can reach private IPv4)
	netip.MustParsePrefix("fc00::/7"),      // unique local
	netip.MustParsePrefix("fe80::/10"),     // link-local
	netip.MustParsePrefix("ff00::/8"),      // multicast
}

var internalHostSuffixes = []string{
	".localhost",
	".local",
	".internal",
	".svc",
	".cluster.local",
	".lan",
	".localdomain",
	".home.arpa",
}

// IsDisallowedIP reports whether ip must never be dialed by an outbound webhook.
// IPv4-mapped IPv6 addresses are normalized to IPv4 first so ::ffff:127.0.0.1
// cannot slip through the IPv6 rules.
func IsDisallowedIP(ip net.IP) bool {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}
	addr = addr.Unmap()
	if !addr.IsValid() || addr.Zone() != "" {
		return true
	}
	// Rejects unspecified, loopback, link-local, multicast, unique-local, etc.
	if !addr.IsGlobalUnicast() {
		return true
	}
	prefixes := blockedIPv4Prefixes
	if addr.Is6() {
		prefixes = blockedIPv6Prefixes
	}
	for _, prefix := range prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// ValidateWebhookURL applies the optional WEBHOOK_ALLOWED_DOMAINS allowlist
// and, only when WEBHOOK_PUBLIC_ONLY=true, baseline public-address SSRF checks.
// The two controls are independent: when both are configured a target must
// satisfy both. With the switch off, previous network behavior is preserved.
func ValidateWebhookURL(rawURL string) error {
	if IsWebhookPublicOnly() {
		if err := validateWebhookTargetURL(rawURL); err != nil {
			return err
		}
	}
	return ValidateWebhookDomain(rawURL)
}

// AssertWebhookURLAllowed panics with a client-facing error when a webhook URL
// fails the configured domain allowlist or public-address checks.
func AssertWebhookURLAllowed(rawURL string) {
	if err := ValidateWebhookURL(rawURL); err != nil {
		utility.Assert(false, err.Error())
	}
}

func validateWebhookTargetURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid webhook URL: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("webhook URL scheme must be http or https")
	}
	if u.User != nil {
		return fmt.Errorf("webhook URL must not contain userinfo")
	}
	if err := validateWebhookHost(u.Hostname()); err != nil {
		return err
	}
	if port := u.Port(); port != "" {
		p, err := strconv.Atoi(port)
		if err != nil || p < 1 || p > 65535 {
			return fmt.Errorf("invalid webhook URL port")
		}
	}
	return nil
}

func validateWebhookHost(rawHost string) error {
	host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(rawHost), "."))
	if host == "" {
		return fmt.Errorf("webhook URL host is empty")
	}
	if strings.ContainsAny(host, " \t\r\n%@/") {
		return fmt.Errorf("invalid webhook URL host")
	}
	// IP literals are checked before the single-label domain rule so public
	// IPv6 literals (which contain colons but no dots) remain valid.
	if addr, err := netip.ParseAddr(host); err == nil {
		if IsDisallowedIP(net.IP(addr.AsSlice())) {
			return fmt.Errorf("webhook host %q is a non-public IP address", host)
		}
		return nil
	}
	// Block bare cluster service names ("unibee-nginx-svc", "kubernetes",
	// "metadata") and any host whose TLD is numeric (decimal/octal/hex IP forms
	// such as 2130706433, 0177.0.0.1, 0x7f000001).
	if !strings.Contains(host, ".") {
		return fmt.Errorf("webhook host %q is not a public domain", host)
	}
	for _, suffix := range internalHostSuffixes {
		if host == strings.TrimPrefix(suffix, ".") || strings.HasSuffix(host, suffix) {
			return fmt.Errorf("webhook host %q is an internal domain", host)
		}
	}
	lastLabel := host[strings.LastIndex(host, ".")+1:]
	if isNumericHostLabel(lastLabel) {
		return fmt.Errorf("webhook host %q is an obfuscated IP address", host)
	}
	return nil
}

func isNumericHostLabel(label string) bool {
	if label == "" {
		return false
	}
	if strings.HasPrefix(label, "0x") || strings.HasPrefix(label, "0X") {
		_, err := strconv.ParseUint(label[2:], 16, 32)
		return err == nil
	}
	for _, ch := range label {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

// lookupWebhookIPs and dialWebhookIP are seams for deterministic tests.
var lookupWebhookIPs = func(ctx context.Context, host string) ([]netip.Addr, error) {
	if addr, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{addr.Unmap()}, nil
	}
	lookupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	lookedUp, err := net.DefaultResolver.LookupIPAddr(lookupCtx, host)
	if err != nil || len(lookedUp) == 0 {
		return nil, ErrWebhookTargetBlocked
	}
	ips := make([]netip.Addr, 0, len(lookedUp))
	for _, one := range lookedUp {
		addr, ok := netip.AddrFromSlice(one.IP)
		if !ok {
			return nil, ErrWebhookTargetBlocked
		}
		ips = append(ips, addr.Unmap())
	}
	return ips, nil
}

var dialWebhookIP = func(ctx context.Context, network string, ip netip.Addr, port string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
	return dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
}

// SafeWebhookDialContext resolves the target, validates every returned IP and
// connects directly to the validated addresses in order, falling back across
// all public IPs. This blocks private/loopback/metadata targets, prevents DNS
// rebinding and avoids failing on a single unreachable A/AAAA record.
// DNS answers mixing public and disallowed IPs are rejected as a whole.
func SafeWebhookDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, ErrWebhookTargetBlocked
	}
	if err := validateWebhookHost(host); err != nil {
		return nil, ErrWebhookTargetBlocked
	}
	ips, err := lookupWebhookIPs(ctx, host)
	if err != nil || len(ips) == 0 {
		return nil, ErrWebhookTargetBlocked
	}
	for _, ip := range ips {
		if IsDisallowedIP(net.IP(ip.AsSlice())) {
			return nil, ErrWebhookTargetBlocked
		}
	}
	var lastErr error
	for _, ip := range ips {
		conn, err := dialWebhookIP(ctx, network, ip, port)
		if err == nil {
			return conn, nil
		}
		lastErr = err
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	if lastErr == nil {
		return nil, ErrWebhookTargetBlocked
	}
	return nil, lastErr
}
