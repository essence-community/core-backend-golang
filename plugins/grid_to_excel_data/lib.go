package main

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"share"
	"share/plugin"

	"github.com/xuri/excelize/v2"
)

var Plugin = plugin.NewNullInitDataPlugin("grid_to_excel", NewPlugin)

type DataPlugin struct{ plugin.DataPlugin }

func NewPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	return &DataPlugin{DataPlugin: plugin.NewNullDataPlugin(name, param)}, nil
}

func (d *DataPlugin) AfterQueryExecutePerform(ctx *plugin.Context, result *share.Result) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, d.Name(), "AfterQueryExecutePerform")
	raw, _ := ctx.Params["jsonbc"].(string)
	if raw == "" {
		return nil, nil
	}
	var spec struct {
		ExcelName   string    `json:"excelname"`
		CvDisplayed string    `json:"cv_displayed"`
		Columns     []colSpec `json:"columns"`
	}
	if err := json.Unmarshal([]byte(raw), &spec); err != nil || len(spec.Columns) == 0 {
		return nil, nil
	}
	if result == nil || result.Result == nil || result.Code == share.Break {
		return nil, nil
	}
	var rows []map[string]any
	for item := range result.Result {
		if row, ok := item.(map[string]any); ok {
			rows = append(rows, row)
		}
	}
	book := excelize.NewFile()
	sheet := workbookSheet(spec.CvDisplayed)
	if sheet != "Sheet1" {
		if err := book.SetSheetName("Sheet1", sheet); err != nil {
			sheet = "Sheet1"
		}
	}
	styles := map[string]int{}
	for i, col := range spec.Columns {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		if col.CvDisplayed != "" {
			_ = book.SetCellValue(sheet, cell, col.CvDisplayed)
		}
		setNumFmt(book, sheet, cell, "@", styles)
	}
	for r, row := range rows {
		for c, col := range spec.Columns {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			writeCell(book, sheet, cell, col, field(row, col.Column), styles)
		}
	}
	last, _ := excelize.ColumnNumberToName(len(spec.Columns))
	_ = book.AutoFilter(sheet, "A1:"+last+"1", nil)
	_ = book.SetColWidth(sheet, "A", last, 30)
	title := spec.CvDisplayed
	if title == "" {
		title = "Export xlsx"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_ = book.SetDocProps(&excelize.DocProperties{
		Title:    title,
		Creator:  author(ctx),
		Created:  now,
		Modified: now,
	})
	var buf bytes.Buffer
	if err := book.Write(&buf); err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	name, _ := ctx.Params["excelname"].(string)
	if name == "" {
		name = spec.ExcelName
	}
	if name == "" {
		name = "export_excel"
	}
	return share.NewSingleResultWithData(map[string]any{
		"filename": name + ".xlsx",
		"filetype": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"filedata": buf.Bytes(),
	}), nil
}

type colSpec struct {
	Column           string  `json:"column"`
	CvDisplayed      string  `json:"cv_displayed"`
	DataType         string  `json:"datatype"`
	Format           string  `json:"format"`
	DecimalPrecision float64 `json:"decimalprecision"`
	CurrencySign     string  `json:"currencysign"`
}

var dateFmt = map[string]string{
	"1": "yyyy",
	"2": "MMM yyyy",
	"3": `dd\.mm\.yyyy`,
	"4": `dd\.mm\.yyyy HH:00`,
	"5": `dd\.mm\.yyyy HH:mm`,
	"6": `dd\.mm\.yyyy HH:mm:ss`,
}

func field(row map[string]any, column string) any {
	cur := any(row)
	for _, part := range strings.Split(column, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return cur
}

func writeCell(book *excelize.File, sheet, cell string, col colSpec, value any, styles map[string]int) {
	if value == nil || value == "" {
		setNumFmt(book, sheet, cell, "@", styles)
		return
	}
	switch col.DataType {
	case "boolean", "checkbox":
		_ = book.SetCellBool(sheet, cell, toBool(value))
		setNumFmt(book, sheet, cell, "@", styles)
	case "date":
		fmt := dateFmt[col.Format]
		if fmt == "" {
			fmt = dateFmt["3"]
		}
		if serial, ok := excelDate(value); ok {
			_ = book.SetCellValue(sheet, cell, serial)
		}
		setNumFmt(book, sheet, cell, fmt, styles)
	case "integer":
		if n, ok := toFloat(value); ok {
			_ = book.SetCellValue(sheet, cell, n)
		} else {
			_ = book.SetCellValue(sheet, cell, value)
		}
		setNumFmt(book, sheet, cell, "0"+col.CurrencySign, styles)
	case "numeric":
		if n, ok := toFloat(value); ok {
			_ = book.SetCellValue(sheet, cell, n)
		} else {
			_ = book.SetCellValue(sheet, cell, value)
		}
		num := "0"
		if prec := int(col.DecimalPrecision); prec > 0 {
			num = "0.0" + strings.Repeat("#", prec-1)
		}
		setNumFmt(book, sheet, cell, num+col.CurrencySign, styles)
	default:
		_ = book.SetCellValue(sheet, cell, value)
		setNumFmt(book, sheet, cell, "@", styles)
	}
}

func setNumFmt(book *excelize.File, sheet, cell, numFmt string, styles map[string]int) {
	id, ok := styles[numFmt]
	if !ok {
		fmtCopy := numFmt
		var err error
		id, err = book.NewStyle(&excelize.Style{CustomNumFmt: &fmtCopy, Border: thinBorder()})
		if err != nil {
			return
		}
		styles[numFmt] = id
	}
	_ = book.SetCellStyle(sheet, cell, cell, id)
}

func thinBorder() []excelize.Border {
	return []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 1},
		{Type: "bottom", Color: "000000", Style: 1},
	}
}

func workbookSheet(name string) string {
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		switch r {
		case ':', '\\', '/', '?', '*', '[', ']':
			return -1
		default:
			return r
		}
	}, name))
	if rs := []rune(name); len(rs) > 31 {
		name = strings.TrimSpace(string(rs[:31]))
	}
	if name == "" {
		return "Export"
	}
	return name
}

func author(ctx *plugin.Context) string {
	if ctx == nil || ctx.Session == nil || ctx.Session.Data == nil {
		return "essence"
	}
	d := ctx.Session.Data
	name := str(d["cv_surname"])
	if v := str(d["cv_name"]); v != "" {
		name += " " + v
	}
	if v := str(d["cv_patronymic"]); v != "" {
		name += " " + v
	}
	if v := str(d["cv_email"]); v != "" {
		name += " (" + v + ")"
	}
	return name
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func toBool(v any) bool {
	switch b := v.(type) {
	case bool:
		return b
	case string:
		switch strings.ToLower(strings.TrimSpace(b)) {
		case "true", "1", "yes", "on":
			return true
		default:
			return false
		}
	case float64:
		return b != 0
	case int:
		return b != 0
	case int64:
		return b != 0
	default:
		return true
	}
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case int32:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func excelDate(v any) (float64, bool) {
	var t time.Time
	switch x := v.(type) {
	case time.Time:
		t = x
	case string:
		var err error
		t, err = parseTime(x)
		if err != nil {
			return 0, false
		}
	default:
		return 0, false
	}
	_, off := t.Zone()
	ms := float64(t.UnixMilli()) + float64(off)*1000
	return 25569.0 + ms/(1000*60*60*24), true
}

func parseTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
		"02.01.2006 15:04:05",
		"02.01.2006",
	} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, strconv.ErrSyntax
}
