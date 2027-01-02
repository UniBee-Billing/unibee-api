package discount

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// MultiUserDiscountExport (TaskMultiUserDiscountV2Export) reads sortField/sortType
// straight from the task payload. Malicious ORDER BY expressions must never reach SQL.
func TestMultiUserDiscountExportSortInjection(t *testing.T) {
	attacks := []struct {
		name, field, direction string
	}{
		{"sleep sortField", "IF(1=1,SLEEP(2),0)", ""},
		{"sleep appended to column", "gmt_create,IF(1=1,SLEEP(2),0)", "desc"},
		{"substring of allowed column", "gmt_crea", ""},
		{"sortType injection", "gmt_create", "desc; SELECT SLEEP(2)"},
		{"sortType substring", "gmt_create", "d"},
		{"case injection", "GMT_CREATE", ""},
		{"backtick injection", "gmt_create` desc", ""},
	}
	for _, tt := range attacks {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, "gmt_create desc", merchantUserDiscountCodeSortKey(tt.field, tt.direction))
		})
	}
	require.Equal(t, "apply_amount asc", merchantUserDiscountCodeSortKey("apply_amount", "asc"))
	require.Equal(t, "gmt_modify desc", merchantUserDiscountCodeSortKey("gmt_modify", ""))
}
