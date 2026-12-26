package merchant

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	redismq "github.com/jackyang-hk/go-redismq"
	"strings"
	"unibee/api/bean"
	redismq2 "unibee/internal/cmd/redismq"
	dao "unibee/internal/dao/default"
	_interface "unibee/internal/interface/context"
	merchant2 "unibee/internal/logic/merchant"
	"unibee/internal/logic/operation_log"
	"unibee/internal/query"
	"unibee/time"
	"unibee/utility"

	"unibee/api/merchant/profile"
)

func (c *ControllerProfile) Update(ctx context.Context, req *profile.UpdateReq) (res *profile.UpdateRes, err error) {
	if len(req.TimeZone) > 0 {
		utility.Assert(time.CheckTimeZone(req.TimeZone), fmt.Sprintf("Invalid Timezone:%s", req.TimeZone))
	}
	merchant := query.GetMerchantById(ctx, _interface.GetMerchantId(ctx))
	utility.Assert(merchant != nil, "merchantInfo not found")
	var companyLogo = merchant.CompanyLogo
	if len(req.CompanyLogo) > 0 {
		utility.Assert(strings.HasPrefix(req.CompanyLogo, "http://") || strings.HasPrefix(req.CompanyLogo, "https://"), "companyLogo Invalid, should has http:// or https:// prefix")
		companyLogo = req.CompanyLogo
	}
	utility.Assert(!strings.Contains(companyLogo, ".svg"), "companyLogo type err, please using other image type instead of SVG")
	_, err = dao.Merchant.Ctx(ctx).Data(g.Map{
		dao.Merchant.Columns().Email:       req.Email,
		dao.Merchant.Columns().Address:     req.Address,
		dao.Merchant.Columns().CompanyName: req.CompanyName,
		dao.Merchant.Columns().CompanyLogo: companyLogo,
		dao.Merchant.Columns().CountryCode: req.CountryCode,
		dao.Merchant.Columns().CountryName: req.CountryName,
		dao.Merchant.Columns().BusinessNum: req.CompanyVatNumber,
		dao.Merchant.Columns().Idcard:      req.CompanyRegistryCode,
		dao.Merchant.Columns().Phone:       req.Phone,
		dao.Merchant.Columns().TimeZone:    req.TimeZone,
		dao.Merchant.Columns().Host:        req.Host,
		dao.Merchant.Columns().GmtModify:   gtime.Now(),
	}).Where(dao.Merchant.Columns().Id, _interface.Context().Get(ctx).MerchantMember.MerchantId).OmitEmpty().Update()
	if err != nil {
		return nil, err
	}
	operation_log.AppendOptLog(ctx, &operation_log.OptLogRequest{
		MerchantId:     merchant.Id,
		Target:         fmt.Sprintf("Profile"),
		Content:        "Update",
		UserId:         0,
		SubscriptionId: "",
		InvoiceId:      "",
		PlanId:         0,
		DiscountCode:   "",
	}, err)
	merchant2.ReloadAllMerchantsCacheForSDKAuthBackground()

	_, _ = redismq.Send(&redismq.Message{
		Topic:      redismq2.TopicMerchantUpdatedWebhook.Topic,
		Tag:        redismq2.TopicMerchantUpdatedWebhook.Tag,
		Body:       fmt.Sprintf("%d", merchant.Id),
		CustomData: map[string]interface{}{"CreateFrom": utility.ReflectCurrentFunctionName()},
	})

	return &profile.UpdateRes{Merchant: bean.SimplifyMerchantProfile(query.GetMerchantById(ctx, _interface.Context().Get(ctx).MerchantMember.MerchantId))}, nil
}
