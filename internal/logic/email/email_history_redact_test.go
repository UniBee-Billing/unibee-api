package email

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRedactHistoryForSaveHidesOTPAndPasswordCodes(t *testing.T) {
	vars := map[string]interface{}{"Code": "AB23CD", "UserName": "Ann"}
	title, content := redactHistoryForSave(TemplateUserOTPLogin, "Login AB23CD", "Your One-Time Code: <strong>AB23CD</strong>", vars)
	require.Equal(t, "Login ******", title)
	require.Equal(t, "Your One-Time Code: <strong>******</strong>", content)
	require.Equal(t, "AB23CD", vars["Code"])

	_, content = redactHistoryForSave(TemplateMerchantOTPLogin, "OTP", `{"Code":"AB23CD"}`, vars)
	require.Equal(t, `{"Code":"******"}`, content)

	title, content = redactHistoryForSave("InvoiceAutomaticPaid", "Invoice", "Code AB23CD", vars)
	require.Equal(t, "Invoice", title)
	require.Equal(t, "Code AB23CD", content)
}

func TestRedactHistoryForSaveHidesUserRegistrationCode(t *testing.T) {
	vars := map[string]interface{}{"Code": "AB23CD", "CodeExpireMinute": "3"}
	title, content := redactHistoryForSave(TemplateUserRegistrationCodeVerify,
		"Verify AB23CD", "Your registration code: <strong>AB23CD</strong> (expires in 3 min)", vars)
	require.Equal(t, "Verify ******", title)
	require.Equal(t, "Your registration code: <strong>******</strong> (expires in 3 min)", content)
	require.Equal(t, "AB23CD", vars["Code"])

	_, content = redactHistoryForSave(TemplateUserRegistrationCodeVerify,
		"Verify", `{"Code":"AB23CD","CodeExpireMinute":"3"}`, vars)
	require.Equal(t, `{"Code":"******","CodeExpireMinute":"3"}`, content)
}
