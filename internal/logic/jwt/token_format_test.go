package jwt

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
	"unibee/internal/cmd/config"
	"unibee/internal/model"
)

func formatTestKey(t *testing.T) []byte {
	t.Helper()
	previous := config.GetConfigInstance().Server.JwtKey
	config.GetConfigInstance().Server.JwtKey = "local-token-format-regression-fixture"
	t.Cleanup(func() { config.GetConfigInstance().Server.JwtKey = previous })
	return []byte(config.GetConfigInstance().Server.JwtKey)
}

func TestPortalFormatPreservesLegacyValidationBehavior(t *testing.T) {
	key := formatTestKey(t)
	for _, method := range []jwtlib.SigningMethod{jwtlib.SigningMethodHS256, jwtlib.SigningMethodHS384, jwtlib.SigningMethodHS512} {
		for _, scenario := range []string{"current", "expired", "no-exp", "future-nbf", "different-key", "versioned-member"} {
			t.Run(method.Alg()+"/"+scenario, func(t *testing.T) {
				fields := jwtlib.MapClaims{"tokenType": TOKENTYPEUSER, "merchantId": 15656, "id": 123, "email": "fixture@example.invalid"}
				if scenario == "versioned-member" {
					fields["tokenType"] = TOKENTYPEMERCHANTMember
					fields["tokenVersion"] = 2
					fields["permissionKey"] = "fixture-permissions"
					fields["deviceId"] = "fixture-device"
				}
				switch scenario {
				case "current", "different-key":
					fields["exp"] = time.Now().Add(time.Hour).Unix()
				case "expired":
					fields["exp"] = time.Now().Add(-time.Hour).Unix()
				case "future-nbf":
					fields["nbf"] = time.Now().Add(time.Hour).Unix()
				}
				signingKey := key
				if scenario == "different-key" {
					signingKey = []byte("other-local-format-fixture")
				}
				raw, err := jwtlib.NewWithClaims(method, fields).SignedString(signingKey)
				require.NoError(t, err)
				for _, suffix := range []string{"", "_20261228120000"} {
					var claims *model.TokenClaims
					require.NotPanics(t, func() { claims = ParsePortalToken(TOKEN_PREFIX + raw + suffix) })
					require.NotNil(t, claims)
					require.EqualValues(t, 15656, claims.MerchantId)
					require.EqualValues(t, 123, claims.Id)
					require.Equal(t, "fixture@example.invalid", claims.Email)
					// Compare with the pre-change parser on existing token formats.
					rawToken := strings.Replace(TOKEN_PREFIX+raw+suffix, TOKEN_PREFIX, "", 1)
					baseline, _ := jwtlib.ParseWithClaims(rawToken, &model.TokenClaims{}, func(*jwtlib.Token) (interface{}, error) { return key, nil })
					require.NotNil(t, baseline)
					require.Equal(t, baseline.Claims.(*model.TokenClaims), claims)

				}
			})
		}
	}
}

func TestPortalFormatRejectsMalformedInput(t *testing.T) {
	key := formatTestKey(t)
	b64 := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	header := b64(`{"alg":"HS256","typ":"JWT"}`)
	payload := b64(`{"merchantId":15656,"id":123}`)
	cases := []string{"", TOKEN_PREFIX, TOKEN_PREFIX + "x", TOKEN_PREFIX + "a.b", TOKEN_PREFIX + "a.b.c.d", TOKEN_PREFIX + "!." + payload + ".AA", TOKEN_PREFIX + b64(`{`) + "." + payload + ".AA", TOKEN_PREFIX + header + ".!.AA", TOKEN_PREFIX + header + "." + b64(`{"id":`) + ".AA", TOKEN_PREFIX + header + "." + b64(`{"id":"not-a-number"}`) + ".AA", TOKEN_PREFIX + header + "." + payload + ".!"}
	for _, content := range []string{"null", "[]", `"text"`, "123", "true", ""} {
		cases = append(cases, TOKEN_PREFIX+header+"."+b64(content)+".AA")
	}
	for i, input := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			defer func() {
				r := recover()
				require.NotNil(t, r)
				require.Contains(t, fmt.Sprint(r), "invalid token")
				require.NotContains(t, fmt.Sprint(r), "runtime error")
			}()
			ParsePortalToken(input)
		})
	}
	raw, err := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, jwtlib.MapClaims{}).SignedString(key)
	require.NoError(t, err)
	// No new mandatory fields are introduced for legacy claims.
	require.NotPanics(t, func() { require.NotNil(t, ParsePortalToken(TOKEN_PREFIX+raw)) })
}

func TestPortalFormatProtectsNilAndClaimsType(t *testing.T) {
	var typedNil *model.TokenClaims
	cases := []*jwtlib.Token{nil, {}, {Claims: typedNil}, {Claims: jwtlib.MapClaims{"id": 123}}}
	for i, token := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			defer func() {
				r := recover()
				require.NotNil(t, r)
				require.Contains(t, fmt.Sprint(r), "invalid token")
				require.NotContains(t, fmt.Sprint(r), "runtime error")
			}()
			portalTokenClaims(token, nil)
		})
	}
	claims := &model.TokenClaims{Id: 123}
	require.Panics(t, func() {
		portalTokenClaims(&jwtlib.Token{Claims: claims}, fmt.Errorf("wrapped: %w", jwtlib.ErrTokenMalformed))
	})
	for _, err := range []error{nil, jwtlib.ErrTokenExpired, jwtlib.ErrTokenSignatureInvalid, jwtlib.ErrTokenUnverifiable, jwtlib.ErrTokenNotValidYet} {
		// Valid=false alone must not alter the existing validation policy in this batch.
		require.Same(t, claims, portalTokenClaims(&jwtlib.Token{Claims: claims, Valid: false}, err))
	}
}

func TestPortalFormatRetainsEnvelopeContract(t *testing.T) {
	key := formatTestKey(t)
	raw, err := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, jwtlib.MapClaims{"id": 123}).SignedString(key)
	require.NoError(t, err)
	require.EqualValues(t, 123, ParsePortalToken(raw).Id)
	claims := ParsePortalToken(TOKEN_PREFIX + raw + "_20240102030405")
	require.EqualValues(t, 123, claims.Id)
}
