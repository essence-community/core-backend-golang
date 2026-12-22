package main

import (
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"share"
	"share/plugin"
	"strings"

	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

var Plugin = plugin.NewNullInitDataPlugin("encoder", NewPlugin)

type DataPlugin struct {
	plugin.DataPlugin
	typeCode  string
	typePath  string
	path      string
	finalPath string
	before    bool
	final     bool
}

func NewPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	pl := &DataPlugin{DataPlugin: plugin.NewNullDataPlugin(name, param), before: true, finalPath: "jt_return_form_data.output"}
	if param != nil {
		if s, ok := param.GetString("typeEncode"); ok {
			pl.typeCode = s
		}
		if s, ok := param.GetString("typeEncodePath"); ok {
			pl.typePath = s
		}
		if s, ok := param.GetString("path"); ok {
			pl.path = s
		}
		if b, ok := param.GetBool("before"); ok {
			pl.before = b
		}
		if b, ok := param.GetBool("final"); ok {
			pl.final = b
		}
		if s, ok := param.GetString("finalPath"); ok && s != "" {
			pl.finalPath = s
		}
	}
	return pl, nil
}

func (d *DataPlugin) BeforeQueryExecutePerform(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, d.Name(), "BeforeQueryExecutePerform")
	if !d.before {
		return nil, nil
	}
	return d.convert(ctx, nil)
}

func (d *DataPlugin) AfterQueryExecutePerform(ctx *plugin.Context, result *share.Result) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, d.Name(), "AfterQueryExecutePerform")
	if d.before || result == nil || result.Result == nil || result.Code == share.Break {
		return nil, nil
	}
	var rows []any
	for item := range result.Result {
		rows = append(rows, item)
	}
	return d.convert(ctx, rows)
}

func (d *DataPlugin) convert(ctx *plugin.Context, rows []any) (*share.Result, share.ProcessError) {
	body := ctx.Query.GetBody()
	var query any = body
	trim := strings.TrimSpace(body)
	if strings.HasPrefix(trim, "{") || strings.HasPrefix(trim, "[") {
		var parsed any
		if json.Unmarshal([]byte(trim), &parsed) == nil {
			query = parsed
		}
	}
	bag := map[string]any{
		"jt_inparam": *ctx.Query.GetInput(),
		"jt_query":   query,
		"jt_result":  rows,
	}
	raw, ok := lookupAny(bag, d.path)
	code := d.typeCode
	if d.typePath != "" {
		if v, found := lookupAny(bag, d.typePath); found && strings.TrimSpace(toString(v)) != "" {
			code = toString(v)
		}
	}
	var missing []string
	if !ok || strings.TrimSpace(toString(raw)) == "" && raw == nil || (ok && raw == nil) || (ok && toString(raw) == "" && !isObject(raw)) {
		missing = append(missing, "input")
	}
	if strings.TrimSpace(code) == "" {
		missing = append(missing, "typeEncode")
	}
	if len(missing) > 0 {
		return nil, share.NewProcessError(-1, "Not found require params "+strings.Join(missing, ","))
	}
	out, err := encode(code, raw)
	if err != nil {
		ctx.Logger.Debug("encode", zap.Error(err))
		return nil, share.NewProcessError(-1, err.Error())
	}
	if d.final {
		if ctx.Action == plugin.DownloadAction {
			name, mime := fileMeta(code)
			return share.NewSingleResultWithData(map[string]any{
				"filedata": []byte(out),
				"filename": name,
				"filetype": mime,
			}), nil
		}
		row := map[string]any{}
		if len(rows) > 0 {
			if m, ok := rows[0].(map[string]any); ok {
				row = m
			}
		}
		putPath(row, d.finalPath, out)
		return share.NewSingleResultWithData(row), nil
	}
	assign(ctx, firstPath(d.path), out)
	return nil, nil
}

func fileMeta(code string) (string, string) {
	switch code {
	case "1", "5":
		return "output.yaml", "application/x-yaml"
	case "2", "4":
		return "output.json", "application/json"
	case "3", "6":
		return "output.xml", "text/xml"
	default:
		return "output.txt", "text/plain"
	}
}

func firstPath(paths string) string {
	for _, p := range strings.Split(paths, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			return p
		}
	}
	return ""
}

