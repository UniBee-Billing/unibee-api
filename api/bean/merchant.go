package bean

import (
	"strings"
	entity "unibee/internal/model/entity/default"
)

// Merchant is the seller-facing (customer/public) merchant DTO. It only carries
// brand-level public fields used to render plans, checkout pages and invoice
// branding. Legal billing fields (address/companyVatNumber/companyRegistryCode)
// and operator-only data (email/phone/host/userId/type/location/createTime) are
// excluded. Authenticated merchant settings use MerchantProfile.
type Merchant struct {
	Id          uint64 `json:"id"          description:"merchant_id"`                // merchant_id
	Name        string `json:"name"        description:"name"`                       // name
	CompanyLogo string `json:"companyLogo" description:"company_logo"`               // company_logo
	HomeUrl     string `json:"homeUrl"     description:""`                           //
	TimeZone    string `json:"timeZone"    description:"merchant default time zone"` // merchant default time zone
	CompanyName string `json:"companyName" description:"company_name"`               // company_name
	CountryCode string `json:"countryCode" dc:"Country Code"`
	CountryName string `json:"countryName" dc:"Country Name"`
}

// MerchantProfile is the operator-only full merchant DTO. It is exclusively used
// by the merchant's own settings endpoints (/merchant/profile/*) where the
// authenticated operator views and edits their own organization data. It still
// goes through an explicit mapping so sensitive entity columns such as ApiKey /
// WebhookSecret are never serialized to clients.
type MerchantProfile struct {
	Id                  uint64 `json:"id"          description:"merchant_id"`                // merchant_id
	UserId              int64  `json:"userId"      description:"create_user_id"`             // create_user_id
	Type                int    `json:"type"        description:"type"`                       // type
	Email               string `json:"email"       description:"email"`                      // email
	Name                string `json:"name"        description:"name"`                       // name
	Location            string `json:"location"    description:"location"`                   // location
	Address             string `json:"address"     description:"address"`                    // address
	CompanyLogo         string `json:"companyLogo" description:"company_logo"`               // company_logo
	HomeUrl             string `json:"homeUrl"     description:""`                           //
	Phone               string `json:"phone"       description:"phone"`                      // phone
	CreateTime          int64  `json:"createTime"  description:"create utc time"`            // create utc time
	TimeZone            string `json:"timeZone"    description:"merchant default time zone"` // merchant default time zone
	Host                string `json:"host"        description:"merchant user portal host"`  // merchant user portal host
	CompanyName         string `json:"companyName" description:"company_name"`               // company_name
	CountryCode         string `json:"countryCode" dc:"Country Code"`
	CountryName         string `json:"countryName" dc:"Country Name"`
	CompanyVatNumber    string `json:"companyVatNumber" dc:"Country Vat Number"`
	CompanyRegistryCode string `json:"companyRegistryCode" dc:"Country Registry Code"`
}

type PublicMerchant struct {
	Id          uint64 `json:"id"          description:"merchant_id"`
	Name        string `json:"name"        description:"name"`
	CompanyLogo string `json:"companyLogo" description:"company_logo"`
	HomeUrl     string `json:"homeUrl"     description:""`
	TimeZone    string `json:"timeZone"    description:"merchant default time zone"`
	CompanyName string `json:"companyName" description:"company_name"`
	CountryCode string `json:"countryCode" dc:"Country Code"`
	CountryName string `json:"countryName" dc:"Country Name"`
}

func SimplifyMerchant(one *entity.Merchant) *Merchant {
	if one == nil {
		return nil
	}
	return &Merchant{
		Id:          one.Id,
		Name:        one.Name,
		CompanyLogo: one.CompanyLogo,
		HomeUrl:     one.HomeUrl,
		TimeZone:    one.TimeZone,
		CompanyName: one.CompanyName,
		CountryCode: one.CountryCode,
		CountryName: one.CountryName,
	}
}

