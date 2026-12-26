package member

import (
	"github.com/stretchr/testify/require"
	"testing"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

func TestSecurityCannotSuspendOwner(t *testing.T) {
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"Cannot suspend owner account", func() { assertMemberCanBeSuspended(&entity.MerchantMember{Role: "Owner"}) })
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"Member Already Suspended", func() { assertMemberCanBeSuspended(&entity.MerchantMember{Role: "Admin", Status: 2}) })
	require.NotPanics(t, func() { assertMemberCanBeSuspended(&entity.MerchantMember{Role: "Admin"}) })
}

func TestSecuritySuspendedMemberCannotPasswordLogin(t *testing.T) {
	require.PanicsWithValue(t, utility.SystemAssertPrefix+"Your account has been suspended. Please contact billing admin for further assistance.", func() { assertMemberCanLogin(&entity.MerchantMember{Status: 2}) })
	require.NotPanics(t, func() { assertMemberCanLogin(&entity.MerchantMember{}) })
}
