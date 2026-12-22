package main

import (
	"encoding/json"
	"share"
	"share/plugin"
	"strings"

	"go.uber.org/zap"
)

var Plugin = plugin.NewNullInitDataPlugin("json_row_column_extractor", NewPlugin)

type DataPlugin struct {
	plugin.DataPlugin
	columns       []string
	extractSingle bool
}

func NewPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	pl := &DataPlugin{DataPlugin: plugin.NewNullDataPlugin(name, param)}
	if param == nil {
		return pl, nil
	}
	if s, ok := param.GetString("columns"); ok {
		for _, part := range strings.Split(s, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				pl.columns = append(pl.columns, part)
			}
		}
	}
	if b, ok := param.GetBool("extractSingleColumn"); ok {
		pl.extractSingle = b
	}
	return pl, nil
}

func (d *DataPlugin) AfterQueryExecutePerform(ctx *plugin.Context, result *share.Result) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, d.Name(), "AfterQueryExecutePerform")
	if result == nil || result.Result == nil || (result.Code != share.Success && result.Code != share.Error) {
		return nil, nil
	}
	out := share.NewResultWithCode(result.Code)
	out.Metadata = result.Metadata
	go func() {
		defer close(out.Result)
		var unpack func(map[string]any) []map[string]any
		locked := false
		for chunk := range result.Result {
			row, ok := chunk.(map[string]any)
			if !ok || (locked && unpack == nil) {
				if !locked {
					locked = true
				}
				out.Result <- chunk
				continue
			}
			if !locked {
				unpack = d.pick(ctx, row)
				locked = true
			}
			if unpack == nil {
				out.Result <- row
				continue
			}
			for _, item := range unpack(row) {
				out.Result <- item
			}
		}
	}()
	return out, nil
}

func (d *DataPlugin) pick(ctx *plugin.Context, row map[string]any) func(map[string]any) []map[string]any {
	for _, name := range d.columns {
		if _, ok := row[name]; ok {
			col := name
			return func(r map[string]any) []map[string]any { return expand(ctx, r, col) }
		}
	}
	if d.extractSingle && len(row) == 1 {
		var col string
		var val any
		for col, val = range row {
		}
		if singleValue(val) {
			return func(r map[string]any) []map[string]any { return expand(ctx, r, col) }
		}
	}
	return nil
}

func singleValue(val any) bool {
	switch v := val.(type) {
	case string:
		s := strings.TrimSpace(v)
		return s != "" && (s[0] == '{' || s[0] == '[')
	case map[string]any, []any:
		return true
	default:
		return false
	}
}

func expand(ctx *plugin.Context, row map[string]any, name string) []map[string]any {
	val, ok := row[name]
	if !ok {
		return []map[string]any{row}
	}
	parsed, ok, err := decode(val)
	if !ok {
		if err != nil {
			ctx.Logger.Debug("json column", zap.String("column", name), zap.Error(err))
		}
		return []map[string]any{row}
	}
	base := copyRow(row)
	delete(base, name)
	switch obj := parsed.(type) {
	case []any:
		out := make([]map[string]any, 0, len(obj))
		for _, el := range obj {
			item := copyRow(base)
			if m, isMap := el.(map[string]any); isMap {
				for k, v := range m {
					item[k] = v
				}
			}
			out = append(out, item)
		}
		return out
	case map[string]any:
		for k, v := range obj {
			base[k] = v
		}
		return []map[string]any{base}
	default:
		return []map[string]any{base}
	}
}

func decode(val any) (any, bool, error) {
	switch v := val.(type) {
	case string:
		var parsed any
		if err := json.Unmarshal([]byte(v), &parsed); err != nil {
			return nil, false, err
		}
		return parsed, true, nil
	case map[string]any, []any:
		return v, true, nil
	default:
		return nil, false, nil
	}
}

func copyRow(row map[string]any) map[string]any {
	out := make(map[string]any, len(row))
	for k, v := range row {
		out[k] = v
	}
	return out
}
