package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInvoiceListRejectsSortInjection(t *testing.T) {
	attacks := []struct {
		name, field, direction string
	}{
		{"sleep sortField", "IF(1=1,SLEEP(2),0)", ""},
		{"sleep appended to column", "gmt_create,IF(1=1,SLEEP(2),0)", "desc"},
		{"sortType injection", "gmt_create", "desc; SELECT SLEEP(2)"},
		{"sortType substring", "gmt_create", "d"},
		{"substring of allowed column", "gmt_crea", ""},
	}
	for _, tt := range attacks {
		t.Run(tt.name, func(t *testing.T) {
			require.Panics(t, func() { invoiceListSortKey(tt.field, tt.direction) })
		})
	}
	require.Equal(t, "total_amount asc", invoiceListSortKey("total_amount", "asc"))
}

// Open-source invoice list historically ignores sortType when sortField is empty.
func TestInvoiceListIgnoresSortTypeWithoutSortField(t *testing.T) {
	require.Equal(t, "gmt_create desc", invoiceListSortKey("", "asc"))
	require.Equal(t, "gmt_create desc", invoiceListSortKey("", "desc"))
	require.Equal(t, "gmt_create desc", invoiceListSortKey("", ""))
}
