package api

import (
	"errors"
	"os"
	"strings"
)

// Fiat quotes use credentials for the Changelly fiat API, separate from payment gateway credentials.
func changellyFiatCredentials() (apiKey, privateKey string, err error) {
	apiKey = strings.TrimSpace(os.Getenv("CHANGELLY_FIAT_API_KEY"))
	privateKey = strings.TrimSpace(os.Getenv("CHANGELLY_FIAT_PRIVATE_KEY"))
	if apiKey == "" || privateKey == "" {
		return "", "", errors.New("Changelly fiat credentials are not configured")
	}
	return apiKey, privateKey, nil
}
