package metric

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/stretchr/testify/require"
	"unibee/internal/consts"
	_ "unibee/internal/logic/context"
	"unibee/internal/model"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

// The driver supplies fixed query rows and cannot open any network connection.
// ToSQL exercises the production hard-delete functions without executing a DELETE.
type ownershipOfflineDriver struct{ *mysql.Driver }
type ownershipRowsKey struct{}
type ownershipOfflineConnector struct{}
type ownershipNoNetworkDriver struct{}

func (ownershipOfflineConnector) Connect(context.Context) (driver.Conn, error) {
	return nil, errors.New("network disabled in ownership tests")
}
func (ownershipOfflineConnector) Driver() driver.Driver { return ownershipNoNetworkDriver{} }
func (ownershipNoNetworkDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("network disabled in ownership tests")
}
func (*ownershipOfflineDriver) New(core *gdb.Core, _ *gdb.ConfigNode) (gdb.DB, error) {
	return &ownershipOfflineDriver{Driver: &mysql.Driver{Core: core}}, nil
}
func (*ownershipOfflineDriver) Open(*gdb.ConfigNode) (*sql.DB, error) {
	return sql.OpenDB(ownershipOfflineConnector{}), nil
}
func (*ownershipOfflineDriver) TableFields(context.Context, string, ...string) (map[string]*gdb.TableField, error) {
	fields := map[string]*gdb.TableField{}
	for _, name := range []string{"id", "merchant_id", "metric_id", "plan_id", "metric_limit", "is_deleted", "type", "gmt_modify"} {
		fields[name] = &gdb.TableField{Name: name, Type: "bigint"}
	}
	return fields, nil
}
func (*ownershipOfflineDriver) DoQuery(ctx context.Context, _ gdb.Link, query string, _ ...interface{}) (gdb.Result, error) {
	fixtures, _ := ctx.Value(ownershipRowsKey{}).(map[string]gdb.Result)
	for table, rows := range fixtures {
		if strings.Contains(query, "`"+table+"`") {
			return rows, nil
		}
	}
	return nil, errors.New("unexpected query in ownership test")
}
func (*ownershipOfflineDriver) DoCommit(context.Context, gdb.DoCommitInput) (gdb.DoCommitOutput, error) {
	panic("database execution disabled in ownership tests")
}

var ownershipDriverOnce sync.Once
var ownershipDriverError error

func ownershipOfflineDB(t *testing.T) {
	t.Helper()
	ownershipDriverOnce.Do(func() { ownershipDriverError = gdb.Register("ownershipscope", &ownershipOfflineDriver{}) })
	require.NoError(t, ownershipDriverError)
	previous := gdb.GetConfig("default")
	gdb.SetConfigGroup("default", gdb.ConfigGroup{{Type: "ownershipscope", Name: "ownership_scope"}})
	t.Cleanup(func() { gdb.SetConfigGroup("default", previous) })
	require.Equal(t, "ownershipscope", g.DB().GetConfig().Type, "ownership tests must never use an application database driver")
}
func ownershipRecord(values map[string]interface{}) gdb.Record {
	row := gdb.Record{}
	for key, value := range values {
		row[key] = gvar.New(value)
	}
	return row
}
func requireMetricOwnershipPanic(t *testing.T, want string, call func()) {
	t.Helper()
	defer func() {
		value := recover()
		if value == nil || fmt.Sprint(value) != utility.SystemAssertPrefix+want {
			t.Fatalf("expected %q, got %v", want, value)
		}
	}()
	call()
}

func TestSecurityOwnershipNewMetricLimitMerchant(t *testing.T) {
	ownershipOfflineDB(t)
	for _, tc := range []struct {
		name     string
		merchant uint64
		want     string
	}{
		{"foreign metric", 2, "metric merchantId not match"},
		{"owned metric reaches existing duplicate check", 1, "metric limit already exist"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.WithValue(context.Background(), consts.ContextKey, &model.Context{
				MerchantId: 1, PreloadData: &model.PreloadData{Plans: map[uint64]*entity.Plan{31: {Id: 31, MerchantId: 1}}},
			})
			ctx = context.WithValue(ctx, ownershipRowsKey{}, map[string]gdb.Result{
				"merchant_metric":            {ownershipRecord(map[string]interface{}{"id": 21, "merchant_id": tc.merchant, "type": MetricTypeLimitMetered, "is_deleted": 0})},
				"merchant_metric_plan_limit": {ownershipRecord(map[string]interface{}{"id": 41, "merchant_id": 1, "metric_id": 21, "plan_id": 31, "metric_limit": 1, "is_deleted": 0})},
			})
			requireMetricOwnershipPanic(t, tc.want, func() {
				_, _ = NewMerchantMetricPlanLimit(ctx, &MerchantMetricPlanLimitInternalReq{MerchantId: 1, MetricId: 21, PlanId: 31, MetricLimit: 1})
			})
		})
	}
}

func TestSecurityOwnershipDeleteMetricLimitRejectsForeignMerchant(t *testing.T) {
	ownershipOfflineDB(t)
	ctx := context.WithValue(context.Background(), ownershipRowsKey{}, map[string]gdb.Result{
		"merchant_metric_plan_limit": {ownershipRecord(map[string]interface{}{"id": 41, "merchant_id": 2, "metric_id": 21, "plan_id": 31, "metric_limit": 1, "is_deleted": 0})},
	})
	requireMetricOwnershipPanic(t, "metric limit merchantId not match", func() { _ = DeleteMerchantMetricPlanLimit(ctx, 1, 41) })
}

func TestSecurityOwnershipHardDeleteSQLScopesMerchant(t *testing.T) {
	ownershipOfflineDB(t)
	for _, tc := range []struct {
		name, table string
		call        func(context.Context, uint64, uint64) error
	}{
		{"metric", "merchant_metric", HardDeleteMerchantMetric},
		{"metric plan limit", "merchant_metric_plan_limit", HardDeleteMerchantMetricPlanLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			statement, err := gdb.ToSQL(context.Background(), func(ctx context.Context) error { return tc.call(ctx, 27, 902) })
			require.NoError(t, err)
			require.Contains(t, statement, "`"+tc.table+"`")
			require.Regexp(t, regexp.MustCompile("`merchant_id`\\s*=\\s*27"), statement)
			require.Regexp(t, regexp.MustCompile("`id`\\s*=\\s*902"), statement)
			requireMetricOwnershipPanic(t, "invalid merchantId", func() { _ = tc.call(context.Background(), 0, 902) })
		})
	}
}