func lookupAny(root map[string]any, paths string) (any, bool) {
	for _, p := range strings.Split(paths, ",") {
		if v, ok := lookup(root, strings.TrimSpace(p)); ok {
			return v, true
		}
	}
	return nil, false
}

func putPath(root map[string]any, path, value string) {
	parts := strings.Split(path, ".")
	cur := root
	for _, part := range parts[:len(parts)-1] {
		next, ok := cur[part].(map[string]any)
		if !ok {
			next = map[string]any{}
			cur[part] = next
		}
		cur = next
	}
	cur[parts[len(parts)-1]] = value
}

func encode(code string, raw any) (string, error) {
	switch code {
	case "1":
		b, err := yaml.Marshal(asJSON(raw))
		return string(b), err
	case "2":
		var v any
		if err := yaml.Unmarshal([]byte(toString(raw)), &v); err != nil {
			return "", err
		}
		b, err := json.Marshal(v)
		return string(b), err
	case "3":
		return xmlOf(asJSON(raw))
	case "4":
		v, err := xmlToAny(toString(raw))
		if err != nil {
			return "", err
		}
		b, err := json.Marshal(v)
		return string(b), err
	case "5":
		v, err := xmlToAny(toString(raw))
		if err != nil {
			return "", err
		}
		b, err := yaml.Marshal(v)
		return string(b), err
	case "6":
		var v any
		if err := yaml.Unmarshal([]byte(toString(raw)), &v); err != nil {
			return "", err
		}
		return xmlOf(v)
	case "7":
		return base64.StdEncoding.EncodeToString([]byte(toString(raw))), nil
	case "8":
		b, err := base64.StdEncoding.DecodeString(toString(raw))
		return string(b), err
	default:
		return "", errType(code)
	}
}

type typeErr string

func errType(code string) error { return typeErr("Type Encode error " + code) }
func (e typeErr) Error() string { return string(e) }

func asJSON(raw any) any {
	if s, ok := raw.(string); ok {
		var v any
		if json.Unmarshal([]byte(s), &v) == nil {
			return v
		}
	}
	return raw
}

func isObject(v any) bool {
	switch v.(type) {
	case map[string]any, []any:
		return true
	default:
		return false
	}
}

func toString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case nil:
		return ""
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return ""
		}
		return string(b)
	}
}

func lookup(root map[string]any, path string) (any, bool) {
	if path == "" {
		return nil, false
	}
	cur := any(root)
	for _, part := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = m[part]
		if !ok || cur == nil || cur == "" {
			return nil, false
		}
	}
	return cur, true
}

func assign(ctx *plugin.Context, path, value string) {
	parts := strings.Split(path, ".")
	if len(parts) == 0 {
		return
	}
	if parts[0] == "jt_query" {
		ctx.Query.SetBody(value)
		return
	}
	if parts[0] != "jt_inparam" || len(parts) < 2 {
		return
	}
	in := ctx.Query.GetInput()
	cur := *in
	for _, part := range parts[1 : len(parts)-1] {
		next, ok := cur[part].(map[string]any)
		if !ok {
			next = map[string]any{}
			cur[part] = next
		}
		cur = next
	}
	cur[parts[len(parts)-1]] = value
}

type xmlNode struct {
	XMLName xml.Name
	Value   string    `xml:",chardata"`
	Nodes   []xmlNode `xml:",any"`
}

func xmlOf(v any) (string, error) {
	b, err := xml.Marshal(nodeOf("root", v))
	return string(b), err
}

func nodeOf(name string, v any) xmlNode {
	n := xmlNode{XMLName: xml.Name{Local: name}}
	switch t := v.(type) {
	case map[string]any:
		for k, child := range t {
			n.Nodes = append(n.Nodes, nodeOf(k, child))
		}
	case []any:
		for _, child := range t {
			n.Nodes = append(n.Nodes, nodeOf("item", child))
		}
	default:
		n.Value = toString(t)
	}
	return n
}

func xmlToAny(s string) (any, error) {
	var n xmlNode
	if err := xml.Unmarshal([]byte(s), &n); err != nil {
		return nil, err
	}
	return nodeVal(n), nil
}

func nodeVal(n xmlNode) any {
	if len(n.Nodes) == 0 {
		return n.Value
	}
	m := map[string]any{}
	for _, child := range n.Nodes {
		m[child.XMLName.Local] = nodeVal(child)
	}
	return m
}
