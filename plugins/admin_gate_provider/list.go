package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"share"
	"share/plugin"
	"share/utils"
	"sort"
	"strings"
)

func listUsers(ctx *plugin.Context) []map[string]any {
	name := ""
	if ctx != nil && ctx.ContextPlugin != nil {
		name = ctx.ContextPlugin.Name()
	}
	return rowsOrEmpty(share.ContextUsers(name))
}

func listServers() []map[string]any {
	rows := make([]map[string]any, 0)
	seen := map[string]bool{}
	if arr, ok := share.GetConfig().GetConfigArray("cluster.servers"); ok {
		for _, conf := range arr {
			row := serverRow(conf)
			id := fmt.Sprint(row["ck_id"])
			if id != "" {
				seen[id] = true
			}
			rows = append(rows, row)
		}
	}
	self, _ := share.GetConfig().GetString("cluster.node")
	if self == "" {
		self = "local"
	}
	if !seen[self] {
		addr, _ := share.GetConfig().GetString("cluster.addr")
		port, _ := share.GetConfig().GetInt("cluster.port")
		rows = append(rows, map[string]any{
			"ck_id":   self,
			"cv_ip":   addr,
			"cn_port": port,
		})
	}
	return rows
}

func serverRow(conf *share.Config) map[string]any {
	id := firstString(conf, "ck_id", "name", "id")
	ip := firstString(conf, "cv_ip", "addr", "ip")
	port, _ := conf.GetInt("cn_port")
	if port == 0 {
		port, _ = conf.GetInt("port")
	}
	return map[string]any{
		"ck_id":          id,
		"cv_description": firstString(conf, "cv_description", "description"),
		"cv_ip":          ip,
		"cn_port":        port,
	}
}

func listConfig(key, kind string) []map[string]any {
	arr, ok := share.GetConfig().GetConfigArray(key)
	if !ok {
		return []map[string]any{}
	}
	rows := make([]map[string]any, 0, len(arr))
	for _, conf := range arr {
		rows = append(rows, configRow(conf, kind))
	}
	return rows
}

func configRow(conf *share.Config, kind string) map[string]any {
	id := firstString(conf, "ck_id", "name", "id")
	pluginName := firstString(conf, "ck_d_plugin", "plugin")
	params := paramMap(conf)
	row := map[string]any{
		"ck_id":          id,
		"ck_d_plugin":    strings.ToLower(pluginName),
		"cv_description": firstString(conf, "cv_description", "description"),
		"cv_params":      paramsToString(kind, pluginName, params),
	}
	switch kind {
	case "provider":
		row["ck_context"] = firstString(conf, "ck_context", "context")
		if v, ok := conf.GetBool("cl_autoload"); ok {
			row["cl_autoload"] = v
		}
	case "context":
		row["cv_path"] = firstString(conf, "cv_path", "path")
	case "data":
		row["cv_name"] = firstString(conf, "cv_name", "name")
		row["ck_context"] = firstString(conf, "ck_context", "context")
		row["ck_d_provider"] = firstString(conf, "ck_d_provider", "provider")
	case "scheduler":
		row["cv_cron"] = firstString(conf, "cv_cron", "cron")
		if v, ok := conf.GetBool("cl_enable"); ok {
			row["cl_enable"] = v
		} else if v, ok := conf.GetBool("enable"); ok {
			row["cl_enable"] = v
		}
	}
	return row
}

func paramMap(conf *share.Config) map[string]any {
	if conf == nil {
		return map[string]any{}
	}
	if sub, ok := conf.GetConfig("parameter"); ok {
		return anyMap(sub.GetAllTree())
	}
	if sub, ok := conf.GetConfig("cct_params"); ok {
		return anyMap(sub.GetAllTree())
	}
	if sub, ok := conf.GetConfig("params"); ok {
		return anyMap(sub.GetAllTree())
	}
	return map[string]any{}
}

