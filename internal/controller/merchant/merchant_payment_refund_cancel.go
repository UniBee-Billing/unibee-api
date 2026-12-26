package merchant

import (
	"context"
	_interface "unibee/internal/interface/context"
	"unibee/internal/logic/payment/service"
	"unibee/internal/query"
	"unibee/utility"

	"unibee/api/merchant/payment"
)

func (c *ControllerPayment) RefundCancel(ctx context.Context, req *payment.RefundCancelReq) (res *payment.RefundCancelRes, err error) {
	one := query.GetRefundByRefundId(ctx, req.RefundId)
	utility.Assert(one != nil && one.MerchantId == _interface.GetMerchantId(ctx), "refund not found")
	err = service.PaymentRefundGatewayCancel(ctx, one)
	if err != nil {
		return nil, err
	}
	return &payment.RefundCancelRes{}, nil
}
