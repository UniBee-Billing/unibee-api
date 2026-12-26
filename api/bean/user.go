package bean

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/encoding/gjson"
	"strconv"
	_interface "unibee/internal/interface/context"
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

type NewUser struct {
	ExternalUserId     string `json:"externalUserId" dc:"ExternalUserId"`
	Email              string `json:"email" dc:"Email" v:"required"`
	FirstName          string `json:"firstName" dc:"First Name"`
	LastName           string `json:"lastName" dc:"Last Name"`
	Phone              string `json:"phone" dc:"Phone" `
	Address            string `json:"address" dc:"Address"`
	UserName           string `json:"userName" dc:"UserName"`
	CountryCode        string `json:"countryCode" dc:"CountryCode"`
	State              string `json:"state" dc:"State"`
	Type               int64  `json:"type" dc:"User type, 1-Individual|2-Business"`
	CompanyName        string `json:"companyName" dc:"company name"`
	VatNumber          string `json:"vatNumber" dc:"vat number"`
	City               string `json:"city" dc:"city"`
	ZipCode            string `json:"zipCode" dc:"zip_code"`
	Language           string `json:"language" dc:"User Language, en|ru|cn|vi|bp"`
	RegistrationNumber string `json:"registrationNumber" dc:"RegistrationNumber"`
}

type UserAccount struct {
	Id                 uint64                 `json:"id"                 description:"userId"`                                    // userId
	MerchantId         uint64                 `json:"merchantId"         description:"merchant_id"`                               // merchant_id
	UserName           string                 `json:"userName"           description:"user name"`                                 // user name
	Mobile             string                 `json:"mobile"             description:"mobile"`                                    // mobile
	Email              string                 `json:"email"              description:"email"`                                     // email
	Gender             string                 `json:"gender"             description:"gender"`                                    // gender
	AvatarUrl          string                 `json:"avatarUrl"          description:"avator url"`                                // avator url
	IsSpecial          int                    `json:"isSpecial"          description:"is special account（0.no，1.yes）- deperated"` // is special account（0.no，1.yes）- deperated
	Birthday           string                 `json:"birthday"           description:"brithday"`                                  // brithday
	Profession         string                 `json:"profession"         description:"profession"`                                // profession
	School             string                 `json:"school"             description:"school"`                                    // school
	State              string                 `json:"state,omitempty"    description:"State"`
	LastLoginAt        int64                  `json:"lastLoginAt"        description:"last login time, utc time"`   // last login time, utc time
	IsRisk             int                    `json:"isRisk"             description:"is risk account (deperated)"` // is risk account (deperated)
	GatewayId          uint64                 `json:"gatewayId"          description:"gateway_id"`                  // gateway_id
	Version            int                    `json:"version"            description:"version"`                     // version
	Phone              string                 `json:"phone"              description:"phone"`                       // phone
	Address            string                 `json:"address"            description:"address"`                     // address
	FirstName          string                 `json:"firstName"          description:"first name"`                  // first name
	LastName           string                 `json:"lastName"           description:"last name"`                   // last name
	CompanyName        string                 `json:"companyName"        description:"company name"`                // company name
	VATNumber          string                 `json:"vATNumber"          description:"vat number"`                  // vat number
	Telegram           string                 `json:"telegram"           description:"telegram"`                    // telegram
	WhatsAPP           string                 `json:"whatsAPP"           description:"whats app"`                   // whats app
	WeChat             string                 `json:"weChat"             description:"wechat"`                      // wechat
	TikTok             string                 `json:"tikTok"             description:"tictok"`                      // tictok
	LinkedIn           string                 `json:"linkedIn"           description:"linkedin"`                    // linkedin
	Facebook           string                 `json:"facebook"           description:"facebook"`                    // facebook
	OtherSocialInfo    string                 `json:"otherSocialInfo"    description:""`                            //
	PaymentMethod      string                 `json:"paymentMethod"      description:""`                            //
	CountryCode        string                 `json:"countryCode"        description:"country_code"`                // country_code
	CountryName        string                 `json:"countryName"        description:"country_name"`                // country_name
	SubscriptionName   string                 `json:"subscriptionName"   description:"subscription name"`           // subscription name
	SubscriptionId     string                 `json:"subscriptionId"     description:"subscription id"`             // subscription id
	SubscriptionStatus int                    `json:"subscriptionStatus" description:"sub status， 1-Pending｜2-Active｜3-PendingInActive | 4-Cancel | 5-Expire | 6- Suspend| 7-Incomplete | 8-Processing | 9-Failed"`
	RecurringAmount    int64                  `json:"recurringAmount"    description:"total recurring amount, cent"` // total recurring amount, cent
	BillingType        int                    `json:"billingType"        description:"1-recurring,2-one-time"`       // 1-recurring,2-one-time
	TimeZone           string                 `json:"timeZone"           description:""`                             //
	CreateTime         int64                  `json:"createTime"         description:"create utc time"`              // create utc time
	ExternalUserId     string                 `json:"externalUserId"     description:"external_user_id"`             // external_user_id
	Status             int                    `json:"status"             description:"0-Active, 2-Suspend"`
	TaxPercentage      int64                  `json:"taxPercentage"      description:"taxPercentage，1000 = 10%"`           // taxPercentage，1000 = 10%
	Type               int64                  `json:"type"               description:"User type, 1-Individual|2-Business"` // User type, 1-Individual|2-Business
	City               string                 `json:"city" dc:"city"`
	ZipCode            string                 `json:"zipCode" dc:"zip_code"`
	Language           string                 `json:"language" dc:"User Language, en|ru|cn|vi|bp"`
	RegistrationNumber string                 `json:"registrationNumber" dc:"RegistrationNumber"`
	Metadata           map[string]interface{} `json:"metadata"                  description:""`
	GatewayPaymentType string                 `json:"gatewayPaymentType"              description:""`
	Custom             string                 `json:"custom" dc:"Custom"`
}

