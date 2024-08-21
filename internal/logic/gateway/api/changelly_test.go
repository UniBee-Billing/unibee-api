package api

import (
	"context"
	"fmt"
	"testing"
	"time"
	"unibee/internal/logic/gateway/gateway_bean"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

func TestForApiKey(t *testing.T) {
	ctx := context.Background()
	changelly := Changelly{}
	_, _, err := changelly.GatewayTest(ctx, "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")
	if err != nil {
		return
	}
}

func TestForGetCurrencies(t *testing.T) {
	ctx := context.Background()
	changelly := Changelly{}
	_, err := changelly.GatewayGetCurrency(ctx, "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")
	if err != nil {
		return
	}
}

//func TestForGetCurrencyRate(t *testing.T) {
//	ctx := context.Background()
//	changelly := Changelly{}
//	_, err := changelly.GatewayGetFiatCurrencyRate(ctx, "105ee736f1d01918ffd7c794ebc4b6e94169454e10fbcf094a347f0a370c7f08", "***REMOVED***", "EUR", "USDT20")
//	if err != nil {
//		return
//	}
//}

func TestForGetCurrencyProviderList(t *testing.T) {
	ctx := context.Background()
	changelly := Changelly{}
	//_, err := changelly.GatewayGetFiatCurrencyList(ctx, "105ee736f1d01918ffd7c794ebc4b6e94169454e10fbcf094a347f0a370c7f08", "***REMOVED***")
	trans, err := changelly.GatewayCryptoFiatTrans(ctx, &gateway_bean.GatewayCryptoFromCurrencyAmountDetailReq{
		Amount:      106,
		Currency:    "USD",
		CountryCode: "FR",
		Gateway: &entity.MerchantGateway{
			Id:                    29,
			MerchantId:            0,
			EnumKey:               0,
			GatewayType:           0,
			GatewayName:           "",
			Name:                  "",
			SubGateway:            "",
			BrandData:             "",
			Logo:                  "",
			Host:                  "",
			GatewayAccountId:      "",
			GatewayKey:            "",
			GatewaySecret:         "",
			Custom:                "",
			GmtCreate:             nil,
			GmtModify:             nil,
			Description:           "",
			WebhookKey:            "",
			WebhookSecret:         "",
			UniqueProductId:       "",
			CreateTime:            0,
			IsDeleted:             0,
			CryptoReceiveCurrency: "",
		},
	})
	if err != nil {
		return
	}
	fmt.Println(utility.MarshalToJsonString(trans))
}

func TestForTimeFormat(t *testing.T) {
	fmt.Println(time.Now().Format("2006-01-02T15:04:05.876Z"))
	fmt.Println(fmt.Sprintf("PDF Generated on %s", time.Now().Format(time.RFC850)))
	fmt.Println(utility.ConvertCentToDollarStr(108, "USDT"))
	//urlPath := "/api/payment/v1/payments/aa6f2858-550d-46a5-9f51-e4917622e546"
	//response, err := SendChangellyPaymentRequest(context.Background(), "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAo0ZcQUdWeUxBqd5JWyhFMi4ddM6sQlIVD8TYOJ2sQQXeTKC9F7yictb6I4TXk+YxQc1G7RS+9BebDQup/sck1L57EDJecjrWjylQxE10dSE2wPKVDeDPxfGd5L8Wk+iSfH6OJr1QwoWILchLLpZsDSksvb8eq/R/1r4ol45VvukCI9soM64wvKo2INnvNMTdQsnrgX3X//Bb5XxqmqY+l8YLDSHfReVsOQArW/QNs1fQ4MILo049SVuy7gBgYAAj2P4YdjEezGXQwk7lhGq2W6QSYdXCjD9eW/cHP1GcvAPX966wfkje5ITLvCTWmkvJLuSNt2sHjNT0yb3u66Nm0QIDAQAB", "MIIEvgIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQCjRlxBR1Z5TEGp3klbKEUyLh10zqxCUhUPxNg4naxBBd5MoL0XvKJy1vojhNeT5jFBzUbtFL70F5sNC6n+xyTUvnsQMl5yOtaPKVDETXR1ITbA8pUN4M/F8Z3kvxaT6JJ8fo4mvVDChYgtyEsulmwNKSy9vx6r9H/WviiXjlW+6QIj2ygzrjC8qjYg2e80xN1CyeuBfdf/8FvlfGqapj6XxgsNId9F5Ww5ACtb9A2zV9DgwgujTj1JW7LuAGBgACPY/hh2MR7MZdDCTuWEarZbpBJh1cKMP15b9wc/UZy8A9f3rrB+SN7khMu8JNaaS8ku5I23aweM1PTJve7ro2bRAgMBAAECggEABHFF0amLvZ7TYI2sSEnXDCT7ZzINDNGSl3cUfQHemHb86UUsWp4m0LdvCegI55IeqqWCYFwCpWiTru4E0OpWjbVQauHmoPa0iiOmehjeFNEeXhnw7/Y7IQMlzSiyiBFkFErAj7xHRhZVB2MzlyUU8+INa2zs/DfEV1xIMCDOzh7EwRJ5eCiOk807GYY8lvoeivkTZ6KCcHWx82BNvF/UdIdyhsbh2WIsq0Qn0S0QIQJI6GND3sxAdi6MqTVr6SoowF0PZiLxGaf3yuXy0s4yVruMznnLnE2Y1wA8WWbuc0KWAi9XpzSjK0CpARj3RI7QtaQWV8ESqFO82MbrtkQHOQKBgQDYnBx5y3GkZ5rhbd8z6P52/k+jfkfCJGtkdPMlcFtSqOt8gigQLL3t3DHNMohZiNFDVHxHgdqNvnUFwLKraRY7YGwZxToOTOvy8RgSCkoP/xTLzntQfFJQI1FsKuTaEBmiCOMpfnB9Z8oTg9knHUIlhYMYCs2NHVkKfimm60kkzQKBgQDA91VrGqLN49CVUIR3NzD4NjlJtICPmtkbwFJdTnAInk3OtUTNsj0j8vnnYtcFxbtG7+fWczfs7RLqwM33BBBS34iHn7ZawTgMo3pjrOYUIISG0TDxY9uRZsrJYjJZyzsSJXFeMjf9MvYqmqRO6ettqeNvnpTy5pYLAIEXzwDqFQKBgGsKaj/9u0DlOfJgm0ZJw0YGUlCW3NshqDhSWr2LknV8qDI1F5s2oPzkLXAboqmsJM1C+M9Vai1Vivq2yRRPr/7TnVf20MO0W30Iiz6O+x6AjURR2zpg1URoz5nGcKUaA7DA95DPvMMcAQ43v53GpaNpIOlGnWE4uYGn6uljqBeZAoGBAIvXMlnp9a4LuO9caIMUxjI66Y1WeAyaBVitKYNhAqPcRTrV9sSytMhGn4BmCrmuMCgaWAL7gL38mMbzbs/ibAoC4KiYv8hJWlseZeWyORLA9gnVtAhbe5WFztPei+qy814VMHE5J4Yg1nDNnOFreCgDBEWxwPO+02GpveQJKfp5AoGBALnXw2dc0TLOqONuRykM29iez0vkoRHmUlahf6bM85b2Mh2jRxfzjn1QbTVffgqgfy1UshHBGKMVrDVVaM15W1EBgVGLNYTrdzxfyZs6R2oDmQstnTplz0tGq838VfNehkQY50DzTn4PUIGEp+dmhNws61nZQDQzK/XYBetuHU6m", "GET", urlPath, map[string]interface{}{})
	//if err != nil {
	//	return
	//}
	//fmt.Println(response)
}
