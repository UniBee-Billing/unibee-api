package middleware

import (
	"encoding/json"
	"regexp"
	"strings"
)

var sensitiveRequestLogKey = regexp.MustCompile(`(?i)(password|passphrase|secret|token|session|authorization|credential|signature|cookie|bearer|private[_-]?key|api[_-]?key|apikey|jwt|totp|otp|verification[_-]?code|recovery[_-]?code|resume[_-]?code)`)

// sanitizeRequestBodyForLog preserves useful JSON structure while ensuring
// authentication material never reaches request logs. Non-JSON request bodies
// are omitted because they cannot be redacted reliably.
func sanitizeRequestBodyForLog(body string) string {
	body = strings.TrimSpace(body)
	if body == "" {
		return ""
	}
	var value interface{}
	if err := json.Unmarshal([]byte(body), &value); err != nil {
		return "<non-json body omitted>"
	}
	redactRequestLogValue(value)
	redacted, err := json.Marshal(value)
	if err != nil {
		return "<request body omitted>"
	}
	return string(redacted)
}

func redactRequestLogValue(value interface{}) {
	switch typed := value.(type) {
	case map[string]interface{}:
		for key, child := range typed {
			if sensitiveRequestLogKey.MatchString(strings.TrimSpace(key)) {
				typed[key] = "******"
				continue
			}
			redactRequestLogValue(child)
		}
	case []interface{}:
		for _, child := range typed {
			redactRequestLogValue(child)
		}
	}
}