func SimplifyMerchantProfile(one *entity.Merchant) *MerchantProfile {
	if one == nil {
		return nil
	}
	createTime := one.CreateTime
	if createTime == 0 && one.GmtCreate != nil {
		createTime = one.GmtCreate.Timestamp()
	}
	return &MerchantProfile{
		Id:                  one.Id,
		UserId:              one.UserId,
		Type:                one.Type,
		Email:               one.Email,
		CompanyVatNumber:    one.BusinessNum,
		Name:                one.Name,
		CompanyRegistryCode: one.Idcard,
		Location:            one.Location,
		Address:             one.Address,
		CompanyLogo:         one.CompanyLogo,
		HomeUrl:             one.HomeUrl,
		Phone:               one.Phone,
		CreateTime:          createTime,
		TimeZone:            one.TimeZone,
		Host:                one.Host,
		CompanyName:         one.CompanyName,
		CountryCode:         one.CountryCode,
		CountryName:         one.CountryName,
	}
}

func SimplifyPublicMerchant(one *entity.Merchant) *PublicMerchant {
	if one == nil {
		return nil
	}
	return &PublicMerchant{
		Id:          one.Id,
		Name:        one.Name,
		CompanyLogo: one.CompanyLogo,
		HomeUrl:     one.HomeUrl,
		TimeZone:    one.TimeZone,
		CompanyName: one.CompanyName,
		CountryCode: one.CountryCode,
		CountryName: one.CountryName,
	}
}

// MerchantMember is the attribution-scope operator DTO ("who performed this
// action"). It is embedded in operation logs, admin notes, pending updates and
// credit transactions, all of which only need to identify the staff member. It
// MUST NOT carry security-sensitive operator data (mobile, blank-password flag,
// 2FA type, connected OAuth accounts, free-form metadata); the merchant's own
// settings / team-management views use the full MerchantMemberDetail instead.
type MerchantMember struct {
	Id         uint64 `json:"id"         description:"userId"`          // userId
	MerchantId uint64 `json:"merchantId" description:"merchant id"`     // merchant id
	Email      string `json:"email"      description:"email"`           // email
	FirstName  string `json:"firstName"  description:"first name"`      // first name
	LastName   string `json:"lastName"   description:"last name"`       // last name
	CreateTime int64  `json:"createTime" description:"create utc time"` // create utc time
	IsOwner    bool   `json:"isOwner" description:"Check Member is Owner" `
}

func SimplifyMerchantMember(one *entity.MerchantMember) *MerchantMember {
	if one == nil {
		return nil
	}
	isOwner := false
	if strings.Contains(one.Role, "Owner") {
		isOwner = true
	}
	return &MerchantMember{
		Id:         one.Id,
		MerchantId: one.MerchantId,
		Email:      one.Email,
		FirstName:  one.FirstName,
		LastName:   one.LastName,
		CreateTime: one.CreateTime,
		IsOwner:    isOwner,
	}
}

type MerchantMemberDevice struct {
	Name                     string `json:"name"         description:"Name"` // userId
	Identity                 string `json:"identity"     description:"Identity"`
	LastLoginTime            int64  `json:"lastLoginTime" description:"Last Login Time"`
	LastActiveTime           int64  `json:"lastActiveTime" description:"Last Active Time"`
	LastTotpVerificationTime int64  `json:"lastTotpVerificationTime" description:"Last Totp Verification Time"`
	Status                   bool   `json:"status" description:"true-Active, false-Offline"`
	IPAddress                string `json:"ipAddress"     description:"IP Address"`
	CurrentDevice            bool   `json:"currentDevice" description:"Is CurrentDevice"`
}

type Oauth struct {
	Provider      string `json:"provider"`
	ProviderId    string `json:"providerId"`
	Name          string `json:"name"`
	Image         string `json:"image"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"emailVerified"`
}

type OauthIdentity struct {
	Identity        string            `json:"identity"`
	OAuthAccountMap map[string]*Oauth `json:"oauthAccountsMap" description:"Map of connected OAuth accounts"`
}

type MerchantMultiCurrencyConfig struct {
	Name            string                    `json:"name"`
	DefaultCurrency string                    `json:"defaultCurrency"`
	MultiCurrencies []*MerchantCurrencyConfig `json:"currencyConfigs"`
	LastUpdateTime  int64                     `json:"lastUpdateTime" description:"Last Update UTC Time"`
}

type MerchantCurrencyConfig struct {
	Currency     string  `json:"currency" description:"target currency"`
	AutoExchange bool    `json:"autoExchange" description:"using https://app.exchangerate-api.com/ to update exchange rate if true, the exchange APIKey need setup first"`
	ExchangeRate float64 `json:"exchangeRate"  description:"the exchange rate of gateway, no setup required if AutoExchange is true"`
}
