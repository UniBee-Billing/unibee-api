package merchant

import (
	"context"
	"unibee/api/bean/detail"
	_interface "unibee/internal/interface/context"
	entity "unibee/internal/model/entity/default"
	"unibee/internal/query"
	"unibee/utility"

	"unibee/api/merchant/discount"
)

// requireMerchantDiscountCode rejects a missing code and another merchant's code
// with the same message.
func requireMerchantDiscountCode(ctx context.Context, one *entity.MerchantDiscountCode) {
	utility.Assert(one != nil && one.MerchantId == _interface.GetMerchantId(ctx), "code not found")
}

func (c *ControllerDiscount) Detail(ctx context.Context, req *discount.DetailReq) (res *discount.DetailRes, err error) {
	one := query.GetDiscountById(ctx, req.Id)
	requireMerchantDiscountCode(ctx, one)
	return &discount.DetailRes{Discount: detail.ConvertMerchantDiscountCodeDetail(ctx, one)}, nil
}
