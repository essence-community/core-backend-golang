package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"share"
	"share/plugin"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	zap.ReplaceGlobals(zap.NewNop())
	os.Exit(m.Run())
}

func TestGridColumns(t *testing.T) {
	pl, err := NewPlugin("grid_to_excel", share.NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	ctx := plugin.NewContext()
	ctx.Params["jsonbc"] = `{"columns":[{"column":"a","cv_displayed":"A"}]}`
	in := share.NewResult()
	go func() {
		in.Result <- map[string]any{"a": "v"}
		close(in.Result)
	}()
	out, err := pl.AfterQueryExecutePerform(&ctx, in)
	if err != nil || out == nil {
		t.Fatal(err)
	}
	row := (<-out.Result).(map[string]any)
	name := row["filename"].(string)
	if name != "export_excel.xlsx" {
		t.Fatalf("name %s", name)
	}
	book, err := excelize.OpenReader(bytes.NewReader(row["filedata"].([]byte)))
	if err != nil {
		t.Fatal(err)
	}
	h, _ := book.GetCellValue("Export", "A1")
	v, _ := book.GetCellValue("Export", "A2")
	if h != "A" || v != "v" {
		t.Fatalf("sheet %q %q", h, v)
	}
	props, err := book.GetDocProps()
	if err != nil || props.Title != "Export xlsx" || props.Creator != "essence" || props.Created == "" {
		t.Fatalf("props %+v %v", props, err)
	}
	if !strings.Contains(sheetXML(t, row["filedata"].([]byte)), `autoFilter ref="$A$1:$A$1"`) {
		t.Fatal("no autofilter")
	}
	assertBorder(t, book, "Export", "A1")
}

func TestGridNoJSON(t *testing.T) {
	pl, _ := NewPlugin("grid_to_excel", share.NewConfig())
	ctx := plugin.NewContext()
	in := share.NewResultWithCode(share.Success)
	in.Result = make(chan any, 1)
	in.Result <- map[string]any{"a": 1}
	out, err := pl.AfterQueryExecutePerform(&ctx, in)
	if err != nil || out != nil {
		t.Fatalf("out %v err %v", out, err)
	}
	select {
	case in.Result <- map[string]any{}:
		t.Fatal("channel read")
	default:
	}
}

func TestGridFormats(t *testing.T) {
	pl, err := NewPlugin("grid_to_excel", share.NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	ctx := plugin.NewContext()
	ctx.Params["jsonbc"] = `{"columns":[
		{"column":"d","cv_displayed":"D","datatype":"date","format":"3"},
		{"column":"i","cv_displayed":"I","datatype":"integer","currencysign":" р"},
		{"column":"n","cv_displayed":"N","datatype":"numeric","decimalprecision":2},
		{"column":"b","cv_displayed":"B","datatype":"checkbox"},
		{"column":"e","cv_displayed":"E","datatype":"date"}
	]}`
	in := share.NewResult()
	go func() {
		in.Result <- map[string]any{"d": "2020-01-02", "i": "10", "n": 1.25, "b": "yes", "e": ""}
		close(in.Result)
	}()
	out, err := pl.AfterQueryExecutePerform(&ctx, in)
	if err != nil || out == nil {
		t.Fatal(err)
	}
	row := (<-out.Result).(map[string]any)
	book, err := excelize.OpenReader(bytes.NewReader(row["filedata"].([]byte)))
	if err != nil {
		t.Fatal(err)
	}
	assertFmt := func(cell, want string) {
		t.Helper()
		id, err := book.GetCellStyle("Export", cell)
		if err != nil {
			t.Fatal(err)
		}
		style, err := book.GetStyle(id)
		if err != nil || style.CustomNumFmt == nil || *style.CustomNumFmt != want {
			got := ""
			if style != nil && style.CustomNumFmt != nil {
				got = *style.CustomNumFmt
			}
			t.Fatalf("%s format %q want %q", cell, got, want)
		}
	}
	d, _ := book.GetCellValue("Export", "A2")
	if d != "02.01.2020" {
		t.Fatalf("date %q", d)
	}
	assertFmt("A2", `dd\.mm\.yyyy`)
	i, _ := book.GetCellValue("Export", "B2")
	if i != "10 р" {
		t.Fatalf("int %q", i)
	}
	n, _ := book.GetCellValue("Export", "C2")
	if n != "1.25" {
		t.Fatalf("num %q", n)
	}
	assertFmt("C2", "0.0#")
	b, _ := book.GetCellValue("Export", "D2")
	if b != "TRUE" {
		t.Fatalf("bool %q", b)
	}
	e, _ := book.GetCellValue("Export", "E2")
	if e != "" {
		t.Fatalf("empty %q", e)
	}
}

func TestGridMeta(t *testing.T) {
	pl, err := NewPlugin("grid_to_excel", share.NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	ctx := plugin.NewContext()
	sess := share.NewSession()
	sess.Data["cv_surname"] = "Иванов"
	sess.Data["cv_name"] = "Иван"
	sess.Data["cv_patronymic"] = "Иванович"
	sess.Data["cv_email"] = "a@b.c"
	ctx.Session = &sess
	ctx.Params["jsonbc"] = `{"cv_displayed":"Отчёт","columns":[{"column":"a","cv_displayed":"A"},{"column":"b","cv_displayed":"B"}]}`
	in := share.NewResult()
	go func() {
		in.Result <- map[string]any{"a": "v"}
		close(in.Result)
	}()
	out, err := pl.AfterQueryExecutePerform(&ctx, in)
	if err != nil || out == nil {
		t.Fatal(err)
	}
	row := (<-out.Result).(map[string]any)
	book, err := excelize.OpenReader(bytes.NewReader(row["filedata"].([]byte)))
	if err != nil {
		t.Fatal(err)
	}
	if sheets := book.GetSheetList(); len(sheets) != 1 || sheets[0] != "Отчёт" {
		t.Fatalf("sheets %v", sheets)
	}
	props, err := book.GetDocProps()
	if err != nil || props.Title != "Отчёт" || props.Creator != "Иванов Иван Иванович (a@b.c)" {
		t.Fatalf("props %+v %v", props, err)
	}
	width, err := book.GetColWidth("Отчёт", "A")
	if err != nil || width != 30 {
		t.Fatalf("width %v %v", width, err)
	}
	if !strings.Contains(sheetXML(t, row["filedata"].([]byte)), `autoFilter ref="$A$1:$B$1"`) {
		t.Fatal("no autofilter")
	}
	assertBorder(t, book, "Отчёт", "A1")
	assertBorder(t, book, "Отчёт", "B2")
}

func assertBorder(t *testing.T, book *excelize.File, sheet, cell string) {
	t.Helper()
	id, err := book.GetCellStyle(sheet, cell)
	if err != nil {
		t.Fatal(err)
	}
	style, err := book.GetStyle(id)
	if err != nil || style == nil || len(style.Border) != 4 {
		t.Fatalf("%s border %v", cell, style)
	}
	for _, b := range style.Border {
		if b.Style != 1 || !strings.Contains(b.Color, "000000") {
			t.Fatalf("%s border %+v", cell, b)
		}
	}
}

func sheetXML(t *testing.T, data []byte) string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if !strings.Contains(f.Name, "worksheets/sheet") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	t.Fatal("no sheet xml")
	return ""
}

func TestGridEmptyColumns(t *testing.T) {
	pl, _ := NewPlugin("grid_to_excel", share.NewConfig())
	ctx := plugin.NewContext()
	ctx.Params["jsonbc"] = `{"columns":[]}`
	in := share.NewResultWithCode(share.Success)
	in.Result = make(chan any, 1)
	in.Result <- map[string]any{"a": 1}
	out, err := pl.AfterQueryExecutePerform(&ctx, in)
	if err != nil || out != nil {
		t.Fatalf("out %v err %v", out, err)
	}
	select {
	case in.Result <- map[string]any{}:
		t.Fatal("channel read")
	default:
	}
}
