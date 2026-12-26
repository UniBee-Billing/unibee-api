package config

import (
	"os"
	"strconv"
	"strings"
)

func (c Config) PublicDocsEnabled() bool {
	if raw, ok := os.LookupEnv("OPENAPI_ENABLED"); ok {
		enabled, err := strconv.ParseBool(raw)
		return err == nil && enabled
	}
	if c.Server.OpenApiEnabled != nil {
		return *c.Server.OpenApiEnabled
	}
	return !c.IsProd()
}

func (c Config) AllowedCORSOrigins() string {
	if raw, ok := os.LookupEnv("CORS_ALLOW_ORIGINS"); ok {
		return raw
	}
	return c.Server.CORSAllowOrigins
}

func configurePublicDocs(server map[string]interface{}, environment string) {
	enabled := !strings.EqualFold(strings.TrimSpace(environment), "prod")
	if value, exists := server["openapiEnabled"]; exists {
		parsed, err := strconv.ParseBool(strings.TrimSpace(toConfigString(value)))
		enabled = err == nil && parsed
	}
	if raw, exists := os.LookupEnv("OPENAPI_ENABLED"); exists {
		parsed, err := strconv.ParseBool(raw)
		enabled = err == nil && parsed
	}
	server["openapiEnabled"] = enabled
	if enabled {
		server["openapiPath"] = "/api.json"
	} else {
		server["openapiPath"] = ""
		server["swaggerPath"] = ""
	}
}
func toConfigString(value interface{}) string {
	switch v := value.(type) {
	case bool:
		return strconv.FormatBool(v)
	case string:
		return v
	}
	return ""
}
