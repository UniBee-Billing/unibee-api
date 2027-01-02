package jwt

import (
	"context"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/golang-jwt/jwt/v5"
	"strings"
	"time"
	"unibee/api/bean/detail"
	"unibee/internal/cmd/config"
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"
	"unibee/internal/query"
	"unibee/utility"
)

const (
	TOKEN_PREFIX                   = "UniBee.Portal."
	TOKENTYPEUSER                  = "USER"
	TOKENTYPEMERCHANTMember        = "MERCHANT_MEMBER"
	USER_TYPE_TOKEN_COOKIE_KEY     = "__" + TOKEN_PREFIX + TOKENTYPEUSER + ".Token"
	MERCHANT_TYPE_TOKEN_COOKIE_KEY = "__" + TOKEN_PREFIX + TOKENTYPEMERCHANTMember + ".Token"
)

func IsPortalToken(token string) bool {
	return strings.HasPrefix(token, TOKEN_PREFIX)
}

func PortalTokenFromAuthorization(authorization string) string {
	authorization = strings.TrimSpace(authorization)
	if len(authorization) >= len("Bearer ") && strings.EqualFold(authorization[:len("Bearer ")], "Bearer ") {
		authorization = strings.TrimSpace(authorization[len("Bearer "):])
	}
	if !IsPortalToken(authorization) {
		return ""
	}
	return authorization
}

func ParsePortalToken(accessToken string) *model.TokenClaims {
	utility.Assert(len(config.GetConfigInstance().Server.JwtKey) > 0, "server error: tokenKey is nil")
	accessToken = strings.Replace(accessToken, TOKEN_PREFIX, "", 1)
	// Legacy member tokens append a timestamp outside the JWT signature.
	if index := strings.LastIndex(accessToken, "_"); index > 0 {
		suffix := accessToken[index+1:]
		if len(suffix) == len("20060102150405") && strings.Trim(suffix, "0123456789") == "" {
			accessToken = accessToken[:index]
		}
	}
	parts := strings.Split(accessToken, ".")
	utility.Assert(len(parts) == 3, "invalid token")
	payload, err := jwt.NewParser().DecodeSegment(parts[1])
	utility.Assert(err == nil && strings.HasPrefix(strings.TrimSpace(string(payload)), "{"), "invalid token")
	parsedAccessToken, parseErr := jwt.ParseWithClaims(accessToken, &model.TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.GetConfigInstance().Server.JwtKey), nil
	})
	return portalTokenClaims(parsedAccessToken, parseErr)
}

func portalTokenClaims(token *jwt.Token, parseErr error) *model.TokenClaims {
	// Preserve non-format validation behavior, including expiration handling.
	utility.Assert(!errors.Is(parseErr, jwt.ErrTokenMalformed) && token != nil, "invalid token")
	claims, ok := token.Claims.(*model.TokenClaims)
	utility.Assert(ok && claims != nil, "invalid token")
	return claims
}

func CreatePortalToken(tokenType model.TokenType, merchantId uint64, id uint64, email string, lang string) (string, error) {
	utility.Assert(len(config.GetConfigInstance().Server.JwtKey) > 0, "server error: tokenKey is nil")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"tokenType":  tokenType,
			"merchantId": merchantId,
			"id":         id,
			"email":      email,
			"lang":       lang,
			"exp":        time.Now().Add(time.Hour * 1).Unix(),
		})

	tokenString, err := token.SignedString([]byte(config.GetConfigInstance().Server.JwtKey))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s%s", TOKEN_PREFIX, tokenString), nil
}

func CreateMemberPortalToken(ctx context.Context, tokenType model.TokenType, merchantId uint64, memberId uint64, email string) (string, error) {
	utility.Assert(len(config.GetConfigInstance().Server.JwtKey) > 0, "server error: tokenKey is nil")
	one := query.GetMerchantMemberById(ctx, memberId)
	utility.Assert(one != nil, "member not found")
	permissionKey := GetMemberPermissionKey(ctx, one)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"tokenType":     tokenType,
			"merchantId":    merchantId,
			"id":            memberId,
			"email":         email,
			"exp":           time.Now().Add(time.Hour * 1).Unix(),
			"permissionKey": permissionKey,
		})

	tokenString, err := token.SignedString([]byte(config.GetConfigInstance().Server.JwtKey))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s%s_%s", TOKEN_PREFIX, tokenString, gtime.Now().Format("20060102150405")), nil
}

func GetMemberPermissionKey(ctx context.Context, one *entity.MerchantMember) string {
	isOwner, permission, _ := detail.ConvertMemberPermissions(ctx, one)
	permissionKey := fmt.Sprintf("%v_%s", isOwner, utility.MD5(utility.MarshalToJsonString(permission)))
	return permissionKey
}

func getAuthTokenRedisKey(token string) string {
	return fmt.Sprintf("auth#%s#%s", config.GetConfigInstance().Env, token)
}

func PutAuthTokenToCache(ctx context.Context, token string, value string) bool {
	err := g.Redis().SetEX(ctx, getAuthTokenRedisKey(token), value, config.GetConfigInstance().Auth.Login.Expire)
	if err != nil {
		g.Log().Errorf(ctx, "PutAuthTokenToCache, error:%s", err.Error())
		return false
	}
	return true
}

func PutAuthTokenToCacheWithExpire(ctx context.Context, token string, value string, expireSeconds int64) bool {
	err := g.Redis().SetEX(ctx, getAuthTokenRedisKey(token), value, expireSeconds)
	if err != nil {
		g.Log().Errorf(ctx, "PutAuthTokenToCacheWithExpire, error:%s", err.Error())
		return false
	}
	return true
}

func IsAuthTokenAvailable(ctx context.Context, token string) bool {
	get, err := g.Redis().Get(ctx, getAuthTokenRedisKey(token))
	if err != nil {
		g.Log().Errorf(ctx, "IsAuthTokenAvailable, error:%s", err.Error())
		return false
	}
	if get != nil && len(get.String()) > 0 {
		return true
	}
	return false
}

func ResetAuthTokenTTL(ctx context.Context, token string) bool {
	expire, err := g.Redis().Expire(ctx, getAuthTokenRedisKey(token), config.GetConfigInstance().Auth.Login.Expire)
	if err != nil {
		g.Log().Errorf(ctx, "ResetAuthTokenTTL, error:%s", err.Error())
		return false
	}
	return expire == 1
}

func DelAuthToken(ctx context.Context, token string) bool {
	_, err := g.Redis().Del(ctx, getAuthTokenRedisKey(token))
	if err != nil {
		g.Log().Errorf(ctx, "DelAuthToken, error:%s", err.Error())
		return false
	}
	return true
}
