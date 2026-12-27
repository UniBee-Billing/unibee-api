package merchant

import (
	"fmt"
	"unibee/internal/cmd/config"
	"unibee/utility"
)

func GenerateMerchantAPIKey() string {
	if config.GetConfigInstance().IsProd() {
		return fmt.Sprintf("ub_%s", utility.GenerateSecureRandomAlphanumeric(32))
	} else {
		return fmt.Sprintf("ub_test_%s", utility.GenerateSecureRandomAlphanumeric(32))
	}
}

func GenerateMerchantWebHookSecret() string {
	if config.GetConfigInstance().IsProd() {
		return fmt.Sprintf("ubwk_%s", utility.GenerateSecureRandomAlphanumeric(32))
	} else {
		return fmt.Sprintf("ubwk_test_%s", utility.GenerateSecureRandomAlphanumeric(32))
	}
}
