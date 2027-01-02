// Package domainpolicy holds the optional WEBHOOK_ALLOWED_DOMAINS check shared
// by endpoint creation/update and outbound webhook delivery. It is kept in its
// own leaf package so neither side introduces an import cycle.
package domainpolicy

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"unibee/utility"
)

const WebhookAllowedDomainsEnv = "WEBHOOK_ALLOWED_DOMAINS"

// ValidateWebhookDomain enforces the optional WEBHOOK_ALLOWED_DOMAINS allowlist.
// The value is a comma-separated list of domains (whitespace trimmed,
// case-insensitive). A *.example.com entry matches subdomains of example.com
// (not the apex itself). When the variable is unset or empty, no domain
// restriction is applied so existing behavior is preserved.
func ValidateWebhookDomain(rawURL string) error {
	allowed := parseWebhookAllowedDomains(os.Getenv(WebhookAllowedDomainsEnv))
	if len(allowed) == 0 {
		return nil
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid webhook URL: %w", err)
	}
	host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(u.Hostname()), "."))
	if host == "" {
		return fmt.Errorf("webhook URL host is empty")
	}
	if !hostMatchesWebhookAllowlist(host, allowed) {
		return fmt.Errorf("webhook domain %q is not allowed by %s", host, WebhookAllowedDomainsEnv)
	}
	return nil
}

// AssertWebhookDomainAllowed panics with a client-facing error when the URL's
// host is not permitted by WEBHOOK_ALLOWED_DOMAINS.
func AssertWebhookDomainAllowed(rawURL string) {
	if err := ValidateWebhookDomain(rawURL); err != nil {
		utility.Assert(false, err.Error())
	}
}

func parseWebhookAllowedDomains(raw string) []string {
	var domains []string
	for _, entry := range strings.Split(raw, ",") {
		entry = strings.ToLower(strings.TrimSpace(entry))
		if entry != "" {
			domains = append(domains, entry)
		}
	}
	return domains
}

func hostMatchesWebhookAllowlist(host string, allowed []string) bool {
	for _, pattern := range allowed {
		if strings.HasPrefix(pattern, "*.") {
			suffix := pattern[1:]
			if strings.HasSuffix(host, suffix) && len(host) > len(suffix) {
				return true
			}
			continue
		}
		if host == pattern {
			return true
		}
	}
	return false
}
