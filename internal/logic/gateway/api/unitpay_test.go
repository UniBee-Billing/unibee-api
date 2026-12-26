package api

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"testing"
	_interface "unibee/internal/interface"
	"unibee/utility"
)

func TestForCreateNewUnitPay(t *testing.T) {
	apiKey := gatewayTestEnv(t, "UNIBEE_TEST_UNITPAY_PUBLIC_KEY")
	apiSecret := gatewayTestEnv(t, "UNIBEE_TEST_UNITPAY_SECRET")
	unitpay := &UnitPay{}
	_, _, _ = unitpay.GatewayTest(context.Background(), &_interface.GatewayTestReq{
		Key:                 apiKey,
		Secret:              apiSecret,
		SubGateway:          "",
		GatewayPaymentTypes: nil,
	})
}

func TestForGetUnitPay(t *testing.T) {
	ctx := context.Background()
	//publickey := "423641-fae73"
	secret := gatewayTestEnv(t, "UNIBEE_TEST_UNITPAY_SECRET")
	urlPath := "/api?method=getPayment"
	param := map[string]interface{}{}
	param["paymentId"] = 44359757316
	responseJson, err := SendUnitPayPaymentRequest(ctx, secret, "GET", urlPath, param, false)
	if err != nil {
		t.Error(err)
	}
	g.Log().Debugf(ctx, "responseJson: %s", utility.MarshalToJsonString(responseJson))
}

func TestForGetUnitPayForProd(t *testing.T) {
	ctx := context.Background()
	//publickey := "423641-fae73"
	secret := gatewayTestEnv(t, "UNIBEE_TEST_UNITPAY_PROD_SECRET")
	urlPath := "/api?method=getPayment"
	param := map[string]interface{}{}
	param["paymentId"] = 2183488712
	responseJson, err := SendUnitPayPaymentRequest(ctx, secret, "GET", urlPath, param, true)
	if err != nil {
		t.Error(err)
	}
	g.Log().Debugf(ctx, "responseJson: %s", utility.MarshalToJsonString(responseJson))
}

func TestForCreateRefundUnitPay(t *testing.T) {
	ctx := context.Background()
	secret := gatewayTestEnv(t, "UNIBEE_TEST_UNITPAY_SECRET")
	urlPath := "/api?method=refundPayment"
	param := map[string]interface{}{}
	param["paymentId"] = "383117770"
	param["sum"] = 1000
	responseJson, err := SendUnitPayPaymentRequest(ctx, secret, "GET", urlPath, param, false)
	if err != nil {
		t.Error(err)
	}
	g.Log().Debugf(ctx, "responseJson: %s", utility.MarshalToJsonString(responseJson))
}

func TestForRefundDetailUnitPay(t *testing.T) {
	ctx := context.Background()
	secret := gatewayTestEnv(t, "UNIBEE_TEST_UNITPAY_SECRET")
	urlPath := "/api?method=getPayment"
	param := map[string]interface{}{}
	param["paymentId"] = "12358132134"
	responseJson, err := SendUnitPayPaymentRequest(ctx, secret, "GET", urlPath, param, false)
	if err != nil {
		t.Error(err)
	}
	g.Log().Debugf(ctx, "responseJson: %s", utility.MarshalToJsonString(responseJson))
}

func TestForGetSubscriptionUnitPay(t *testing.T) {
	ctx := context.Background()
	secret := gatewayTestEnv(t, "UNIBEE_TEST_UNITPAY_SECRET")
	urlPath := "/api?method=getSubscription"
	param := map[string]interface{}{}
	param["subscriptionId"] = "1"
	responseJson, err := SendUnitPayPaymentRequest(ctx, secret, "GET", urlPath, param, false)
	if err != nil {
		t.Error(err)
	}
	g.Log().Debugf(ctx, "responseJson: %s", utility.MarshalToJsonString(responseJson))
}

func TestForGetSubscriptionListUnitPay(t *testing.T) {
	ctx := context.Background()
	secret := gatewayTestEnv(t, "UNIBEE_TEST_UNITPAY_SECRET")
	urlPath := "/api?method=listSubscriptions"
	param := map[string]interface{}{}
	param["projectId"] = "443597"
	responseJson, err := SendUnitPayPaymentRequest(ctx, secret, "GET", urlPath, param, false)
	if err != nil {
		t.Error(err)
	}
	g.Log().Debugf(ctx, "responseJson: %s", utility.MarshalToJsonString(responseJson))
}