func anyMap(src map[string]utils.Value) map[string]any {
	out := make(map[string]any, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func paramsToString(kind, pluginName string, params map[string]any) string {
	info := classParams(kind, pluginName)
	var b strings.Builder
	for key, value := range params {
		if field, ok := info[key]; ok && field.Type == plugin.ParamPassword {
			b.WriteString(key + "=***<br/>")
			continue
		}
		b.WriteString(key + "=")
		switch v := value.(type) {
		case map[string]any, []any:
			raw, _ := json.Marshal(v)
			b.Write(raw)
		default:
			b.WriteString(fmt.Sprint(v))
		}
		b.WriteString("<br/>")
	}
	return b.String()
}

func classRows(kind string) []map[string]any {
	names := share.PluginClasses(kind)
	if kind == "provider" {
		names = append(names, share.PluginClasses("auth")...)
	}
	rows := make([]map[string]any, 0, len(names))
	seen := map[string]bool{}
	for _, name := range names {
		if seen[name] {
			continue
		}
		seen[name] = true
		rows = append(rows, map[string]any{"ck_id": name})
	}
	return rows
}

func classParams(kind, name string) plugin.ParamsInfo {
	if raw := share.PluginParams(kind, name); raw != nil {
		if info, ok := raw.(plugin.ParamsInfo); ok && info != nil {
			return info
		}
	}
	switch kind {
	case "provider":
		return plugin.BaseParams(plugin.ProviderPluginType)
	case "context":
		return plugin.BaseParams(plugin.ContextPluginType)
	default:
		return plugin.ParamsInfo{}
	}
}

func firstString(conf *share.Config, keys ...string) string {
	for _, key := range keys {
		if v, ok := conf.GetString(key); ok && v != "" {
			return v
		}
	}
	return ""
}

func requestJSON(ctx *plugin.Context) (map[string]any, bool) {
	if ctx == nil || ctx.Params == nil {
		return nil, false
	}
	raw, ok := ctx.Params["json"]
	if !ok || raw == nil {
		return nil, false
	}
	switch v := raw.(type) {
	case map[string]any:
		return v, true
	case string:
		if strings.TrimSpace(v) == "" {
			return nil, false
		}
		var obj map[string]any
		if json.Unmarshal([]byte(v), &obj) != nil {
			return nil, false
		}
		return obj, true
	default:
		return nil, false
	}
}

func sortFilter(ctx *plugin.Context, rows []map[string]any) []map[string]any {
	rows = rowsOrEmpty(rows)
	jsonObj, ok := requestJSON(ctx)
	if !ok {
		return rows
	}
	filter, _ := jsonObj["filter"].(map[string]any)
	if filter == nil {
		return rows
	}
	if orders, ok := filter["jl_sort"].([]any); ok && len(orders) > 0 {
		sort.SliceStable(rows, func(i, j int) bool {
			return compareRows(rows[i], rows[j], orders) < 0
		})
	}
	if rules, ok := filter["jl_filter"].([]any); ok && len(rules) > 0 {
		kept := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			if matchFilter(row, rules) {
				kept = append(kept, row)
			}
		}
		rows = kept
	}
	return rows
}

func compareRows(a, b map[string]any, orders []any) int {
	for _, item := range orders {
		ord, _ := item.(map[string]any)
		if ord == nil {
			continue
		}
		prop := fmt.Sprint(ord["property"])
		dir := strings.ToUpper(fmt.Sprint(ord["direction"]))
		if prop == "" || dir == "" {
			continue
		}
		av, aok := a[prop]
		bv, bok := b[prop]
		if !aok && !bok {
			continue
		}
		cmp := compareValue(av, bv)
		if dir != "ASC" {
			cmp = -cmp
		}
		if cmp != 0 {
			return cmp
		}
	}
	return 0
}

func compareValue(a, b any) int {
	as, aok := a.(string)
	bs, bok := b.(string)
	if aok && bok {
		return strings.Compare(as, bs)
	}
	af, aok := toFloat(a)
	bf, bok := toFloat(b)
	if aok && bok {
		switch {
		case af < bf:
			return -1
		case af > bf:
			return 1
		default:
			return 0
		}
	}
	return strings.Compare(fmt.Sprint(a), fmt.Sprint(b))
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case float64:
		return n, true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func matchFilter(row map[string]any, rules []any) bool {
	for _, item := range rules {
		rule, _ := item.(map[string]any)
		if rule == nil {
			continue
		}
		prop := fmt.Sprint(rule["property"])
		op := strings.ToLower(fmt.Sprint(rule["operator"]))
		if prop == "" || op == "" {
			continue
		}
		if !matchOne(row[prop], op, rule["value"]) {
			return false
		}
	}
	return true
}

func rowsOrEmpty(items []map[string]any) []map[string]any {
	if items == nil {
		return []map[string]any{}
	}
	return items
}

func matchOne(record any, op string, value any) bool {
	switch op {
	case "eq", "=":
		return fmt.Sprint(record) == fmt.Sprint(value)
	case "ne", "!=", "<>":
		return fmt.Sprint(record) != fmt.Sprint(value)
	case "like", "~":
		re, err := regexp.Compile("(?i)" + fmt.Sprint(value))
		return err == nil && re.MatchString(fmt.Sprint(record))
	case "null", "is null":
		return record == nil || fmt.Sprint(record) == ""
	case "notnull", "not null", "is not null":
		return record != nil && fmt.Sprint(record) != ""
	default:
		return true
	}
}
