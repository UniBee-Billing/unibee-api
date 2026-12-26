package oss

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"
	"os"
	"path"
	"strconv"
	"strings"
	"unibee/internal/cmd/config"
	dao "unibee/internal/dao/default"
	entity "unibee/internal/model/entity/default"
)

// publicImageExtensions is the whitelist of file extensions that may be served
// publicly (without authentication) via GET:/oss/file/{filename}. Every other
// file type (xlsx/csv batch exports & imports, etc.) must only be accessed
// through authenticated, ownership-checked endpoints by reading DB data directly.
var publicImageExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".svg":  true,
	".ico":  true,
	".gif":  true,
	".webp": true,
}

// IsPublicImageFileName reports whether the given filename is an image type that
// is allowed to be served publicly via /oss/file.
func IsPublicImageFileName(filename string) bool {
	return publicImageExtensions[strings.ToLower(gfile.Ext(filename))]
}

// FileNameFromUrl extracts the stored oss filename from a full /oss/file/{name}
// url, ignoring any query string.
func FileNameFromUrl(rawUrl string) string {
	u := rawUrl
	if i := strings.IndexByte(u, '?'); i >= 0 {
		u = u[:i]
	}
	return path.Base(u)
}

// GetFileDataByName reads the raw file bytes stored in the file_upload table by
// filename. It is used by authenticated/ownership-checked endpoints to serve
// non-public files directly from DB without going through the public /oss/file
// http hop.
func GetFileDataByName(ctx context.Context, filename string) ([]byte, *entity.FileUpload, error) {
	if len(filename) == 0 {
		return nil, nil, gerror.New("filename empty")
	}
	var one *entity.FileUpload
	err := dao.FileUpload.Ctx(ctx).
		Where(dao.FileUpload.Columns().FileName, filename).
		Scan(&one)
	if err != nil {
		return nil, nil, err
	}
	if one == nil {
		return nil, nil, gerror.Newf("file not found:%s", filename)
	}
	return one.Data, one, nil
}

type FileUploadInput struct {
	File       *ghttp.UploadFile
	Path       string
	Name       string
	UserId     string
	RandomName bool
}

type FileUploadOutput struct {
	Id   uint
	Name string
	Path string
	Url  string
}

func Upload(ctx context.Context, in FileUploadInput) (*FileUploadOutput, error) {
	var path string
	if len(in.Path) > 0 {
		path = in.Path
	} else {
		path = "cm"
	}

	tempFileName, err := in.File.Save(".", true)
	if err != nil {
		return nil, err
	}

	userId := in.UserId

	var fileName string
	if in.RandomName || len(in.Name) == 0 {
		fileName = strings.ToLower(strconv.FormatInt(gtime.TimestampNano(), 36) + grand.S(6))
		fileName = fileName + gfile.Ext(in.File.Filename)
	} else {
		fileName = in.Name
	}

	return UploadLocalFile(ctx, tempFileName, path, fileName, userId)
}

func UploadLocalFile(ctx context.Context, localFilePath string, uploadPath string, uploadFileName string, uploadUserId string) (*FileUploadOutput, error) {
	data, err := os.ReadFile(localFilePath)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, gerror.Newf("invalid file, size 0 or nil, localFilePath:%s", localFilePath)
	}

	toSave := entity.FileUpload{
		UserId:     uploadUserId,
		Url:        config.GetConfigInstance().Server.DomainPath + "/oss/file/" + uploadFileName,
		FileName:   uploadFileName,
		Tag:        uploadPath,
		Data:       data,
		CreateTime: gtime.Now().Timestamp(),
	}
	result, err := dao.FileUpload.Ctx(ctx).Data(toSave).OmitNil().Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()

	return &FileUploadOutput{
		Id:   uint(id),
		Name: toSave.FileName,
		Path: toSave.Tag,
		Url:  toSave.Url,
	}, nil
}
