package merchant

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/stretchr/testify/require"
	"net/url"
	"strings"
	"sync"
	"testing"
	checkoutapi "unibee/api/merchant/checkout"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context"
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

type checkoutScopeDriver struct{ *mysql.Driver }
type checkoutScopeConnector struct{}
type checkoutScopeNoNetwork struct{}

func (checkoutScopeConnector) Connect(context.Context) (driver.Conn, error) {
	return nil, errors.New("network disabled in checkout tests")
}
func (checkoutScopeConnector) Driver() driver.Driver { return checkoutScopeNoNetwork{} }
func (checkoutScopeNoNetwork) Open(string) (driver.Conn, error) {
	return nil, errors.New("network disabled in checkout tests")
}
func (*checkoutScopeDriver) New(core *gdb.Core, _ *gdb.ConfigNode) (gdb.DB, error) {
	return &checkoutScopeDriver{&mysql.Driver{Core: core}}, nil
}
func (*checkoutScopeDriver) Open(*gdb.ConfigNode) (*sql.DB, error) {
	return sql.OpenDB(checkoutScopeConnector{}), nil
}
func (*checkoutScopeDriver) TableFields(context.Context, string, ...string) (map[string]*gdb.TableField, error) {
	fields := map[string]*gdb.TableField{}
	for _, name := range []string{"id", "merchant_id", "is_deleted", "config_key", "config_value"} {
		fields[name] = &gdb.TableField{Name: name, Type: "varchar"}
	}
	return fields, nil
}
func (*checkoutScopeDriver) DoCommit(context.Context, gdb.DoCommitInput) (gdb.DoCommitOutput, error) {
	panic("writes disabled in checkout tests")
}
func (*checkoutScopeDriver) DoQuery(_ context.Context, _ gdb.Link, query string, args ...interface{}) (gdb.Result, error) {
	if strings.Contains(query, "`merchant_config`") {
		return nil, nil
	}
	if !strings.Contains(query, "`merchant_checkout`") || len(args) != 2 || !strings.Contains(query, "`merchant_id`") || !strings.Contains(query, "`id`") {
		return nil, errors.New("checkout query must scope merchant and id")
	}
	if fmt.Sprint(args[0]) != "1" {
		return nil, nil
	}
	id := fmt.Sprint(args[1])
	if id == "998" {
		return nil, errors.New("simulated checkout lookup failure")
	}
	deleted := 0
	switch id {
	case "10":
	case "30":
		deleted = 1
	default:
		return nil, nil
	}
	return gdb.Result{gdb.Record{"id": gvar.New(id), "merchant_id": gvar.New(1), "is_deleted": gvar.New(deleted)}}, nil
}

var checkoutScopeOnce sync.Once

func checkoutScopeDB(t *testing.T) {
	t.Helper()
	checkoutScopeOnce.Do(func() { require.NoError(t, gdb.Register("checkoutscopetest", &checkoutScopeDriver{})) })
	previous := gdb.GetConfig("default")
	gdb.SetConfigGroup("default", gdb.ConfigGroup{{Type: "checkoutscopetest", Name: "checkout_scope_test"}})
	t.Cleanup(func() { gdb.SetConfigGroup("default", previous) })
	require.Equal(t, "checkoutscopetest", g.DB().GetConfig().Type)
}

func TestSecurityBatchThreeCheckoutLinkScope(t *testing.T) {
	checkoutScopeDB(t)
	for _, tc := range []struct {
		name     string
		checkout int64
		want     string
	}{
		{"owned", 10, ""}, {"foreign", 20, "Checkout not found, please setup first"}, {"missing", 999, "Checkout not found, please setup first"}, {"lookup failure", 998, "Checkout not found, please setup first"},
		{"zero", 0, "invalid checkoutId"}, {"negative", -1, "invalid checkoutId"}, {"archived retains existing behavior", 30, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{MerchantId: 1, PreloadData: &model.PreloadData{Plans: map[uint64]*entity.Plan{31: {Id: 31, MerchantId: 1}}}})
			if tc.want != "" {
				defer func() { require.Equal(t, utility.SystemAssertPrefix+tc.want, fmt.Sprint(recover())) }()
			}
			result, err := (&ControllerCheckout{}).GetLink(ctx, &checkoutapi.GetLinkReq{CheckoutId: tc.checkout, PlanId: 31})
			require.NoError(t, err)
			require.NotNil(t, result)
			parsed, err := url.Parse(result.Link)
			require.NoError(t, err)
			require.Equal(t, fmt.Sprint(tc.checkout), parsed.Query().Get("checkoutId"))
			require.Equal(t, "31", parsed.Query().Get("planId"))
		})
	}
}

func TestSecurityBatchThreeCheckoutPreservesPlanScope(t *testing.T) {
	checkoutScopeDB(t)
	ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{MerchantId: 1, PreloadData: &model.PreloadData{Plans: map[uint64]*entity.Plan{32: {Id: 32, MerchantId: 2}}}})
	defer func() { require.Equal(t, utility.SystemAssertPrefix+"plan not found", fmt.Sprint(recover())) }()
	_, _ = (&ControllerCheckout{}).GetLink(ctx, &checkoutapi.GetLinkReq{CheckoutId: 10, PlanId: 32})
}
