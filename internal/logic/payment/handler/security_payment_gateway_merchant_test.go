package handler

import (
	"context"
	"testing"

	"unibee/internal/consts"
	_ "unibee/internal/logic/context" // Register the request context implementation.
	invoicehandler "unibee/internal/logic/invoice/handler"
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"

	"github.com/stretchr/testify/require"
)

func TestSecurityPaymentGatewayMerchantBoundary(t *testing.T) {
	tests := []struct {
		name            string
		gatewayMerchant uint64
		archived        bool
	}{
		{name: "same merchant", gatewayMerchant: 1},
		{name: "archived gateway for same merchant", gatewayMerchant: 1, archived: true},
		{name: "different merchant", gatewayMerchant: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payment := &entity.Payment{
				PaymentId:  "pay_merchant_boundary",
				MerchantId: 1,
				GatewayId:  10,
				Status:     consts.PaymentCreated,
			}
			gateway := &entity.MerchantGateway{Id: payment.GatewayId, MerchantId: tt.gatewayMerchant}
			if tt.archived {
				gateway.IsDeleted = 1
			}
			ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{
				PreloadData: &model.PreloadData{
					Payments: map[string]*entity.Payment{payment.PaymentId: payment},
					Gateways: map[uint64]*entity.MerchantGateway{gateway.Id: gateway},
				},
			})

			if tt.gatewayMerchant == payment.MerchantId {
				require.NoError(t, invoicehandler.EnsurePaymentGatewayMerchant(ctx, payment))
				return
			}

			req := &HandlePayReq{PaymentId: payment.PaymentId, PayStatusEnum: consts.PaymentSuccess}
			require.EqualError(t, HandlePaySuccess(ctx, req), "gateway not belong to payment merchant")
			require.Equal(t, int(consts.PaymentCreated), payment.Status)

			payment.Status = consts.PaymentSuccess
			require.EqualError(t, HandlePaySuccess(ctx, req), "gateway not belong to payment merchant")
			invoice, err := invoicehandler.UpdateInvoiceFromPayment(ctx, payment)
			require.EqualError(t, err, "gateway not belong to payment merchant")
			require.Nil(t, invoice)
		})
	}
}
