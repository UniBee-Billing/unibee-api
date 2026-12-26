package merchant

import (
	"context"
	_interface "unibee/internal/interface/context"
	role2 "unibee/internal/logic/role"
	"unibee/utility"

	"unibee/api/merchant/role"
)

func (c *ControllerRole) New(ctx context.Context, req *role.NewReq) (res *role.NewRes, err error) {
	requireMerchantOwner(ctx)
	utility.Assert(len(req.Role) > 0, "invalid role")
	err = role2.NewMerchantRole(ctx, &role2.CreateRoleInternalReq{
		MerchantId:     _interface.GetMerchantId(ctx),
		Role:           req.Role,
		PermissionData: req.Permissions,
	})
	if err != nil {
		return nil, err
	}
	return &role.NewRes{}, nil
}
