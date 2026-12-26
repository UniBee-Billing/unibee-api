package totp

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"unibee/internal/cmd/config"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

const (
	merchantTotpFailureLimit = 10
	merchantTotpWindow       = 10 * time.Minute
	merchantTotpCooldown     = 15 * time.Minute
)

const (
	totpLimitAllowed = iota
	totpLimitBlocked
	totpLimitStarted
)

// The list is bounded by the failure limit. Redis time keeps the sliding
// window consistent across API replicas, and only the caller that creates the
// cooldown gets to write the security alert.
const merchantTotpLimitScript = `
if redis.call("EXISTS", KEYS[2]) == 1 then
    return 1
end
if ARGV[1] == "0" then
    return 0
end

local clock = redis.call("TIME")
local now = tonumber(clock[1]) * 1000 + math.floor(tonumber(clock[2]) / 1000)
local cutoff = now - tonumber(ARGV[2])
local oldest = redis.call("LINDEX", KEYS[1], 0)
while oldest and tonumber(oldest) <= cutoff do
    redis.call("LPOP", KEYS[1])
    oldest = redis.call("LINDEX", KEYS[1], 0)
end

if redis.call("RPUSH", KEYS[1], now) >= tonumber(ARGV[3]) then
    redis.call("SET", KEYS[2], "1", "PX", ARGV[4])
    redis.call("DEL", KEYS[1])
    return 2
end
redis.call("PEXPIRE", KEYS[1], ARGV[2])
return 0
`

func enforceMerchantMemberTotpLimit(ctx context.Context, member *entity.MerchantMember, failed bool) {
	recordFailure := 0
	if failed {
		recordFailure = 1
	}
	key := fmt.Sprintf("Merchant#TOTP#RateLimit#{%s:%d:%d}", config.GetConfigInstance().Env, member.MerchantId, member.Id)
	result, err := g.Redis().Do(ctx, "EVAL", merchantTotpLimitScript, 2, key+":failures", key+":cooldown",
		recordFailure, merchantTotpWindow.Milliseconds(), merchantTotpFailureLimit, merchantTotpCooldown.Milliseconds())
	if err != nil || result == nil || result.IsNil() || !result.IsInt() {
		g.Log().Errorf(ctx, "2FA rate limit unavailable for merchant %d member %d: %v", member.MerchantId, member.Id, err)
		utility.Assert(false, "Unable to verify 2FA, please try again later")
	}

	switch result.Int() {
	case totpLimitAllowed:
		return
	case totpLimitStarted:
		g.Log().Warningf(ctx, "2FA verification cooldown started for member %d", member.Id)
	case totpLimitBlocked:
		// Attempts during the cooldown do not extend it or create audit rows.
	default:
		g.Log().Errorf(ctx, "Unexpected 2FA rate limit response for merchant %d member %d: %d", member.MerchantId, member.Id, result.Int())
		utility.Assert(false, "Unable to verify 2FA, please try again later")
	}
	utility.Assert(false, "Too many 2FA attempts, please try again later")
}
