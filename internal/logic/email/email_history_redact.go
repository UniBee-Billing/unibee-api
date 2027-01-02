package email

import (
	"strings"

	"unibee/utility"
)

const historyCodeMask = "******"

func storesVerificationCode(templateName string) bool {
	return templateName == TemplateMerchantOTPLogin ||
		templateName == TemplateUserOTPLogin ||
		templateName == TemplateUserRegistrationCodeVerify
}

func verificationCodeFromVars(vars map[string]interface{}) string {
	if vars == nil {
		return ""
	}
	code, _ := vars["Code"].(string)
	return code
}

func redactHistoryForSave(templateName, title, content string, vars map[string]interface{}) (string, string) {
	if !storesVerificationCode(templateName) {
		return title, content
	}
	code := verificationCodeFromVars(vars)
	if code == "" || code == historyCodeMask {
		return title, content
	}
	return strings.ReplaceAll(title, code, historyCodeMask), strings.ReplaceAll(content, code, historyCodeMask)
}

func historyTitleAndContent(req *SendgridEmailReq) (string, string) {
	title := req.Subject
	content := req.Content
	if len(req.GatewayTemplateId) > 0 {
		if req.VariableMap != nil {
			req.VariableMap["TemplateId"] = req.GatewayTemplateId
		}
		content = utility.MarshalToJsonString(req.VariableMap)
	}
	return redactHistoryForSave(req.TemplateName, title, content, req.VariableMap)
}
