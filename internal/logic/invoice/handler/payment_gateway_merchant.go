package handler

import (
	"context"

	entity "unibee/internal/model/entity/default"
	"unibee/internal/query"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// EnsurePaymentGatewayMerchant rejects a settlement whose gateway belongs to
// another merchant. Callers that mark an invoice paid must use this so a
// missed check on an entry point cannot complete the payment.
func EnsurePaymentGatewayMerchant(ctx context.Context, payment *entity.Payment) error {
	if payment == nil || payment.GatewayId == 0 {
		return nil
	}
	gateway := query.GetGatewayById(ctx, payment.GatewayId)
	if gateway != nil && gateway.MerchantId == payment.MerchantId {
		return nil
	}
	var gatewayMerchantId uint64
	if gateway != nil {
		gatewayMerchantId = gateway.MerchantId
	}
	g.Log().Errorf(ctx, "reject payment success, gateway merchant mismatch paymentId:%s gatewayId:%d paymentMerchantId:%d gatewayMerchantId:%d",
		payment.PaymentId, payment.GatewayId, payment.MerchantId, gatewayMerchantId)
	return gerror.New("gateway not belong to payment merchant")
}
