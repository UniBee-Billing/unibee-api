package bean

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context"
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"
)

func TestSecurityPublicPlansAndMerchantDropInternalFields(t *testing.T) {
	plan := &Plan{Id: 1, Amount: 100, Currency: "USD", InternalName: "private-plan", Metadata: map[string]interface{}{"apiKey": "private-key"}, ExternalPlanId: "internal-reference", MultiCurrencies: []*PlanMultiCurrency{{Currency: "EUR", Amount: 90, ExchangeRate: 0.9}, {Currency: "JPY", Amount: 200, Disable: true}}}
	data, err := json.Marshal(PublicPlanFromPlan(plan))
	require.NoError(t, err)
	for _, text := range []string{"private-plan", "private-key", "internal-reference", "exchangeRate", "JPY"} {
		require.NotContains(t, string(data), text)
	}
	require.Contains(t, string(data), "EUR")
	require.Contains(t, string(data), "100")
	data, err = json.Marshal(SimplifyPublicMerchant(&entity.Merchant{Id: 1, Name: "Public Shop", Email: "operator@private.test", ApiKey: "private-key", Phone: "private-phone", Host: "private-host"}))
	require.NoError(t, err)
	require.Contains(t, string(data), "Public Shop")
	for _, text := range []string{"operator@private.test", "private-key", "private-phone", "private-host"} {
		require.NotContains(t, string(data), text)
	}
}

func TestSecurityPortalMetadataMaskPreservesMerchantData(t *testing.T) {
	user := &entity.UserAccount{Id: 1, MetaData: `{"apiKey":"do-not-disclose","public":"visible","level":{"level":{"level":{"level":{"secret":"deep-secret"}}}}}`}
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{MerchantId: 1, User: &model.ContextUser{Id: 1}})
	data, err := json.Marshal(SimplifyUserAccountWithContext(ctx, user))
	require.NoError(t, err)
	require.NotContains(t, string(data), "do-not-disclose")
	require.NotContains(t, string(data), "deep-secret")
	require.Contains(t, string(data), "visible")
	require.Equal(t, "do-not-disclose", SimplifyUserAccountWithoutMetadataMask(user).Metadata["apiKey"])
	require.Contains(t, user.MetaData, "do-not-disclose")
}
