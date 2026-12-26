package utility

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/encoding/gjson"
)

func ConvertToStringMetadata(metadata map[string]interface{}) map[string]string {
	var convertMap = make(map[string]string)
	for key, value := range metadata {
		convertMap[key] = fmt.Sprintf("%v", value)
	}
	return convertMap
}

func MergeMetadata(sourceString string, target *map[string]interface{}) map[string]interface{} {
	var metadata = make(map[string]interface{})
	if len(sourceString) > 0 {
		_ = gjson.Unmarshal([]byte(sourceString), &metadata)
	}
	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	if target == nil {
		return metadata
	}
	for k, v := range *target {
		metadata[k] = v
	}
	return metadata
}

func MergeStringMetadata(sourceString string, target string) map[string]interface{} {
	var metadata = make(map[string]interface{})
	if len(sourceString) > 0 {
		_ = gjson.Unmarshal([]byte(sourceString), &metadata)
	}
	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	if len(target) == 0 {
		return metadata
	}
	var targetMetadata = make(map[string]interface{})
	_ = gjson.Unmarshal([]byte(target), &targetMetadata)
	for k, v := range targetMetadata {
		metadata[k] = v
	}
	return metadata
}

var sensitiveMetadataKeyPattern = regexp.MustCompile(`(?i)(token|secret|password|credential|authorization|bearer|private[_-]?key|api[_-]?key|apikey|access[_-]?token|refresh[_-]?token|jwt)`)

const (
	// EnablePortalUserMetadataProtection is the emergency kill switch for both
	// Portal response masking and Admin Portal metadata write protection.
	EnablePortalUserMetadataProtection = true
	maxSensitiveMetadataMaskDepth      = 3
)

// MaskSensitiveMetadata returns a copy of metadata with sensitive values masked
// when Portal user metadata protection is enabled.
// It is intended for portal responses only; do not use it before webhook or OpenAPI delivery.
func MaskSensitiveMetadata(metadata map[string]interface{}) map[string]interface{} {
	if !EnablePortalUserMetadataProtection {
		return metadata
	}
	return maskSensitiveMetadata(metadata, 0)
}

func maskSensitiveMetadata(metadata map[string]interface{}, depth int) map[string]interface{} {
	if metadata == nil {
		return nil
	}
	masked := make(map[string]interface{}, len(metadata))
	for k, v := range metadata {
		if isSensitiveMetadataKey(k) {
			masked[k] = maskSensitiveValue(v)
			continue
		}
		masked[k] = maskSensitiveMetadataValue(v, depth+1)
	}
	return masked
}

func maskSensitiveMetadataValue(value interface{}, depth int) interface{} {
	if depth > maxSensitiveMetadataMaskDepth {
		return "******"
	}
	switch v := value.(type) {
	case map[string]interface{}:
		return maskSensitiveMetadata(v, depth)
	case []interface{}:
		list := make([]interface{}, 0, len(v))
		for _, item := range v {
			list = append(list, maskSensitiveMetadataValue(item, depth+1))
		}
		return list
	case string:
		if looksLikeSensitiveString(v) {
			return maskString(v)
		}
		return v
	default:
		return value
	}
}

func isSensitiveMetadataKey(key string) bool {
	return sensitiveMetadataKeyPattern.MatchString(strings.TrimSpace(key))
}

func maskSensitiveValue(value interface{}) interface{} {
	switch v := value.(type) {
	case string:
		return maskString(v)
	case fmt.Stringer:
		return maskString(v.String())
	case nil:
		return nil
	default:
		return "******"
	}
}

func looksLikeSensitiveString(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) < 24 {
		return false
	}
	if strings.Count(value, ".") == 2 {
		parts := strings.Split(value, ".")
		return len(parts[0]) >= 8 && len(parts[1]) >= 8 && len(parts[2]) >= 8
	}
	return false
}

func maskString(value string) string {
	value = strings.TrimSpace(value)
	if len(value) == 0 {
		return ""
	}
	if len(value) <= 12 {
		return "******"
	}
	if len(value) <= 32 {
		return value[:4] + "..." + value[len(value)-4:]
	}
	return value[:12] + "..." + value[len(value)-8:]
}
