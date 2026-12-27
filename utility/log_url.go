package utility

import (
	"net/url"
	"regexp"
	"strings"
)

var sensitiveLogKeyPattern = regexp.MustCompile(`(?i)(password|passphrase|secret|token|session|authorization|credential|signature|cookie|bearer|private[_-]?key|api[_-]?key|apikey|jwt|totp|otp|verification[_-]?code|recovery[_-]?code|resume[_-]?code)`)

// IsSensitiveLogKey is only for log redaction, never request validation.
func IsSensitiveLogKey(key string) bool {
	key = strings.TrimSpace(key)
	if sensitiveLogKeyPattern.MatchString(key) {
		return true
	}
	// Form callbacks may use keys such as params[sign] or payload.code.
	parts := strings.FieldsFunc(key, func(c rune) bool { return c == '[' || c == ']' || c == '.' })
	for _, part := range parts {
		part = strings.ToLower(strings.TrimSpace(part))
		if part == "st" || part == "state" || part == "code" || part == "sign" || part == "sig" || strings.HasSuffix(part, "_sig") || strings.HasSuffix(part, "-sig") {
			return true
		}
	}
	return false
}

// SanitizeURLForLog returns a redacted copy. It never changes a request URL.
func SanitizeURLForLog(raw string) string { return sanitizeURLForLog(raw, 0) }

func sanitizeURLForLog(raw string, depth int) string {
	if depth >= 5 {
		return "<nested URL omitted>"
	}
	lower := strings.ToLower(raw)
	if !strings.ContainsAny(raw, "?#") && !strings.Contains(raw, "://") && !strings.HasPrefix(raw, "//") {
		if strings.Contains(lower, "%3a") || strings.Contains(lower, "%3f") || strings.Contains(lower, "%25") {
			decoded, err := url.QueryUnescape(raw)
			if err != nil {
				return "<invalid URL omitted>"
			}
			if decoded != raw {
				return sanitizeURLForLog(decoded, depth+1)
			}
		}
		return raw
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "<invalid URL omitted>"
	}
	if parsed.User != nil {
		parsed.User = url.User("REDACTED")
	}
	if parsed.RawQuery != "" {
		values, err := url.ParseQuery(parsed.RawQuery)
		if err != nil {
			parsed.RawQuery = "REDACTED"
		} else {
			for key, items := range values {
				if IsSensitiveLogKey(key) {
					values[key] = []string{"REDACTED"}
					continue
				}
				for i, value := range items {
					items[i] = sanitizeURLForLog(value, depth+1)
				}
			}
			parsed.RawQuery = values.Encode()
		}
	}
	if parsed.Fragment != "" {
		parsed.Fragment = "REDACTED"
		parsed.RawFragment = ""
	}
	return parsed.String()
}
