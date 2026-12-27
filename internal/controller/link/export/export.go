package export

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"net/http"
	dao "unibee/internal/dao/default"
	"unibee/internal/logic/jwt"
	ossservice "unibee/internal/logic/oss"
	entity "unibee/internal/model/entity/default"
	"unibee/internal/query"
)

func LinkExportEntry(r *ghttp.Request) {
	g.Log().Infof(r.Context(), "LinkExportEntry:%v", r.Method)
	r.Response.Header().Add("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept, Authorization")
	r.Response.Header().Add("Access-Control-Allow-Methods", "GET, POST, PUT,DELETE,OPTIONS,PATCH")
	r.Response.Header().Add("Access-Control-Allow-Origin", "*")
	if r.Method == "OPTIONS" {
		return
	}
	tokenString := r.Header.Get("Authorization")
	if len(tokenString) == 0 || !jwt.IsPortalToken(tokenString) {
		r.Response.Writeln("Permission Deny, Invalid Token")
		return
	}
	if !jwt.IsAuthTokenAvailable(r.Context(), tokenString) {
		r.Response.Writeln("Permission Deny, Token Expired")
		return
	}
	token := jwt.ParsePortalToken(tokenString)
	if token.TokenType != jwt.TOKENTYPEMERCHANTMember {
		r.Response.Writeln("Permission Deny")
		return
	}
	merchantAccount := query.GetMerchantMemberById(r.Context(), token.Id)
	if isMerchantMemberSuspended(merchantAccount) {
		r.Response.Writeln("Your account has been suspended. Please contact billing admin for further assistance.")
		return
	}

	taskId := r.Get("taskId").Int64()
	if taskId <= 0 {
		r.Response.Writeln("TaskId not found")
		return
	}

	var one *entity.MerchantBatchTask
	err := dao.MerchantBatchTask.Ctx(r.Context()).
		Where(dao.MerchantBatchTask.Columns().Id, taskId).
		Scan(&one)
	if err != nil {
		one = nil
	}
	if one == nil {
		r.Response.Writeln("Task not found")
		return
	}
	if merchantAccount == nil || !taskBelongsToMerchantMember(one, merchantAccount.MerchantId, merchantAccount.Id) {
		r.Response.Writeln("Not Your Task")
		return
	}
	if len(one.DownloadUrl) == 0 || one.Status != 2 {
		g.Log().Errorf(r.Context(), "LinkEntry task not success")
		r.Response.WriteHeader(http.StatusBadRequest)
		r.Response.Writeln("Bad request")
		return
	}

	fileName := ossservice.FileNameFromUrl(one.DownloadUrl)
	data, _, derr := ossservice.GetFileDataByName(r.Context(), fileName)
	if derr != nil || len(data) == 0 {
		g.Log().Errorf(r.Context(), "LinkEntry read export file error:%v", derr)
		r.Response.WriteHeader(http.StatusBadRequest)
		r.Response.Writeln("Bad request")
		return
	}

	r.Response.Header().Add("Content-type", "application/octet-stream")
	r.Response.Header().Add("content-disposition", "attachment; filename=\""+fileName+"\"")
	r.Response.Write(data)
}
