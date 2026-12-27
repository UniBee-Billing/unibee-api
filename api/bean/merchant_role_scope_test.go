package bean

import (
	"testing"
	entity "unibee/internal/model/entity/default"
)

func TestSecurityBatchRoleScope(t *testing.T) {
	for _, tc := range []struct {
		name     string
		role     *entity.MerchantRole
		merchant uint64
		want     bool
	}{
		{"active", &entity.MerchantRole{MerchantId: 1}, 1, true},
		{"foreign", &entity.MerchantRole{MerchantId: 2}, 1, false},
		{"deleted", &entity.MerchantRole{MerchantId: 1, IsDeleted: 1}, 1, false},
		{"timestamp deleted", &entity.MerchantRole{MerchantId: 1, IsDeleted: 1700000000}, 1, false},
		{"missing", nil, 1, false}, {"zero merchant", &entity.MerchantRole{}, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsMerchantRoleActiveForMerchant(tc.role, tc.merchant); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}
