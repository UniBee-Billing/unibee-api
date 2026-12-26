package oss

import (
	"bytes"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	ossservice "unibee/internal/logic/oss"
	"unibee/internal/query"
)

func FileEntry(r *ghttp.Request) {
	r.Response.Header().Set("X-Content-Type-Options", "nosniff")
	r.Response.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
	r.Response.Header().Add("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept, Authorization")
	r.Response.Header().Add("Access-Control-Allow-Methods", "GET, POST, PUT,DELETE,OPTIONS,PATCH")
	r.Response.Header().Add("Access-Control-Allow-Origin", "*")
	if r.Method == "OPTIONS" {
		return
	}
	filename := r.Get("filename").String()
	if len(filename) == 0 {
		r.Response.Writeln("filename not found")
		return
	}

	// Only public image types may be served via this unauthenticated endpoint.
	// Non-image files (e.g. xlsx/csv batch exports & imports containing PII) must
	// be downloaded through authenticated, ownership-checked endpoints instead.
	if !ossservice.IsPublicImageFileName(filename) {
		r.Response.WriteHeader(http.StatusForbidden)
		r.Response.Writeln("Permission denied")
		return
	}

	one := query.GetOssFileByFileName(r.Context(), filename)
	if one == nil {
		r.Response.Writeln("filename not found")
		return
	}
	extension := strings.ToLower(filepath.Ext(filename))
	r.Response.Header().Add("Content-Length", fmt.Sprintf("%d", len(one.Data)))
	if extension == ".svg" {
		r.Response.Header().Add("Content-type", "image/svg+xml")
	} else if extension == ".ico" {
		r.Response.Header().Add("Content-type", "image/x-icon")
	} else if extension == ".jpg" {
		r.Response.Header().Add("Content-type", "image/jpeg")
	} else {
		r.Response.Header().Add("Content-type", "image/"+strings.ReplaceAll(extension, ".", ""))
	}
	_, err := io.Copy(r.Response.ResponseWriter, bytes.NewReader(one.Data))
	if err != nil {
		g.Log().Errorf(r.Context(), "LinkEntry error:%s", err.Error())
		r.Response.WriteHeader(http.StatusBadRequest)
		r.Response.Writeln("Bad request")
	}
}
