package api

import (
	"os"
	"strings"
	"testing"
)

func gatewayTestEnv(t *testing.T, name string) string {
	t.Helper()
	if os.Getenv("UNIBEE_GATEWAY_INTEGRATION_TESTS") != "1" {
		t.Skip("live gateway tests require UNIBEE_GATEWAY_INTEGRATION_TESTS=1")
	}
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		t.Skipf("live gateway test requires %s", name)
	}
	return value
}
