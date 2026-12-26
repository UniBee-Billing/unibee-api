package user

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"testing"
	"unibee/api/bean"
	"unibee/api/bean/detail"
)

func TestSecuritySubscriptionScrubDropsMerchantStaffAndInternalFields(t *testing.T) {
	one := &detail.SubscriptionDetail{Plan: &bean.Plan{PlanName: "Public", InternalName: "private-plan", Metadata: map[string]interface{}{"secret": "private-metadata"}}, Gateway: &detail.Gateway{DisplayName: "Card", GatewayKey: "private-key", Metadata: map[string]interface{}{"secret": "private-metadata"}}, Discount: &bean.MerchantDiscountCode{Code: "private-code", Metadata: map[string]interface{}{"secret": "private-metadata"}}, UnfinishedSubscriptionPendingUpdate: &detail.SubscriptionPendingUpdateDetail{MerchantMember: &bean.MerchantMember{Email: "private-staff@example.test"}}}
	scrubSubscriptionDetailMerchantMember(one)
	data, err := json.Marshal(one)
	require.NoError(t, err)
	for _, text := range []string{"private-plan", "private-metadata", "private-key", "private-code", "private-staff@example.test"} {
		require.NotContains(t, string(data), text)
	}
	require.Contains(t, string(data), "Public")
	require.Contains(t, string(data), "Card")
}
