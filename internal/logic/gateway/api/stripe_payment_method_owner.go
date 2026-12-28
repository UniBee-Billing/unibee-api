package api

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/stripe/stripe-go/v78"
	dao "unibee/internal/dao/default"
	entity "unibee/internal/model/entity/default"
)

// checkStripePaymentMethodOwner only reads the existing customer mapping.
// A missing mapping must not create a customer or permit an unscoped detach.
func checkStripePaymentMethodOwner(ctx context.Context, gateway *entity.MerchantGateway, userId uint64, method *stripe.PaymentMethod) error {
	if gateway == nil || gateway.Id == 0 || userId == 0 || method == nil ||
		method.Customer == nil || method.Customer.ID == "" {
		return gerror.New("payment method not found")
	}
	var user *entity.GatewayUser
	err := dao.GatewayUser.Ctx(ctx).
		Where(dao.GatewayUser.Columns().UserId, userId).
		Where(dao.GatewayUser.Columns().GatewayId, gateway.Id).
		Where(dao.GatewayUser.Columns().IsDeleted, 0).
		OmitNil().Scan(&user)
	if err != nil || user == nil || user.IsDeleted != 0 || user.UserId != userId || user.GatewayId != gateway.Id ||
		user.GatewayUserId == "" || user.GatewayUserId != method.Customer.ID {
		return gerror.New("payment method not found")
	}
	return nil
}
