package user

import (
	"context"
	"unibee/api/bean"
	beandetail "unibee/api/bean/detail"
	"unibee/api/user/subscription"
	"unibee/internal/consts"
	"unibee/internal/logic/subscription/service/detail"
	"unibee/internal/query"
)

func (c *ControllerSubscription) Detail(ctx context.Context, req *subscription.DetailReq) (res *subscription.DetailRes, err error) {
	assertCurrentUserSubscription(ctx, req.SubscriptionId)
	subscriptionDetail, err := detail.SubscriptionDetail(ctx, req.SubscriptionId)
	if err != nil {
		return nil, err
	}
	scrubSubscriptionDetailMerchantMember(subscriptionDetail)
	return &subscription.DetailRes{
		User:                                subscriptionDetail.User,
		PromoCreditAccounts:                 bean.SimplifyCreditAccountList(ctx, query.GetCreditAccountListByUserId(ctx, subscriptionDetail.User.Id, consts.CreditAccountTypePromo)),
		CreditAccounts:                      bean.SimplifyCreditAccountList(ctx, query.GetCreditAccountListByUserId(ctx, subscriptionDetail.User.Id, consts.CreditAccountTypeMain)),
		Subscription:                        subscriptionDetail.Subscription,
		Plan:                                bean.CustomerPlanView(subscriptionDetail.Plan),
		Gateway:                             beandetail.UserGatewayFromGateway(subscriptionDetail.Gateway),
		AddonParams:                         subscriptionDetail.AddonParams,
		Addons:                              bean.CustomerPlanAddonList(subscriptionDetail.Addons),
		LatestInvoice:                       subscriptionDetail.LatestInvoice,
		UnfinishedSubscriptionPendingUpdate: subscriptionDetail.UnfinishedSubscriptionPendingUpdate,
	}, nil
}