func simplifyUserAccount(one *entity.UserAccount, maskMetadata bool) *UserAccount {
	if one == nil {
		return nil
	}
	gatewayId, _ := strconv.ParseUint(one.GatewayId, 10, 64)
	var metadata = make(map[string]interface{})
	if len(one.MetaData) > 0 {
		err := gjson.Unmarshal([]byte(one.MetaData), &metadata)
		if err != nil {
			fmt.Printf("SimplifyUserAccount Unmarshal Metadata error:%s", err.Error())
		}
	}
	// todo mark hide metadata when not open api
	//if _interface.Context() != nil &&
	//	_interface.Context().Get(ctx) != nil &&
	//	_interface.Context().Get(ctx).IsOpenApiCall {
	//
	//}
	if maskMetadata {
		metadata = utility.MaskSensitiveMetadata(metadata)
	}
	return &UserAccount{
		Id:                 one.Id,
		MerchantId:         one.MerchantId,
		UserName:           one.UserName,
		Mobile:             one.Mobile,
		Email:              one.Email,
		Gender:             one.Gender,
		Type:               one.Type,
		TaxPercentage:      one.TaxPercentage,
		AvatarUrl:          one.AvatarUrl,
		GatewayPaymentType: one.ReMark,
		IsSpecial:          one.IsSpecial,
		Birthday:           one.Birthday,
		Profession:         one.Profession,
		School:             one.School,
		LastLoginAt:        one.LastLoginAt,
		IsRisk:             one.IsRisk,
		GatewayId:          gatewayId,
		Version:            one.Version,
		Phone:              one.Phone,
		Address:            one.Address,
		FirstName:          one.FirstName,
		LastName:           one.LastName,
		CompanyName:        one.CompanyName,
		VATNumber:          one.VATNumber,
		Telegram:           one.Telegram,
		WhatsAPP:           one.WhatsAPP,
		WeChat:             one.WeChat,
		TikTok:             one.TikTok,
		LinkedIn:           one.LinkedIn,
		Facebook:           one.Facebook,
		OtherSocialInfo:    one.OtherSocialInfo,
		PaymentMethod:      one.PaymentMethod,
		CountryCode:        one.CountryCode,
		CountryName:        one.CountryName,
		State:              one.ReMark,
		SubscriptionName:   one.SubscriptionId,
		SubscriptionId:     one.SubscriptionId,
		SubscriptionStatus: one.SubscriptionStatus,
		RecurringAmount:    one.RecurringAmount,
		BillingType:        one.BillingType,
		TimeZone:           one.TimeZone,
		CreateTime:         one.CreateTime,
		ExternalUserId:     one.ExternalUserId,
		Status:             one.Status,
		City:               one.City,
		ZipCode:            one.ZipCode,
		Language:           one.Language,
		RegistrationNumber: one.RegistrationNumber,
		Metadata:           metadata,
		Custom:             one.Custom,
	}
}

func SimplifyUserAccount(one *entity.UserAccount) *UserAccount {
	return simplifyUserAccount(one, false)
}
func SimplifyUserAccountWithoutMetadataMask(one *entity.UserAccount) *UserAccount {
	return simplifyUserAccount(one, false)
}
func SimplifyUserAccountWithContext(ctx context.Context, one *entity.UserAccount) *UserAccount {
	return simplifyUserAccount(one, ShouldMaskUserMetadataForPortal(ctx))
}
func SimplifyUserAccountWithMetadataMask(one *entity.UserAccount) *UserAccount {
	return simplifyUserAccount(one, true)
}
func ShouldMaskUserMetadataForPortal(ctx context.Context) bool {
	c := safeContextData(ctx)
	return c != nil && !c.IsOpenApiCall && (c.IsAdminPortalCall || c.User != nil)
}
func safeContextData(ctx context.Context) (data *model.Context) {
	defer func() {
		if recover() != nil {
			data = nil
		}
	}()
	return _interface.Context().Get(ctx)
}

func IsCustomerPortalContext(ctx context.Context) bool {
	c := safeContextData(ctx)
	return c != nil && c.User != nil && !c.IsAdminPortalCall && !c.IsOpenApiCall
}
