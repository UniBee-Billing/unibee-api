package session

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"strconv"
	"unibee/api/merchant/session"
	"unibee/internal/cmd/config"
	"unibee/internal/logic/jwt"
	"unibee/internal/logic/user"
	entity "unibee/internal/model/entity/default"
	"unibee/internal/query"
	"unibee/utility"
)

const userSessionRedisPrefix = "UserPortalSession:"

func userSessionRedisKey(session string) string {
	return userSessionRedisPrefix + session
}

func validUserSessionFormat(session string) bool {
	if len(session) != 40 {
		return false
	}
	for _, c := range session {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

func storeUserSession(ctx context.Context, session string, userId uint64, ttl int64, returnUrl, cancelUrl string) {
	key := userSessionRedisKey(session)
	_, err := g.Redis().Set(ctx, key, userId)
	utility.AssertError(err, "Server Error")
	_, err = g.Redis().Expire(ctx, key, ttl)
	utility.AssertError(err, "Server Error")
	for _, item := range []struct{ suffix, value string }{{"_returnUrl", returnUrl}, {"_cancelUrl", cancelUrl}} {
		if len(item.value) > 0 {
			_, err = g.Redis().Set(ctx, key+item.suffix, item.value)
			utility.AssertError(err, "Server Error")
			_, err = g.Redis().Expire(ctx, key+item.suffix, ttl)
			utility.AssertError(err, "Server Error")
		}
	}
}

func UserSessionTransfer(ctx context.Context, session string) (*entity.UserAccount, string, string) {
	utility.Assert(len(session) > 0, "Session Is Nil")
	utility.Assert(validUserSessionFormat(session), "Invalid Session")
	key := userSessionRedisKey(session)
	id, err := g.Redis().Get(ctx, key)
	utility.AssertError(err, "System Error")
	// Keep existing tickets readable without renewing or consuming them.
	if id == nil || id.IsNil() {
		key = session
		id, err = g.Redis().Get(ctx, key)
		utility.AssertError(err, "System Error")
		if id != nil && !id.IsNil() && !id.IsEmpty() {
			ttl, ttlErr := g.Redis().Do(ctx, "PTTL", key)
			utility.AssertError(ttlErr, "System Error")
			utility.Assert(ttl != nil && ttl.Int64() > 0, "Session Expired")
		}
	}
	utility.Assert(id != nil && !id.IsNil() && !id.IsEmpty(), "Session Expired")
	utility.Assert(len(id.String()) > 0, "Invalid Session")
	userId, err := strconv.Atoi(id.String())
	utility.AssertError(err, "System Error")
	one := query.GetUserAccountById(ctx, uint64(userId))
	utility.Assert(one != nil, "Invalid Session, User Not Found")
	utility.Assert(one.Status != 2, "Your account has been suspended. Please contact billing admin for further assistance.")
	var returnUrl = ""
	returnData, err := g.Redis().Get(ctx, key+"_returnUrl")
	if err == nil {
		returnUrl = returnData.String()
	}
	var cancelUrl = ""
	cancelUrlData, err := g.Redis().Get(ctx, key+"_cancelUrl")
	if err == nil {
		cancelUrl = cancelUrlData.String()
	}
	return one, returnUrl, cancelUrl
}

func NewUserSession(ctx context.Context, merchantId uint64, userId uint64, returnUrl string, cancelUrl string) (clientToken string, clientSession string, err error) {
	merchantInfo := query.GetMerchantById(ctx, merchantId)
	one := query.GetUserAccountById(ctx, userId)
	utility.Assert(merchantInfo != nil, "merchant not found")
	utility.AssertError(err, "Server Error")
	utility.Assert(one != nil && one.MerchantId == merchantId, "user not found")
	utility.Assert(one.Status != 2, "Your account has been suspended. Please contact billing admin for further assistance.")
	// create user session
	ss := utility.GenerateSecureRandomAlphanumeric(40)
	storeUserSession(ctx, ss, one.Id, config.GetConfigInstance().Auth.Login.Expire, returnUrl, cancelUrl)

	token, err := jwt.CreatePortalToken(jwt.TOKENTYPEUSER, one.MerchantId, one.Id, one.Email, one.Language)
	fmt.Println("logged-in, save email/id in token: ", one.Email, "/", one.Id)
	utility.AssertError(err, "Server Error")
	utility.Assert(jwt.PutAuthTokenToCache(ctx, token, fmt.Sprintf("User#%d", one.Id)), "Cache Error")

	return token, ss, nil
}

func NewUserPortalSession(ctx context.Context, merchantId uint64, req *session.NewReq) (res *session.NewRes, err error) {
	one, err := user.QueryOrCreateUser(ctx, &user.NewUserInternalReq{
		ExternalUserId: req.ExternalUserId,
		Email:          req.Email,
		FirstName:      req.FirstName,
		LastName:       req.LastName,
		Password:       req.Password,
		Phone:          req.Phone,
		Address:        req.Address,
		MerchantId:     merchantId,
	})
	merchantInfo := query.GetMerchantById(ctx, merchantId)
	utility.Assert(merchantInfo != nil, "merchant not found")
	utility.AssertError(err, "Server Error")
	utility.Assert(one != nil, "Server Error")
	utility.Assert(one.Status != 2, "Your account has been suspended. Please contact billing admin for further assistance.")
	// create user session
	ss := utility.GenerateSecureRandomAlphanumeric(40)
	storeUserSession(ctx, ss, one.Id, config.GetConfigInstance().Auth.Login.Expire*60, req.ReturnUrl, req.CancelUrl)

	token, err := jwt.CreatePortalToken(jwt.TOKENTYPEUSER, one.MerchantId, one.Id, req.Email, one.Language)
	fmt.Println("logged-in, save email/id in token: ", req.Email, "/", one.Id)
	utility.AssertError(err, "Server Error")
	utility.Assert(jwt.PutAuthTokenToCache(ctx, token, fmt.Sprintf("User#%d", one.Id)), "Cache Error")
	url := ""
	if len(merchantInfo.Host) > 0 {
		url = fmt.Sprintf("%s://%s/session-result?session=%s", config.GetConfigInstance().Server.GetDomainScheme(), merchantInfo.Host, ss)
	}
	//utility.Assert(len(merchantInfo.Host) > 0, "user portal host not set")
	return &session.NewRes{
		UserId:         strconv.FormatUint(one.Id, 10),
		ExternalUserId: req.ExternalUserId,
		Email:          req.Email,
		Url:            url,
		ClientToken:    token,
		ClientSession:  ss,
	}, nil
}
