package metric_event

import (
	"testing"

	"github.com/stretchr/testify/require"
	"unibee/utility"
)

func TestMetricEventListDefaultSecondaryOrder(t *testing.T) {
	// No sort parameters must keep the complete default order including charge_status.
	require.Equal(t, "gmt_create desc, charge_status asc", metricEventListSortKey("", ""))
	require.Equal(t,
		"gmt_create desc, charge_status asc, id asc",
		utility.WithIDTiebreaker(metricEventListSortKey("", "")),
	)
	// sortType alone is ignored for compatibility with the original list behavior.
	require.Equal(t, "gmt_create desc, charge_status asc", metricEventListSortKey("", "asc"))
	require.Equal(t, "gmt_create asc", metricEventListSortKey("gmt_create", "asc"))
}

func TestMetricEventListSortInjection(t *testing.T) {
	for _, tt := range []struct{ field, direction string }{
		{"IF(1=1,SLEEP(2),0)", ""},
		{"gmt_create,IF(1=1,SLEEP(2),0)", "desc"},
		{"gmt_create", "desc; SELECT SLEEP(2)"},
		{"gmt_create", "d"},
		{"gmt_crea", ""},
	} {
		require.Panics(t, func() { metricEventListSortKey(tt.field, tt.direction) })
	}
}
