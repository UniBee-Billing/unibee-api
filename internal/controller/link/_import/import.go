package _import

import (
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/xuri/excelize/v2"
	"net/http"
	"reflect"
	"strings"
	"unibee/internal/logic/batch"
	"unibee/utility"
)

func LinkImportTemplateEntry(r *ghttp.Request) {
	g.Log().Infof(r.Context(), "LinkImportTemplateEntry:%v", r.Method)
	r.Response.Header().Add("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept, Authorization")
	r.Response.Header().Add("Access-Control-Allow-Methods", "GET, POST, PUT,DELETE,OPTIONS,PATCH")
	r.Response.Header().Add("Access-Control-Allow-Origin", "*")
	if r.Method == "OPTIONS" {
		return
	}

	task := r.Get("task").String()
	if len(task) <= 0 {
		r.Response.Writeln("Task invalid")
		return
	}

	taskImpl := batch.GetImportTaskImpl(utility.Case2Camel(task))
	if taskImpl == nil {
		r.Response.Writeln("Task not found")
		return
	}
	file := excelize.NewFile()
	err := file.SetSheetName("Sheet1", batch.GeneralExportImportSheetName)
	if err != nil {
		g.Log().Errorf(r.Context(), err.Error())
		r.Response.WriteHeader(http.StatusBadRequest)
		r.Response.Writeln("Bad request")
		return
	}
	//Create Stream Writer
	writer, err := file.NewStreamWriter(batch.GeneralExportImportSheetName)
	//Update Width Height
	err = writer.SetColWidth(1, 15, 12)
	if err != nil {
		g.Log().Errorf(r.Context(), err.Error())
		r.Response.WriteHeader(http.StatusBadRequest)
		r.Response.Writeln("Bad request")
		return
	}
	//Set Header
	headerStyleID, err := file.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		g.Log().Errorf(r.Context(), err.Error())
		r.Response.WriteHeader(http.StatusBadRequest)
		r.Response.Writeln("Bad request")
		return
	}
	err = writer.SetRow("A1", batch.RefactorHeaders(taskImpl.TemplateHeader(), nil, true), excelize.RowOpts{StyleID: headerStyleID})
	if err != nil {
		g.Log().Errorf(r.Context(), err.Error())
		r.Response.WriteHeader(http.StatusBadRequest)
		r.Response.Writeln("Bad request")
		return
	}
	cell, _ := excelize.CoordinatesToCellName(1, 2)
	_ = writer.SetRow(cell, batch.RefactorData(taskImpl.TemplateHeader(), "", nil))

	err = writer.Flush()
	if err != nil {
		g.Log().Errorf(r.Context(), err.Error())
		r.Response.WriteHeader(http.StatusBadRequest)
		r.Response.Writeln("Bad request")
		return
	}
	fileName := importTemplateFileName(task)

	// addComments
	for _, comment := range refactorHeaderComments(taskImpl.TemplateHeader(), nil) {
		err = file.AddComment(batch.GeneralExportImportSheetName, comment)
	}

	buffer, err := file.WriteToBuffer()
	if err != nil {
		g.Log().Errorf(r.Context(), err.Error())
		r.Response.WriteHeader(http.StatusBadRequest)
		r.Response.Writeln("Bad request")
		return
	}

	if len(fileName) == 0 {
		g.Log().Errorf(r.Context(), "LinkEntry pdfFile download or generate error")
		r.Response.WriteHeader(http.StatusBadRequest)
		r.Response.Writeln("Bad request")
		return
	}

	r.Response.Header().Add("Content-type", "application/octet-stream")
	r.Response.Header().Add("content-disposition", "attachment; filename=\""+fileName+"\"")
	if _, err = r.Response.ResponseWriter.Write(buffer.Bytes()); err != nil {
		g.Log().Errorf(r.Context(), "LinkEntry error:%s", err.Error())
		r.Response.WriteHeader(http.StatusBadRequest)
		r.Response.Writeln("Bad request")
	}
}

func importTemplateFileName(task string) string {
	var builder strings.Builder
	for _, r := range task {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			builder.WriteRune(r)
			continue
		}
		if builder.Len() > 0 && builder.String()[builder.Len()-1] != '_' {
			builder.WriteByte('_')
		}
	}
	name := strings.Trim(builder.String(), "_-")
	if len(name) == 0 {
		name = "template"
	}
	return fmt.Sprintf("ImportTemplate_%s.xlsx", name)
}

func refactorHeaderComments(obj interface{}, skipColumnIndexes []int) []excelize.Comment {
	out := make([]excelize.Comment, 0)
	if obj == nil {
		return out
	}

	v := reflect.ValueOf(obj)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	utility.Assert(v.Kind() == reflect.Struct, fmt.Sprintf("ReflectTemplateStructToMap only accepts struct or struct pointer; got %T", v))

	t := v.Type()
	// range properties
	// get Tag named "json" as key
	for i := 0; i < v.NumField(); i++ {
		if utility.IsIntInArray(skipColumnIndexes, i) {
			continue
		}
		fi := t.Field(i)
		if comment := fi.Tag.Get("comment"); comment != "" {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			out = append(out, excelize.Comment{
				Cell:   cell,
				Author: "UniBee",
				Paragraph: []excelize.RichTextRun{
					{Text: comment, Font: &excelize.Font{Bold: true}},
				},
			})
		}
	}

	return out
}
