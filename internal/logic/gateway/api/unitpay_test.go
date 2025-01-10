package api

import (
	"context"
	"testing"
)

func TestForGetUnitPay(t *testing.T) {
	unitpay := &UnitPay{}
	_, _, _ = unitpay.GatewayTest(context.Background(), "423641", "***REMOVED***")

}
