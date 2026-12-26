package api

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"testing"
	_interface "unibee/internal/interface"
	defaultAlipayClient "unibee/internal/logic/gateway/api/alipay/api"
	"unibee/internal/logic/gateway/api/alipay/api/model"
	"unibee/internal/logic/gateway/api/alipay/api/request/auth"
	responseAuth "unibee/internal/logic/gateway/api/alipay/api/response/auth"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

func TestForAlipay(t *testing.T) {
	key := gatewayTestEnv(t, "UNIBEE_TEST_ALIPAY_PUBLIC_KEY")
	secret := gatewayTestEnv(t, "UNIBEE_TEST_ALIPAY_PRIVATE_KEY")
	subGateway := gatewayTestEnv(t, "UNIBEE_TEST_ALIPAY_CLIENT_ID")
	pay := &Alipay{}
	_, _, _ = pay.GatewayTest(context.Background(), &_interface.GatewayTestReq{
		Key:                 key,
		Secret:              secret,
		SubGateway:          subGateway,
		GatewayPaymentTypes: nil,
	})
}

func TestForAlipayPlus(t *testing.T) {
	key := gatewayTestEnv(t, "UNIBEE_TEST_ALIPAY_PUBLIC_KEY")
	secret := gatewayTestEnv(t, "UNIBEE_TEST_ALIPAY_PRIVATE_KEY")
	subGateway := gatewayTestEnv(t, "UNIBEE_TEST_ALIPAY_CLIENT_ID")
	pay := &AlipayPlus{}
	_, _, _ = pay.GatewayTest(context.Background(), &_interface.GatewayTestReq{
		Key:        key,
		Secret:     secret,
		SubGateway: subGateway,
		GatewayPaymentTypes: []*_interface.GatewayPaymentType{&_interface.GatewayPaymentType{
			Name:        "",
			PaymentType: "ALIPAY_CN",
			CountryName: "",
			AutoCharge:  false,
			Category:    "",
		}},
	})
}

func TestForAlipayGetPaymentDetail(t *testing.T) {
	key := gatewayTestEnv(t, "UNIBEE_TEST_ALIPAY_PUBLIC_KEY")
	secret := gatewayTestEnv(t, "UNIBEE_TEST_ALIPAY_PRIVATE_KEY")
	subGateway := gatewayTestEnv(t, "UNIBEE_TEST_ALIPAY_CLIENT_ID")
	pay := &Alipay{}
	res, err := pay.GatewayPaymentDetail(context.Background(), &entity.MerchantGateway{
		Host:          "https://open-de-global.alipay.com",
		GatewayKey:    key,
		GatewaySecret: secret,
		SubGateway:    subGateway,
	}, "202502151640109000001906B0208391400", &entity.Payment{
		PaymentId: "pay202502152PgZfEdH8wyayLu",
	})
	if err != nil {
		g.Log().Errorf(context.Background(), "error:%s", err.Error())
	} else {
		fmt.Printf("%s", utility.MarshalToJsonString(res))
	}
}

func TestForPaymentTypes(t *testing.T) {
	fmt.Printf("%s", utility.MarshalToJsonString(fetchAlipayPlusPaymentTypes(context.Background())))
}

func TestAutochargeAudit(t *testing.T) {
	key := gatewayTestEnv(t, "UNIBEE_TEST_ALIPAY_PUBLIC_KEY")
	secret := gatewayTestEnv(t, "UNIBEE_TEST_ALIPAY_PRIVATE_KEY")
	subGateway := gatewayTestEnv(t, "UNIBEE_TEST_ALIPAY_CLIENT_ID")
	client := defaultAlipayClient.NewDefaultAlipayClient(
		"https://open-de-global.alipay.com",
		subGateway,
		secret,
		key, false)
	request, authConsultRequest := auth.NewAlipayAuthConsultRequest()
	authConsultRequest.CustomerBelongsTo = model.ALIPAY_CN
	authConsultRequest.AuthRedirectUrl = "https://www.yourRedirectUrl.com"
	authConsultRequest.Scopes = []model.ScopeType{model.ScopeTypeAgreementPay}
	authConsultRequest.AuthState = uuid.NewString()
	authConsultRequest.TerminalType = model.WEB

	execute, err := client.Execute(request)
	if err != nil {
		print(err.Error())
		return
	}
	response := execute.(*responseAuth.AlipayAuthConsultResponse)
	fmt.Println("response: ", utility.MarshalToJsonString(response))
	fmt.Println("NormalUrl: ", response.NormalUrl)
}
