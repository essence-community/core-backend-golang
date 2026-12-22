package main

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"share"
	"share/plugin"
	"strings"

	"github.com/xuri/excelize/v2"
)

var Plugin = plugin.NewNullInitDataPlugin("extractor_file_to_json", NewPlugin)

type kept struct {
	Name string
	Mime string
	Body []byte
}

type DataPlugin struct {
	plugin.DataPlugin
	delim string
	pack  int
	files map[string]kept
}

func NewPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	pl := &DataPlugin{DataPlugin: plugin.NewNullDataPlugin(name, param), delim: ";", pack: 500000, files: map[string]kept{}}
	if param != nil {
		if s, ok := param.GetString("csvDelimiter"); ok && s != "" {
			pl.delim = s
		}
		if n, ok := param.GetInt("rowSize"); ok && n > 0 {
			pl.pack = n
		}
	}
	return pl, nil
}

func (d *DataPlugin) BeforeQueryExecutePerform(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, d.Name(), "BeforeQueryExecutePerform")
	raw := jsonText(ctx)
	if ctx.Action == plugin.SingleAction {
		if strings.TrimSpace(raw) == "" {
			return nil, share.NewProcessError(-1, "параметр json не найден")
		}
		doc := map[string]any{}
		_ = json.Unmarshal([]byte(raw), &doc)
		data, _ := doc["data"].(map[string]any)
		action := ""
		if svc, ok := doc["service"].(map[string]any); ok {
			action, _ = svc["cv_action"].(string)
		}
		id := str(data["cv_file_guid"])
		if strings.EqualFold(action, "D") {
			delete(d.files, id)
			return nil, nil
		}
		kept, ok := d.files[id]
		if !ok {
			return nil, share.NewProcessError(-1, "тело файла не найдено")
		}
		if err := d.attach(doc, upFile{Name: kept.Name, Body: kept.Body, Mime: kept.Mime, Field: "file"}, false); err != nil {
			return nil, share.NewProcessError(-1, err.Error())
		}
		b, _ := json.Marshal(doc)
		(*ctx.Query.GetInput())["json"] = string(b)
		return nil, nil
	}
	if ctx.Action != plugin.UploadAction {
		return nil, nil
	}
	if strings.TrimSpace(raw) == "" {
		return nil, share.NewProcessError(-1, "параметр json не найден")
	}
	files := uploadFiles(ctx)
	if len(files) == 0 {
		return nil, share.NewProcessError(-1, "тело файла не найдено")
	}
	doc := map[string]any{}
	_ = json.Unmarshal([]byte(raw), &doc)
	if doc == nil {
		doc = map[string]any{}
	}
	for _, f := range files {
		if err := d.attach(doc, f, true); err != nil {
			return nil, share.NewProcessError(-1, err.Error())
		}
	}
	b, _ := json.Marshal(doc)
	(*ctx.Query.GetInput())["json"] = string(b)
	return nil, nil
}

func (d *DataPlugin) attach(doc map[string]any, f upFile, save bool) error {
	rows, err := d.parse(f)
	if err != nil {
		return err
	}
	data, _ := doc["data"].(map[string]any)
	if data == nil {
		data = map[string]any{}
		doc["data"] = data
	}
	id := str(data["cv_file_guid"])
	if id == "" {
		id = newID()
	}
	mime := f.Mime
	if mime == "" {
		mime = "application/octet-stream"
	}
	if save {
		d.files[id] = kept{Name: f.Name, Mime: mime, Body: append([]byte(nil), f.Body...)}
	}
	field := f.Field
	if field == "" {
		field = "file"
	}
	list, _ := data[field].([]any)
	meta := map[string]any{
		"cv_file_guid": id,
		"cv_file_mime": mime,
		"cv_file_name": f.Name,
		"page":         packs(rows, d.pack),
	}
	data[field] = append(list, meta)
	return nil
}

