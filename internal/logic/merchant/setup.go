package merchant

import (
	"context"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"time"
	"unibee/internal/cmd/config"
	"unibee/internal/consumer/webhook/log"
	"unibee/internal/query"
	"unibee/utility"
)

func SetupForCloudMode(ctx context.Context, merchantId uint64) error {
	if config.GetConfigInstance().Mode == "cloud" && !config.GetConfigInstance().IsProd() {
		//if cloud version setup default sendgrid, vat, stripe gateway
		//{
		//	name, data := email.GetDefaultMerchantEmailConfig(ctx, consts.CloudModeManagerMerchantId)
		//	if len(name) > 0 && len(data) > 0 {
		//		_ = email.SetupMerchantEmailConfig(ctx, merchantId, name, data, true)
		//	}
		//}
		//{
		//	stripeGateway := query.GetDefaultGatewayByGatewayName(ctx, consts.CloudModeManagerMerchantId, "stripe")
		//	if stripeGateway != nil {
		//		service.SetupGateway(ctx, merchantId, stripeGateway.GatewayName, stripeGateway.GatewayKey, stripeGateway.GatewaySecret, stripeGateway.SubGateway, nil, nil, nil, nil, nil)
		//	}
		//}
	}
	return nil
}

func ReloadAllMerchantsCacheForSDKAuthBackground() {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(openApiKeyGraceCacheTTL)*time.Second)
		defer cancel()
		var err error
		defer func() {
			if exception := recover(); exception != nil {
				if v, ok := exception.(error); ok && gerror.HasStack(v) {
					err = v
				} else {
					err = gerror.NewCodef(gcode.CodeInternalPanic, "%+v", exception)
				}
				log.PrintPanic(ctx, err)
				return
			}
		}()
		list := query.GetActiveMerchantList(ctx)
		if len(list) > 0 {
			_, _ = g.Redis().Set(ctx, "UniBee#AllMerchants", utility.MarshalToJsonString(list))
			for _, one := range list {
				if ctx.Err() != nil {
					return
				}
				PutOpenApiKeyToCache(ctx, one.ApiKey, one.Id)
			}
		}
	}()
}
