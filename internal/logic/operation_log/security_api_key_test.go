package operation_log

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	entity "unibee/internal/model/entity/default"
)

func TestSecurityAPIKeyRotationLogs(t *testing.T) {
	oldKey, newKey := "old-secret-abcd", "new-secret-efgh"
	target, content := APIKeyRotationLogFields(oldKey, newKey)
	require.Equal(t, "ApiKey(****abcd)", target)
	require.Equal(t, "NewApiKey(****efgh)", content)
	for _, fields := range [][2]string{{"ApiKey(" + oldKey + ")", "NewApiKey(" + newKey + ")"}, {target, content}} {
		got := convertOperationLogToDetail(context.Background(), &entity.MerchantOperationLog{OptTarget: fields[0], OptContent: fields[1]})
		require.Equal(t, target, got.OptTarget)
		require.Equal(t, content, got.OptContent)
	}
	require.Equal(t, "ApiKey(****)", redactAPIKeyLogField("ApiKey(malformed", optTargetAPIKey))
	require.Equal(t, "ApiKey(****)", formatAPIKeyLogField(optTargetAPIKey, "abc"))
	require.Equal(t, "Member(7)", redactAPIKeyLogField("Member(7)", optTargetAPIKey))
}
