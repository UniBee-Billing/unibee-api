package middleware

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSecurityRequestLogRedactsNestedCredentials(t *testing.T) {
	body := `{"email":"a@example.test","password":"p-secret","list":[{"apiKey":"key-secret","verificationCode":"otp-secret"}],"OAuth":{"clientSecret":"oauth-secret"},"authorization":"bearer-secret"}`
	got := sanitizeRequestBodyForLog(body)
	for _, secret := range []string{"p-secret", "key-secret", "otp-secret", "oauth-secret", "bearer-secret"} {
		require.NotContains(t, got, secret)
	}
	require.Contains(t, got, "a@example.test")
	require.Contains(t, got, "******")
	require.Equal(t, "<non-json body omitted>", sanitizeRequestBodyForLog("password=form-secret"))
}
