package merchant

import (
	"context"
	member2 "unibee/internal/logic/member"
	"unibee/internal/query"

	"unibee/api/merchant/member"
)

func (c *ControllerMember) Release(ctx context.Context, req *member.ReleaseReq) (res *member.ReleaseRes, err error) {
	requireMerchantOwner(ctx)
	requireMerchantMemberRecord(ctx, query.GetMerchantMemberById(ctx, req.MemberId))
	member2.ReleaseMember(ctx, req.MemberId)
	return &member.ReleaseRes{}, nil
}
