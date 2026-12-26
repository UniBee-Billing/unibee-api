package api

import (
	"github.com/stretchr/testify/require"
	"testing"
	entity "unibee/internal/model/entity/default"
)

func TestSecurityProviderOrderMustMatchLocalPayment(t *testing.T) {
	payment := &entity.Payment{PaymentId: "local-payment"}
	for _, check := range []func(*entity.Payment, string) error{payssionDetailOrderIDMatches, changellyDetailOrderIDMatches} {
		require.NoError(t, check(payment, "local-payment"))
		require.Error(t, check(payment, "other-payment"))
		require.Error(t, check(payment, ""))
		require.Error(t, check(nil, "local-payment"))
	}
}
