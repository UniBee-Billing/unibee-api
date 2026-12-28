package merchant

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	dao "unibee/internal/dao/default"
	entity "unibee/internal/model/entity/default"
	"unibee/utility"
)

// trySetInvitationPassword writes the password and consumes its invitation in one update.
func trySetInvitationPassword(ctx context.Context, member *entity.MerchantMember, setupToken, newPassword string) (bool, error) {
	if member == nil || len(setupToken) == 0 {
		return false, nil
	}
	columns := dao.MerchantMember.Columns()
	result, err := dao.MerchantMember.Ctx(ctx).
		Where(columns.Id, member.Id).
		Where(columns.MerchantId, member.MerchantId).
		Where("BINARY `email` = ?", member.Email).
		Where("BINARY `totp_validator_secret` = ?", setupToken).
		Where(columns.IsDeleted, 0).
		WhereNot(columns.Status, 2).
		Where(columns.TotpValidatorType, 0).
		Data(g.Map{
			columns.Password:            utility.PasswordEncrypt(newPassword),
			columns.TotpValidatorSecret: "",
			columns.GmtModify:           gtime.Now(),
		}).Update()
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	return affected == 1, err
}
