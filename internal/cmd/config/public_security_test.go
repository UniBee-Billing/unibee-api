package config

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSecurityPublicDocsDefaultOffInProduction(t *testing.T) {
	server := map[string]interface{}{}
	configurePublicDocs(server, "prod")
	require.Equal(t, false, server["openapiEnabled"])
	require.Empty(t, server["openapiPath"])
	server = map[string]interface{}{}
	configurePublicDocs(server, "local")
	require.Equal(t, true, server["openapiEnabled"])
	t.Setenv("OPENAPI_ENABLED", "false")
	server = map[string]interface{}{"openapiEnabled": true}
	configurePublicDocs(server, "local")
	require.Equal(t, false, server["openapiEnabled"])
	t.Setenv("OPENAPI_ENABLED", "invalid")
	require.False(t, (Config{Env: "local"}).PublicDocsEnabled())
}
