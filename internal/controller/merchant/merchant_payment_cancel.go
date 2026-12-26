package merchant

import (
	"context"
	_interface "unibee/internal/interface/context"
	"unibee/internal/logic/payment/service"
	"unibee/internal/query"
	"unibee/utility"

	"unibee/api/merchant/payment"
)

func (c *ControllerPayment) Cancel(ctx context.Context, req *payment.CancelReq) (res *payment.CancelRes, err error) {
	one := query.GetPaymentByPaymentId(ctx, req.PaymentId)
	utility.Assert(one != nil, "payment not found")
	utility.Assert(one.MerchantId == _interface.GetMerchantId(ctx), "payment not found")
	err = service.PaymentGatewayCancel(ctx, one)
	if err != nil {
		return nil, err
	}
	return &payment.CancelRes{}, nil
}
