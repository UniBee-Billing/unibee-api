package merchant

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/stretchr/testify/require"
	entity "unibee/internal/model/entity/default"
	"unibee/internal/query"
	"unibee/utility"
)

func TestInvitationPasswordAtomicMySQL(t *testing.T) {
	port := os.Getenv("UNIBEE_INVITATION_TEST_MYSQL_PORT")
	if port == "" {
		t.Skip("set UNIBEE_INVITATION_TEST_MYSQL_PORT for a disposable local MySQL")
	}
	_, err := strconv.ParseUint(port, 10, 16)
	require.NoError(t, err)
	ctx := context.Background()
	node := gdb.ConfigNode{Type: "mysql", Host: "127.0.0.1", Port: port, User: "root"}
	admin, err := gdb.New(node)
	require.NoError(t, err)
	name := fmt.Sprintf("unibee_invitation_test_%d", os.Getpid())
	_, err = admin.Exec(ctx, "CREATE DATABASE `"+name+"`")
	require.NoError(t, err)
	t.Cleanup(func() {
		_, e := admin.Exec(ctx, "DROP DATABASE `"+name+"`")
		require.NoError(t, e)
		_ = admin.Close(ctx)
	})
	previous := gdb.GetConfig("default")
	node.Name = name
	gdb.SetConfigGroup("default", gdb.ConfigGroup{node})
	t.Cleanup(func() { gdb.SetConfigGroup("default", previous) })
	db := g.DB()
	require.Equal(t, "127.0.0.1", db.GetConfig().Host)
	require.Equal(t, port, db.GetConfig().Port)
	require.Equal(t, name, db.GetConfig().Name)
	_, err = db.Exec(ctx, "CREATE TABLE merchant_member (id BIGINT UNSIGNED PRIMARY KEY,merchant_id BIGINT UNSIGNED NOT NULL,email VARCHAR(200) COLLATE utf8mb4_general_ci NOT NULL,password VARCHAR(200),totp_validator_secret VARCHAR(300) COLLATE utf8mb4_general_ci,totp_validator_type INT NOT NULL DEFAULT 0,status INT NOT NULL DEFAULT 0,is_deleted INT NOT NULL DEFAULT 0,gmt_modify TIMESTAMP NULL) ENGINE=InnoDB")
	require.NoError(t, err)
	var nextID uint64
	seed := func() *entity.MerchantMember {
		nextID++
		m := &entity.MerchantMember{Id: nextID, MerchantId: 15656, Email: fmt.Sprintf("fixture%d@example.invalid", nextID), Password: "previous-password-hash", TotpValidatorSecret: "Invite-Case-Sensitive"}
		_, e := db.Exec(ctx, "INSERT INTO merchant_member(id,merchant_id,email,password,totp_validator_secret) VALUES(?,?,?,?,?)", m.Id, m.MerchantId, m.Email, m.Password, m.TotpValidatorSecret)
		require.NoError(t, e)
		return m
	}
	row := func(m *entity.MerchantMember) gdb.Record {
		r, e := db.GetOne(ctx, "SELECT password,totp_validator_secret FROM merchant_member WHERE id=?", m.Id)
		require.NoError(t, e)
		return r
	}
	t.Run("single winner under concurrency", func(t *testing.T) {
		m := seed()
		var wg sync.WaitGroup
		var wins atomic.Int32
		winner := make(chan string, 8)
		problems := make(chan error, 8)
		start := make(chan struct{})
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				password := fmt.Sprintf("new-fixture-password-%d", i)
				ok, e := trySetInvitationPassword(ctx, m, m.TotpValidatorSecret, password)
				if e != nil {
					problems <- e
				}
				if ok {
					wins.Add(1)
					winner <- password
				}
			}(i)
		}
		close(start)
		wg.Wait()
		close(problems)
		for e := range problems {
			require.NoError(t, e)
		}
		require.EqualValues(t, 1, wins.Load())
		saved := row(m)
		require.Empty(t, saved["totp_validator_secret"].String())
		require.True(t, utility.ComparePasswords(saved["password"].String(), <-winner))
		ok, e := trySetInvitationPassword(ctx, m, m.TotpValidatorSecret, "replay-password")
		require.NoError(t, e)
		require.False(t, ok)
		require.Equal(t, saved, row(m))
	})
	t.Run("database failure keeps both fields and permits retry", func(t *testing.T) {
		m := seed()
		before := row(m)
		_, e := db.Exec(ctx, "CREATE TRIGGER reject_invitation BEFORE UPDATE ON merchant_member FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='injected fixture failure'")
		require.NoError(t, e)
		ok, e := trySetInvitationPassword(ctx, m, m.TotpValidatorSecret, "retry-password")
		require.Error(t, e)
		require.False(t, ok)
		require.Equal(t, before, row(m))
		_, e = db.Exec(ctx, "DROP TRIGGER reject_invitation")
		require.NoError(t, e)
		ok, e = trySetInvitationPassword(ctx, m, m.TotpValidatorSecret, "retry-password")
		require.NoError(t, e)
		require.True(t, ok)
		after := row(m)
		require.Empty(t, after["totp_validator_secret"].String())
		require.True(t, utility.ComparePasswords(after["password"].String(), "retry-password"))
	})
	t.Run("recheck current state instead of stale snapshot", func(t *testing.T) {
		cases := []string{"status=2", "is_deleted=1", "totp_validator_type=1", "totp_validator_secret='invite-case-sensitive'", "email='changed@example.invalid'", "merchant_id=15657"}
		for _, change := range cases {
			t.Run(change, func(t *testing.T) {
				m := seed()
				_, e := db.Exec(ctx, "UPDATE merchant_member SET "+change+" WHERE id=?", m.Id)
				require.NoError(t, e)
				before := row(m)
				ok, e := trySetInvitationPassword(ctx, m, m.TotpValidatorSecret, "must-not-write")
				require.NoError(t, e)
				require.False(t, ok)
				require.Equal(t, before, row(m))
			})
		}
	})
	t.Run("old invitation and existing password remain supported", func(t *testing.T) {
		m := seed()
		ok, e := trySetInvitationPassword(ctx, m, m.TotpValidatorSecret, "valid-new-password")
		require.NoError(t, e)
		require.True(t, ok)
		after := row(m)
		require.True(t, utility.ComparePasswords(after["password"].String(), "valid-new-password"))
		require.Empty(t, after["totp_validator_secret"].String())
		require.Equal(t, "Invite-Case-Sensitive", m.TotpValidatorSecret)
	})
	t.Run("request email case retains canonical stored identity", func(t *testing.T) {
		m := seed()
		loaded := query.GetMerchantMemberByEmail(ctx, strings.ToUpper(m.Email))
		require.NotNil(t, loaded)
		require.Equal(t, m.Email, loaded.Email)
		ok, e := trySetInvitationPassword(ctx, loaded, m.TotpValidatorSecret, "case-compatible-password")
		require.NoError(t, e)
		require.True(t, ok)
		saved := row(m)
		require.Empty(t, saved["totp_validator_secret"].String())
		require.True(t, utility.ComparePasswords(saved["password"].String(), "case-compatible-password"))
	})
	t.Run("empty credentials never consume another row", func(t *testing.T) {
		m := seed()
		before := row(m)
		for _, s := range []string{"", strings.ToLower(m.TotpValidatorSecret), "wrong"} {
			ok, e := trySetInvitationPassword(ctx, m, s, "must-not-write")
			require.NoError(t, e)
			require.False(t, ok)
		}
		require.Equal(t, before, row(m))
	})
}
