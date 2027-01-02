package discount

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// user_discount_list must reject time-based blind SQL injection in sortField/sortType.
func TestUserDiscountListRejectsSortInjection(t *testing.T) {
	attacks := []struct {
		name, field, direction string
	}{
		{"sleep sortField", "IF(1=1,SLEEP(2),0)", ""},
		{"sleep appended to column", "gmt_create,IF(1=1,SLEEP(2),0)", "desc"},
		{"sql comment", "gmt_create desc; DROP TABLE merchant_user_discount_code", ""},
		{"substring of allowed column", "gmt_crea", ""},
		{"sortType injection", "gmt_create", "desc; SELECT SLEEP(2)"},
		{"sortType substring", "gmt_create", "a"},
	}
	for _, tt := range attacks {
		t.Run(tt.name, func(t *testing.T) {
			require.Panics(t, func() { merchantUserDiscountCodeSortKey(tt.field, tt.direction) })
		})
	}
	require.Equal(t, "gmt_modify asc", merchantUserDiscountCodeSortKey("gmt_modify", "asc"))
}
