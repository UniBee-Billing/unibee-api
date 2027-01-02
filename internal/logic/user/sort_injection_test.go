package user

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUserListRejectsSortInjection(t *testing.T) {
	attacks := []struct {
		name, field, direction string
	}{
		{"sleep sortField", "IF(1=1,SLEEP(2),0)", ""},
		{"sleep appended to column", "email,IF(1=1,SLEEP(2),0)", "desc"},
		{"sortType injection", "email", "desc; SELECT SLEEP(2)"},
		{"sortType substring", "email", "d"},
		{"backtick injection", "email` desc", ""},
	}
	for _, tt := range attacks {
		t.Run(tt.name, func(t *testing.T) {
			require.Panics(t, func() { userListSortKey(tt.field, tt.direction) })
		})
	}
	// user_id is an API alias mapped to the real primary key column id.
	require.Equal(t, "id asc", userListSortKey("user_id", "asc"))
	require.Equal(t, "gmt_create desc", userListSortKey("", "desc"))
}