func packs(rows []any, size int) []any {
	if size <= 0 || len(rows) == 0 {
		return []any{map[string]any{"sheet_index": 1, "extract_rows": rows, "num_pack": 0}}
	}
	var out []any
	for i, n := 0, 0; i < len(rows); i, n = i+size, n+1 {
		end := i + size
		if end > len(rows) {
			end = len(rows)
		}
		out = append(out, map[string]any{"sheet_index": 1, "extract_rows": rows[i:end], "num_pack": n})
	}
	return out
}

func (d *DataPlugin) parse(f upFile) ([]any, error) {
	name := strings.ToLower(f.Name)
	switch {
	case strings.HasSuffix(name, ".csv"):
		return d.parseCSV(f.Body)
	case strings.HasSuffix(name, ".xlsx"):
		return parseXLSX(f.Body)
	case strings.HasSuffix(name, ".dbf"):
		return parseDBF(f.Body)
	default:
		return nil, errSkip{}
	}
}

type errSkip struct{}

func (errSkip) Error() string { return "неизвестный тип файла" }

func (d *DataPlugin) parseCSV(body []byte) ([]any, error) {
	r := csv.NewReader(bytes.NewReader(body))
	r.Comma = []rune(d.delim)[0]
	r.FieldsPerRecord = -1
	recs, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	var rows []any
	for _, rec := range recs {
		row := map[string]any{}
		for i, cell := range rec {
			row[colName(i+1)] = cell
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func colName(n int) string {
	s := ""
	for n > 0 {
		n--
		s = string(rune('A'+n%26)) + s
		n /= 26
	}
	return s
}

func parseXLSX(body []byte) ([]any, error) {
	book, err := excelize.OpenReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	sheet := book.GetSheetName(0)
	recs, err := book.GetRows(sheet)
	if err != nil {
		return nil, err
	}
	var rows []any
	for _, rec := range recs {
		row := map[string]any{}
		for i, cell := range rec {
			row[colName(i+1)] = cell
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func parseDBF(body []byte) ([]any, error) {
	if len(body) < 32 {
		return nil, errSkip{}
	}
	n := int(binary.LittleEndian.Uint32(body[4:8]))
	header := int(binary.LittleEndian.Uint16(body[8:10]))
	recSize := int(binary.LittleEndian.Uint16(body[10:12]))
	type field struct {
		name string
		n    int
	}
	var fields []field
	off := 32
	for off+1 < len(body) && body[off] != 0x0D {
		if off+32 > len(body) {
			break
		}
		fields = append(fields, field{
			name: strings.TrimRight(string(body[off:off+11]), "\x00 "),
			n:    int(body[off+16]),
		})
		off += 32
	}
	var rows []any
	pos := header
	for i := 0; i < n && pos+recSize <= len(body); i++ {
		rec := body[pos : pos+recSize]
		pos += recSize
		if rec[0] == '*' {
			continue
		}
		row := map[string]any{}
		p := 1
		for _, f := range fields {
			if p+f.n > len(rec) {
				break
			}
			row[f.name] = strings.TrimSpace(string(rec[p : p+f.n]))
			p += f.n
		}
		rows = append(rows, row)
	}
	return rows, nil
}

type upFile struct {
	Name  string
	Field string
	Mime  string
	Body  []byte
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func jsonText(ctx *plugin.Context) string {
	if s, ok := (*ctx.Query.GetInput())["json"].(string); ok {
		return s
	}
	s, _ := ctx.Params["json"].(string)
	return s
}

func uploadFiles(ctx *plugin.Context) []upFile {
	raw, ok := ctx.Params["files"].([]any)
	if !ok {
		return nil
	}
	var out []upFile
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		body, _ := m["body"].([]byte)
		field, _ := m["field"].(string)
		mime, _ := m["mime"].(string)
		if name == "" {
			continue
		}
		out = append(out, upFile{Name: name, Field: field, Mime: mime, Body: body})
	}
	return out
}
