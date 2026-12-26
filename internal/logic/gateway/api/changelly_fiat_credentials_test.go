package api

import (
	"context"
	"strings"
	"testing"
)

func TestChangellyFiatCredentials(t *testing.T) {
	t.Setenv("CHANGELLY_FIAT_API_KEY", "test-key")
	t.Setenv("CHANGELLY_FIAT_PRIVATE_KEY", "test-private-key")
	apiKey, privateKey, err := changellyFiatCredentials()
	if err != nil || apiKey != "test-key" || privateKey != "test-private-key" {
		t.Fatal("expected configured fiat credentials")
	}
}

func TestChangellyFiatMissingCredentials(t *testing.T) {
	for _, tt := range []struct {
		name, apiKey, privateKey string
	}{
		{name: "both missing"},
		{name: "missing API key", privateKey: "test-private-key"},
		{name: "missing private key", apiKey: "test-key"},
		{name: "blank API key", apiKey: " ", privateKey: "test-private-key"},
		{name: "blank private key", apiKey: "test-key", privateKey: "\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CHANGELLY_FIAT_API_KEY", tt.apiKey)
			t.Setenv("CHANGELLY_FIAT_PRIVATE_KEY", tt.privateKey)
			apiKey, privateKey, err := changellyFiatCredentials()
			if err == nil || apiKey != "" || privateKey != "" {
				t.Fatal("expected missing credentials to be rejected without returning partial credentials")
			}
			if strings.Contains(err.Error(), "test-key") || strings.Contains(err.Error(), "test-private-key") {
				t.Fatal("configuration error must not include credentials")
			}
			// A missing configuration must fail before examining the request or contacting the provider.
			result, err := (Changelly{}).GatewayCryptoFiatTrans(context.Background(), nil)
			if err == nil || result != nil {
				t.Fatal("expected fiat quote to fail before processing an unconfigured request")
			}
		})
	}
}
