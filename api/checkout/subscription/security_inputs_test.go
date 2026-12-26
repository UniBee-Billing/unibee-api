package subscription

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"reflect"
	"testing"
	merchant "unibee/api/merchant/subscription"
)

func TestSecurityPublicCheckoutRejectsMerchantOverrides(t *testing.T) {
	forbidden := []string{"TrialEnd", "TaxPercentage", "PaymentMethodId", "StartIncomplete", "AllowMultipleActiveSubscription", "Discount"}
	for _, req := range []interface{}{&CreateReq{}, &CreatePreviewReq{}} {
		typ := reflect.TypeOf(req).Elem()
		for _, name := range forbidden {
			_, ok := typ.FieldByName(name)
			require.False(t, ok, typ.Name()+" exposes "+name)
		}
		require.NoError(t, json.Unmarshal([]byte(`{"planId":7,"trialEnd":999,"taxPercentage":0,"paymentMethodId":"foreign","startIncomplete":true,"allowMultipleActiveSubscription":true,"discount":{"discountAmount":100}}`), req))
		raw, err := json.Marshal(req)
		require.NoError(t, err)
		var fields map[string]interface{}
		require.NoError(t, json.Unmarshal(raw, &fields))
		for _, key := range []string{"trialEnd", "taxPercentage", "paymentMethodId", "startIncomplete", "allowMultipleActiveSubscription", "discount"} {
			require.NotContains(t, fields, key)
		}
		require.Equal(t, float64(7), fields["planId"])
	}
	// Merchant-authorized create keeps its existing controls.
	for _, name := range []string{"TrialEnd", "TaxPercentage", "PaymentMethodId", "StartIncomplete", "Discount"} {
		_, ok := reflect.TypeOf(merchant.CreateReq{}).FieldByName(name)
		require.True(t, ok, name)
	}
}
