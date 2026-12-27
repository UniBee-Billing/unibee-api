package utility

import (
	cryptorand "crypto/rand"
	"encoding/base64"
	"fmt"
	"github.com/gogf/gf/v2/os/gtime"
	"math/rand"
	"runtime"
	"time"
)

func GetLineSeparator() string {
	switch runtime.GOOS {
	case "windows":
		return "\r\n"
	default:
		return "\n"
	}
}

func CurrentTimeMillis() (s int64) {
	return time.Now().UnixNano() / int64(time.Millisecond)
}

func GenerateRandomAlphanumeric(length int) string {
	//rand.Seed(time.Now().UnixNano())
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[rand.Intn(len(charset))]
	}
	return string(result)
}

func JodaTimePrefix() (prefix string) {
	return time.Now().Format("20060102")
}

func CreateHistoryEventId() string {
	return fmt.Sprintf("hisev%s%s", JodaTimePrefix(), GenerateRandomAlphanumeric(15))
}

func CreateEventId() string {
	return fmt.Sprintf("ev%s%s", JodaTimePrefix(), GenerateRandomAlphanumeric(15))
}

func CreateSessionId(userId string) string {
	return fmt.Sprintf("us%s%s%s", userId, JodaTimePrefix(), GenerateRandomAlphanumeric(15))
}

func CreateRequestId() string {
	return fmt.Sprintf("req%s%s", JodaTimePrefix(), GenerateRandomAlphanumeric(15))
}

func CreateCreditRechargeId() string {
	//return fmt.Sprintf("iv%s%s", JodaTimePrefix(), GenerateRandomAlphanumeric(15))
	return fmt.Sprintf("crrecharge%d%03v", gtime.Now().Timestamp(), rand.New(rand.NewSource(time.Now().UnixNano())).Int31n(1000))
}

func CreateCreditPaymentId() string {
	//return fmt.Sprintf("iv%s%s", JodaTimePrefix(), GenerateRandomAlphanumeric(15))
	return fmt.Sprintf("crpayment%d%03v", gtime.Now().Timestamp(), rand.New(rand.NewSource(time.Now().UnixNano())).Int31n(1000))
}

func CreateCreditRefundId() string {
	//return fmt.Sprintf("iv%s%s", JodaTimePrefix(), GenerateRandomAlphanumeric(15))
	return fmt.Sprintf("crrefund%d%03v", gtime.Now().Timestamp(), rand.New(rand.NewSource(time.Now().UnixNano())).Int31n(1000))
}

func CreateSubscriptionId() string {
	return fmt.Sprintf("sub%s%s", JodaTimePrefix(), GenerateRandomAlphanumeric(15))
}

func CreateInvoiceId() string {
	//return fmt.Sprintf("iv%s%s", JodaTimePrefix(), GenerateRandomAlphanumeric(15))
	return fmt.Sprintf("8%d%03v", gtime.Now().Timestamp(), rand.New(rand.NewSource(time.Now().UnixNano())).Int31n(1000))
}

func CreateInvoiceSt() string {
	return fmt.Sprintf("iv%s%s", JodaTimePrefix(), GenerateSecureRandomAlphanumeric(30))
}

func CreatePendingUpdateId() string {
	return fmt.Sprintf("subup%s%s", JodaTimePrefix(), GenerateRandomAlphanumeric(15))
}

func CreatePaymentId() string {
	return fmt.Sprintf("pay%s%s", JodaTimePrefix(), GenerateRandomAlphanumeric(15))
}

func CreateRefundId() string {
	return fmt.Sprintf("ref%s%s", JodaTimePrefix(), GenerateRandomAlphanumeric(15))
}

const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func GenerateRandomCode(length int) string {
	b := make([]byte, length)
	if _, err := cryptorand.Read(b); err != nil {
		panic(fmt.Errorf("generate secure random code: %w", err))
	}
	for i := range b {
		b[i] = charset[int(b[i])&(len(charset)-1)]
	}
	return string(b)
}

func GenerateRandomNumber(length int) string {
	return fmt.Sprintf("%06v", rand.New(rand.NewSource(time.Now().UnixNano())).Int31n(1000000))
}

func GenerateRandomOpenApiKey(length int) (string, error) {
	// Create a byte slice to hold the random bytes
	key := make([]byte, length)

	// Read random bytes from crypto/rand into the byte slice
	_, err := cryptorand.Read(key)
	if err != nil {
		return "", err
	}

	// Encode the random bytes to base64 to get a string representation
	encodedKey := base64.URLEncoding.EncodeToString(key)

	// Truncate the encoded string to the desired length
	// (base64 encoding increases the length by approximately 33%)
	return encodedKey[:length], nil
}

func Base64EncodeToString(source string) string {
	if source == "" {
		return ""
	}
	return base64.StdEncoding.EncodeToString([]byte(source))
}
