package metric

import (
	"github.com/stretchr/testify/require"
	"testing"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

func TestSecuritySharedServiceTenantOwnership(t *testing.T) {
	for _, one := range []*entity.MerchantMetric{nil, {MerchantId: 2}} {
		require.PanicsWithValue(t, utility.SystemAssertPrefix+"metric not found", func() { assertMetricMerchant(one, 1) })
	}
	require.NotPanics(t, func() { assertMetricMerchant(&entity.MerchantMetric{MerchantId: 1}, 1) })
}
