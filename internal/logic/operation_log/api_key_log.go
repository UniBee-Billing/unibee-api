package operation_log

import "strings"

const optTargetAPIKey = "ApiKey"
const optContentRotateAPIKey = "NewApiKey"

func APIKeyRotationLogFields(oldKey, newKey string) (string, string) {
	return formatAPIKeyLogField(optTargetAPIKey, oldKey), formatAPIKeyLogField(optContentRotateAPIKey, newKey)
}
func formatAPIKeyLogField(label, key string) string {
	if len(key) <= 4 {
		return label + "(****)"
	}
	return label + "(****" + key[len(key)-4:] + ")"
}
func redactAPIKeyLogField(value, label string) string {
	key, ok := strings.CutPrefix(value, label+"(")
	if !ok {
		return value
	}
	key, ok = strings.CutSuffix(key, ")")
	if !ok {
		key = ""
	}
	return formatAPIKeyLogField(label, key)
}
