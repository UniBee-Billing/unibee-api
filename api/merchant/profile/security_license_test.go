package profile

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"testing"
	"unibee/api/bean"
	entity "unibee/internal/model/entity/default"
)

func TestSecurityLicenseUsesPublicMerchantProjection(t *testing.T) {
	res := &GetLicenseRes{Merchant: bean.SimplifyMerchant(&entity.Merchant{Id: 1, Name: "Brand", Email: "operator@example.test", Phone: "private-phone", Address: "private-address", ApiKey: "private-api-key"})}
	data, err := json.Marshal(res)
	require.NoError(t, err)
	var output map[string]interface{}
	require.NoError(t, json.Unmarshal(data, &output))
	merchant := output["merchant"].(map[string]interface{})
	require.Equal(t, "Brand", merchant["name"])
	for _, name := range []string{"email", "phone", "address", "host", "userId", "apiKey"} {
		require.NotContains(t, merchant, name)
	}
}
