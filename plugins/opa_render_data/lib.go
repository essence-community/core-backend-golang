package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"share"
	"share/plugin"
	"strconv"
	"strings"
)

var Plugin = plugin.NewNullInitDataPlugin("opa_render", NewPlugin)

type DataPlugin struct {
	plugin.DataPlugin
	bin       string
	before    bool
	final     bool
	politic   string
	inputPath string
	dataPath  string
	queryPath string
	result    string
	defData   string
	defQuery  string
}

func NewPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	pl := &DataPlugin{
		DataPlugin: plugin.NewNullDataPlugin(name, param),
		politic:    "fvPolitic",
		inputPath:  "fvInput",
		dataPath:   "fvData",
		queryPath:  "fvQuery",
		result:     "result.*.bindings",
		final:      true,
		defQuery:   "result := data",
	}
	if param == nil {
		return pl, nil
	}
	if s, ok := param.GetString("path"); ok {
		pl.bin = s
	}
	if b, ok := param.GetBool("before"); ok {
		pl.before = b
	}
	if b, ok := param.GetBool("final"); ok {
		pl.final = b
	}
	if s, ok := param.GetString("politicPath"); ok && s != "" {
		pl.politic = s
	}
	if s, ok := param.GetString("inputPath"); ok && s != "" {
		pl.inputPath = s
	}
	if s, ok := param.GetString("dataPath"); ok && s != "" {
		pl.dataPath = s
	}
	if s, ok := param.GetString("queryPath"); ok && s != "" {
		pl.queryPath = s
	}
	if s, ok := param.GetString("resultPath"); ok && s != "" {
		pl.result = s
	}
	if s, ok := param.GetString("dataDefault"); ok {
		pl.defData = s
	}
	if s, ok := param.GetString("queryDefault"); ok && s != "" {
		pl.defQuery = s
	}
	return pl, nil
}

func (d *DataPlugin) BeforeQueryExecutePerform(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, d.Name(), "BeforeQueryExecutePerform")
	if !d.before {
		return nil, nil
	}
	out, err := d.eval(ctx, nil)
	if err != nil {
		return nil, err
	}
	if d.final {
		return asResult(out), nil
	}
	b, _ := json.Marshal(out)
	(*ctx.Query.GetInput())["jt_rego_result"] = string(b)
	return nil, nil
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
	out, err := d.eval(ctx, rows)
	if err != nil {
		return nil, err
	}
	return asResult(out), nil
}

func asResult(out any) *share.Result {
	switch v := out.(type) {
	case []any:
		return share.NewArrayResultWithData(v)
	case map[string]any:
		return share.NewSingleResultWithData(v)
	default:
		return share.NewSingleResultWithData(map[string]any{"opa": out})
	}
}

func (d *DataPlugin) eval(ctx *plugin.Context, rows []any) (any, share.ProcessError) {
	bag := map[string]any{"jt_inparam": *ctx.Query.GetInput()}
	if rows != nil {
		bag["jt_result"] = rows
	}
	policy := first(pick(bag, d.politic), "")
	input := first(pick(bag, d.inputPath), "")
	query := first(pick(bag, d.queryPath), d.defQuery)
	data := first(pick(bag, d.dataPath), d.defData)
	var missing []string
	if strings.TrimSpace(policy) == "" {
		missing = append(missing, "politics")
	}
	if strings.TrimSpace(input) == "" {
		missing = append(missing, "input")
	}
	if strings.TrimSpace(query) == "" {
		missing = append(missing, "queryString")
	}
	if len(missing) > 0 {
		return nil, share.NewProcessError(-1, "нет политики или input: "+strings.Join(missing, ","))
	}
	dir, err := os.MkdirTemp("", "opa")
	if err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	defer os.RemoveAll(dir)
	policyFile := filepath.Join(dir, "query_0.rego")
	inputFile := filepath.Join(dir, "input.json")
	if err = os.WriteFile(policyFile, []byte(policy), 0o644); err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	if err = os.WriteFile(inputFile, []byte(asJSONText(input)), 0o644); err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	args := []string{"eval", "-i", inputFile, "-d", policyFile}
	if strings.TrimSpace(data) != "" {
		dataFile := filepath.Join(dir, "data_0.json")
		if err = os.WriteFile(dataFile, []byte(asJSONText(data)), 0o644); err != nil {
			return nil, share.NewProcessError(500, err.Error())
		}
		args = append(args, "-d", dataFile)
	}
	args = append(args, "--stdin")
	cmd := exec.Command(d.bin, args...)
	cmd.Stdin = strings.NewReader(query)
	raw, err := cmd.Output()
	if err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	var parsed any
	if json.Unmarshal(raw, &parsed) != nil {
		return strings.TrimSpace(string(raw)), nil
	}
	return dig(parsed, d.result), nil
}

func asJSONText(s string) string {
	trim := strings.TrimSpace(s)
	if strings.HasPrefix(trim, "{") || strings.HasPrefix(trim, "[") {
		return trim
	}
	b, _ := json.Marshal(s)
	return string(b)
}

func first(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

func pick(bag map[string]any, path string) string {
	if path == "" {
		return ""
	}
	if !strings.Contains(path, ".") {
		if s, ok := bag["jt_inparam"].(map[string]any)[path].(string); ok {
			return s
		}
	}
	cur := any(bag)
	for _, part := range strings.Split(path, ".") {
		next, ok := step(cur, part)
		if !ok {
			return ""
		}
		cur = next
	}
	s, _ := cur.(string)
	return s
}

func step(cur any, part string) (any, bool) {
	switch m := cur.(type) {
	case map[string]any:
		v, ok := m[part]
		return v, ok
	case []any:
		i, err := strconv.Atoi(part)
		if err != nil || i < 0 || i >= len(m) {
			return nil, false
		}
		return m[i], true
	default:
		return nil, false
	}
}

func dig(v any, path string) any {
	if path == "" {
		return v
	}
	parts := strings.Split(path, ".")
	cur := v
	for i, part := range parts {
		if part == "*" {
			arr, ok := cur.([]any)
			if !ok {
				return nil
			}
			rest := strings.Join(parts[i+1:], ".")
			out := make([]any, 0, len(arr))
			for _, item := range arr {
				out = append(out, dig(item, rest))
			}
			return out
		}
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return cur
}
