package merchant

import (
	"context"
	"unibee/internal/consumer/webhook/message"
	dao "unibee/internal/dao/default"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"

	"unibee/api/merchant/webhook"
)

func (c *ControllerWebhook) ResendWebhook(ctx context.Context, req *webhook.ResendWebhookReq) (res *webhook.ResendWebhookRes, err error) {
	var entry *entity.MerchantWebhookLog
	err = dao.MerchantWebhookLog.Ctx(ctx).Where(dao.MerchantWebhookLog.Columns().Id, req.LogId).Scan(&entry)
	utility.AssertError(err, "webhook log not found")
	requireMerchantWebhookLog(ctx, entry)
	return &webhook.ResendWebhookRes{SendResult: message.ResentWebhook(ctx, req.LogId)}, nil
}
