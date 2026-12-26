package webhook

import (
	"github.com/stretchr/testify/require"
	"testing"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

func TestSecuritySharedServiceTenantOwnership(t *testing.T) {
	for _, one := range []*entity.MerchantWebhook{nil, {MerchantId: 2}} {
		require.PanicsWithValue(t, utility.SystemAssertPrefix+"endpoint not found", func() { assertWebhookMerchant(one, 1) })
	}
	require.NotPanics(t, func() { assertWebhookMerchant(&entity.MerchantWebhook{MerchantId: 1}, 1) })
}
