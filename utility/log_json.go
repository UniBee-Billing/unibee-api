package utility

import (
	"encoding/json"
	"io"
	"strings"
)

// SanitizeJSONForLog only processes a decoded log copy of the body.
func SanitizeJSONForLog(body string) string {
	body = strings.TrimSpace(body)
	if body == "" {
		return ""
	}
	var value interface{}
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return "<non-json body omitted>"
	}
	var trailing interface{}
	if err := decoder.Decode(&trailing); err != io.EOF {
		return "<non-json body omitted>"
	}
	switch value.(type) {
	case map[string]interface{}, []interface{}:
	default:
		return "<scalar body omitted>"
	}
	value = redactJSONLogValue(value)
	redacted, err := json.Marshal(value)
	if err != nil {
		return "<request body omitted>"
	}
	return string(redacted)
}

func redactJSONLogValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		for key, child := range typed {
			if IsSensitiveLogKey(key) {
				typed[key] = "******"
			} else {
				typed[key] = redactJSONLogValue(child)
			}
		}
	case []interface{}:
		for i, child := range typed {
			typed[i] = redactJSONLogValue(child)
		}
	case string:
		return SanitizeURLForLog(typed)
	}
	return value
}
