package detail

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSecurityCustomerGatewayViewsPreservePaymentDisplayOnly(t *testing.T) {
	gateway := &Gateway{Id: 3, DisplayName: "Bank", GatewayKey: "private-key", GatewaySecret: "private-secret", WebhookSecret: "private-hook", Metadata: map[string]interface{}{"internal": "private-metadata"}, Bank: &GatewayBank{AccountHolder: "Public Account"}}
	for name, view := range map[string]interface{}{"checkout": PublicGatewayFromGateway(gateway), "portal": UserGatewayFromGateway(gateway), "nested": CustomerGatewayView(gateway)} {
		t.Run(name, func(t *testing.T) {
			data, err := json.Marshal(view)
			require.NoError(t, err)
			require.Contains(t, string(data), "Bank")
			for _, secret := range []string{"private-key", "private-secret", "private-hook", "private-metadata"} {
				require.NotContains(t, string(data), secret)
			}
		})
	}
	require.Equal(t, "private-key", gateway.GatewayKey)
	require.Equal(t, "Public Account", CustomerGatewayView(gateway).Bank.AccountHolder)
}
