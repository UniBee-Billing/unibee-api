package middleware

import (
	"fmt"
	"unibee/internal/model"
	"unibee/utility"
)

func sanitizeRequestBodyForLog(body string) string { return utility.SanitizeJSONForLog(body) }

func requestLogTokenSummary(token *model.TokenClaims) string {
	if token == nil {
		return "none"
	}
	return fmt.Sprintf("type=%s merchantId=%d id=%d", token.TokenType, token.MerchantId, token.Id)
}
