package detail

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
	"strings"
	"sync"
	"testing"
	entity "unibee/internal/model/entity/default"
)

type roleScopeDriver struct{ *mysql.Driver }
type roleScopeConnector struct{}
type roleScopeNoNetwork struct{}

func (roleScopeConnector) Connect(context.Context) (driver.Conn, error) {
	return nil, errors.New("network disabled in role tests")
}
func (roleScopeConnector) Driver() driver.Driver { return roleScopeNoNetwork{} }
func (roleScopeNoNetwork) Open(string) (driver.Conn, error) {
	return nil, errors.New("network disabled in role tests")
}
func (*roleScopeDriver) New(core *gdb.Core, _ *gdb.ConfigNode) (gdb.DB, error) {
	return &roleScopeDriver{&mysql.Driver{Core: core}}, nil
}
func (*roleScopeDriver) Open(*gdb.ConfigNode) (*sql.DB, error) {
	return sql.OpenDB(roleScopeConnector{}), nil
}
func (*roleScopeDriver) TableFields(context.Context, string, ...string) (map[string]*gdb.TableField, error) {
	fields := map[string]*gdb.TableField{}
	for _, name := range []string{"id", "merchant_id", "is_deleted", "role", "permission_data"} {
		fields[name] = &gdb.TableField{Name: name, Type: "varchar"}
	}
	return fields, nil
}
func (*roleScopeDriver) DoCommit(context.Context, gdb.DoCommitInput) (gdb.DoCommitOutput, error) {
	panic("writes disabled in role tests")
}
func (*roleScopeDriver) DoQuery(_ context.Context, _ gdb.Link, query string, args ...interface{}) (gdb.Result, error) {
	if strings.Contains(query, "`merchant_member`") {
		return nil, nil
	}
	if !strings.Contains(query, "`merchant_role`") || len(args) == 0 {
		return nil, errors.New("unexpected role test query")
	}
	id := fmt.Sprint(args[0])
	if len(args) > 1 && fmt.Sprint(args[1]) == "Security Admin" {
		id = "50"
	}
	merchant, deleted := 1, 0
	switch id {
	case "10":
	case "20":
		merchant = 2
	case "30":
		deleted = 1
	case "50":
	default:
		return nil, nil
	}
	values := map[string]interface{}{"id": id, "merchant_id": merchant, "is_deleted": deleted, "role": "TestRole", "permission_data": `[{"group":"TestGroup","permissions":["read"]}]`}
	if id == "50" {
		values["role"] = "Security Admin"
	}
	row := gdb.Record{}
	for key, value := range values {
		row[key] = gvar.New(value)
	}
	return gdb.Result{row}, nil
}

var roleScopeOnce sync.Once

func roleScopeDB(t *testing.T) {
	t.Helper()
	roleScopeOnce.Do(func() { require.NoError(t, gdb.Register("rolescopetest", &roleScopeDriver{})) })
	previous := gdb.GetConfig("default")
	gdb.SetConfigGroup("default", gdb.ConfigGroup{{Type: "rolescopetest", Name: "role_scope_test"}})
	t.Cleanup(func() { gdb.SetConfigGroup("default", previous) })
	require.Equal(t, "rolescopetest", g.DB().GetConfig().Type)
}

func TestSecurityBatchRoleProjection(t *testing.T) {
	roleScopeDB(t)
	member := &entity.MerchantMember{Id: 1, MerchantId: 1, Role: "[10,20,30,40]"}
	owner, roles := ConvertMemberRole(context.Background(), member)
	require.False(t, owner)
	require.Len(t, roles, 1)
	require.Equal(t, uint64(10), roles[0].Id)
	owner, permissions, groups := ConvertMemberPermissions(context.Background(), member)
	require.False(t, owner)
	require.Len(t, permissions, 1)
	require.Len(t, groups, 1)
	owner, groups = ConvertMemberGroupPermissions(context.Background(), member)
	require.False(t, owner)
	require.Len(t, groups, 1)
	member.Role = "[20,30,40]"
	_, roles = ConvertMemberRole(context.Background(), member)
	require.Empty(t, roles)
	_, permissions, groups = ConvertMemberPermissions(context.Background(), member)
	require.Empty(t, permissions)
	require.Empty(t, groups)
	member.Role = "Owner"
	owner, _ = ConvertMemberRole(context.Background(), member)
	require.True(t, owner)
}
