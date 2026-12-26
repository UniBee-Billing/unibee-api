package user

import (
	"context"
	"encoding/json"
	"unibee/api/bean"
	"unibee/api/user/auth"
	_interface "unibee/internal/interface/context"
	"unibee/internal/logic/otp"
	auth2 "unibee/internal/logic/user"
	"unibee/internal/query"
	"unibee/utility"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerAuth) RegisterVerify(ctx context.Context, req *auth.RegisterVerifyReq) (res *auth.RegisterVerifyRes, err error) {
	otp.VerifyAndConsumeOrAssert(
		ctx,
		otp.Key(otp.FlowUserRegister, _interface.GetMerchantId(ctx), req.Email),
		req.VerificationCode,
	)

	userStr, err := g.Redis().Get(ctx, otp.RegistrationKey(_interface.GetMerchantId(ctx), req.Email))
	utility.AssertError(err, "Server Error")
	utility.Assert(userStr != nil, "Invalid Code")
	var newReq *auth2.NewUserInternalReq
	err = json.Unmarshal([]byte(userStr.String()), &newReq)
	newReq.MerchantId = _interface.GetMerchantId(ctx)

	user, err := auth2.CreateUser(ctx, newReq)
	newOne := query.GetUserAccountById(ctx, user.Id)
	utility.Assert(newOne != nil, "Server Error")
	return &auth.RegisterVerifyRes{User: bean.SimplifyUserAccountWithContext(ctx, newOne)}, nil
}
