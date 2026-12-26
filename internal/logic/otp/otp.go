package otp

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"unibee/utility"
)

const (
	CodeTTLSeconds       int64 = 3 * 60
	MaxVerificationTries       = 5
	AttemptWindowMillis  int64 = 10 * 60 * 1000
)

type Flow string

const (
	FlowUserLogin              Flow = "user-login"
	FlowUserPasswordForget     Flow = "user-password-forget"
	FlowUserRegister           Flow = "user-register"
	FlowMerchantLogin          Flow = "merchant-login"
	FlowMerchantPasswordForget Flow = "merchant-password-forget"
	FlowMerchantRegister       Flow = "merchant-register"
)

type VerifyStatus int

const (
	VerifyStatusMismatch VerifyStatus = iota
	VerifyStatusVerified
	VerifyStatusExpired
	VerifyStatusTooManyAttempts
)

// verifyAndConsumeScript limits guesses and consumes a correct code atomically.
// This prevents concurrent requests from replaying the same OTP.
const verifyAndConsumeScript = `
local attempts = redis.call("INCR", KEYS[2])
if attempts == 1 then
    redis.call("PEXPIRE", KEYS[2], ARGV[3])
end
if attempts > tonumber(ARGV[2]) then
    return -2
end

local code = redis.call("GET", KEYS[1])
if not code then
    return -1
end
-- Reject stored codes that do not have an expiry.
if redis.call("PTTL", KEYS[1]) < 0 then
    redis.call("DEL", KEYS[1])
    return -1
end
if code ~= ARGV[1] then
    return 0
end

redis.call("DEL", KEYS[1])
redis.call("DEL", KEYS[2])
return 1
`

// Key intentionally preserves the legacy Redis key names so OTPs issued before
// a rolling deployment remain valid on both old and new application instances.
func Key(flow Flow, merchantID uint64, email string) string {
	_ = merchantID
	switch flow {
	case FlowUserLogin:
		return email + "-Verify"
	case FlowUserPasswordForget:
		return email + "-PasswordForgetOtp-Verify"
	case FlowUserRegister:
		return "CacheKeyUserRegisterPrefix-" + email + "-verify"
	case FlowMerchantLogin:
		return email + "-MerchantAuth-Verify"
	case FlowMerchantPasswordForget:
		return email + "-MerchantAuth-PasswordForgetOtp-Verify"
	case FlowMerchantRegister:
		return "CacheKeyMerchantRegisterPrefix-" + email + "-verify"
	default:
		panic(fmt.Sprintf("unsupported OTP flow: %s", flow))
	}
}

// RegistrationKey returns the storage key for a pending registration profile.
func RegistrationKey(merchantID uint64, email string) string {
	return "CacheKeyUserRegisterPrefix-" + email
}

func Store(ctx context.Context, key, code string) error {
	return StoreWithTTL(ctx, key, code, CodeTTLSeconds)
}

func StoreWithTTL(ctx context.Context, key, code string, ttlSeconds int64) error {
	return g.Redis().SetEX(ctx, key, code, ttlSeconds)
}

func VerifyAndConsume(ctx context.Context, key, submittedCode string) (VerifyStatus, error) {
	result, err := g.Redis().Do(
		ctx,
		"EVAL",
		verifyAndConsumeScript,
		"2",
		key,
		key+":attempts",
		submittedCode,
		MaxVerificationTries,
		AttemptWindowMillis,
	)
	if err != nil {
		return VerifyStatusMismatch, err
	}
	if result == nil || result.IsNil() || !result.IsInt() {
		return VerifyStatusMismatch, fmt.Errorf("unexpected OTP verification result")
	}

	switch result.Int() {
	case 1:
		return VerifyStatusVerified, nil
	case 0:
		return VerifyStatusMismatch, nil
	case -1:
		return VerifyStatusExpired, nil
	case -2:
		return VerifyStatusTooManyAttempts, nil
	default:
		return VerifyStatusMismatch, fmt.Errorf("unknown OTP verification result: %d", result.Int())
	}
}

func VerifyAndConsumeOrAssert(ctx context.Context, key, submittedCode string) {
	status, err := VerifyAndConsume(ctx, key, submittedCode)
	utility.AssertError(err, "Server Error")

	switch status {
	case VerifyStatusVerified:
		return
	case VerifyStatusExpired:
		utility.Assert(false, "code expired")
	case VerifyStatusTooManyAttempts:
		utility.Assert(false, "Too many verification attempts, please request a new code later")
	default:
		utility.Assert(false, "code not match")
	}
}
