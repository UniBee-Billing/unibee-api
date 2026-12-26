package subscription

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"testing"
	"unibee/api/bean"
)

func TestSecurityCheckoutProjectionDropsCustomerAndInvoiceInternals(t *testing.T) {
	user := CheckoutCreateUserFromUser(&bean.UserAccount{Id: 1, Email: "private-email", Phone: "private-phone", Metadata: map[string]interface{}{"secret": "private-metadata"}})
	invoice := CheckoutPreviewInvoiceFromInvoice(&bean.Invoice{TotalAmount: 1234, Currency: "USD", Metadata: map[string]interface{}{"secret": "private-metadata"}})
	data, err := json.Marshal(map[string]interface{}{"user": user, "invoice": invoice})
	require.NoError(t, err)
	for _, text := range []string{"private-email", "private-phone", "private-metadata"} {
		require.NotContains(t, string(data), text)
	}
	require.Contains(t, string(data), "1234")
	data, err = json.Marshal(&CreateRes{})
	require.NoError(t, err)
	require.NotContains(t, string(data), `"token"`)
}
