package export

import (
	"testing"

	"github.com/stretchr/testify/require"
	entity "unibee/internal/model/entity/default"
)

func TestSecurityOwnershipExportMemberAndMerchant(t *testing.T) {
	task := &entity.MerchantBatchTask{MerchantId: 1, MemberId: 9}
	for _, tc := range []struct {
		name             string
		merchant, member uint64
		allowed          bool
	}{
		{"owner", 1, 9, true},
		{"same member different merchant", 2, 9, false},
		{"other member", 1, 10, false},
		{"missing merchant", 0, 9, false},
		{"missing member", 1, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.allowed, taskBelongsToMerchantMember(task, tc.merchant, tc.member))
		})
	}
	require.False(t, taskBelongsToMerchantMember(nil, 1, 9))
	require.False(t, taskBelongsToMerchantMember(&entity.MerchantBatchTask{MerchantId: 1, MemberId: 0}, 1, 0))
}

func TestSecurityBatchExportSuspendedMember(t *testing.T) {
	for _, tc := range []struct {
		member *entity.MerchantMember
		want   bool
	}{
		{nil, false}, {&entity.MerchantMember{Status: 0}, false}, {&entity.MerchantMember{Status: 2}, true},
	} {
		if got := isMerchantMemberSuspended(tc.member); got != tc.want {
			t.Fatalf("suspended=%v want=%v", got, tc.want)
		}
	}
}
