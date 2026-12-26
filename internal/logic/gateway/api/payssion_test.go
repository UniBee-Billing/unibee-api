package api

import (
	"context"
	"fmt"
	"testing"
	_interface "unibee/internal/interface"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

func TestForPayssion(t *testing.T) {
	apiKey := gatewayTestEnv(t, "UNIBEE_TEST_PAYSSION_API_KEY")
	apiSecret := gatewayTestEnv(t, "UNIBEE_TEST_PAYSSION_API_SECRET")
	pay := &Payssion{}
	_, _, _ = pay.GatewayTest(context.Background(), &_interface.GatewayTestReq{
		Key:                 apiKey,
		Secret:              apiSecret,
		SubGateway:          "",
		GatewayPaymentTypes: nil,
	})
}

func TestForPayssionGetPaymentDetail(t *testing.T) {
	apiKey := gatewayTestEnv(t, "UNIBEE_TEST_PAYSSION_API_KEY")
	apiSecret := gatewayTestEnv(t, "UNIBEE_TEST_PAYSSION_API_SECRET")
	pay := &Payssion{}
	res, err := pay.GatewayPaymentDetail(context.Background(), &entity.MerchantGateway{
		GatewayKey:    apiKey,
		GatewaySecret: apiSecret,
	}, "T120926320315372", &entity.Payment{
		PaymentId: "pay20250120lYdJKhnvfoBi7W9",
	})
	if err != nil {
		t.Error(err)
	} else {
		fmt.Printf("%s", utility.MarshalToJsonString(res))
	}
}

func TestForGetSubGatewayData(t *testing.T) {
	list := fetchPayssionPaymentTypes(context.Background())
	for _, i := range list {
		fmt.Println(utility.MarshalToJsonString(i))
	}
}
