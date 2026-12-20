package main

import (
	"fmt"
	"share"
	"share/error_gate"
	"share/plugin"
	"strings"
)

var sectionKey = map[string]string{
	"dbContexts":   "plugin.context",
	"dbProviders":  "plugin.provider",
	"dbPlugins":    "plugin.data",
	"dbEvents":     "plugin.event",
	"dbSchedulers": "plugin.scheduler",
	"dbServers":    "cluster.servers",
}

func modify(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	jsonObj, ok := requestJSON(ctx)
	if !ok {
		return nil, error_gate.JSON_PARSE
	}
	section := modifySection(ctx, jsonObj)
	if section == "dbQuerys" {
		return nil, error_gate.JSON_PARSE
	}
	key, ok := sectionKey[section]
	if !ok {
		return nil, error_gate.JSON_PARSE
	}
	service, _ := jsonObj["service"].(map[string]any)
	data, _ := jsonObj["data"].(map[string]any)
	if service == nil || data == nil {
		return nil, error_gate.JSON_PARSE
	}
	action := strings.ToLower(fmt.Sprint(service["cv_action"]))
	delete(data, "cv_params")
	rows, err := applyModify(key, section, action, service, data)
	if err != nil {
		return nil, err
	}
	out := make([]any, len(rows))
	for i, row := range rows {
		out[i] = row
	}
	return share.NewArrayResultWithData(out), nil
}

func modifySection(ctx *plugin.Context, jsonObj map[string]any) string {
	if ctx != nil {
		if s := strings.TrimSpace(ctx.Query.GetBody()); s != "" {
			return s
		}
	}
	if jsonObj != nil {
		if s, ok := jsonObj["queryStr"].(string); ok {
			return s
		}
	}
	if ctx != nil && ctx.Params != nil {
		if s, ok := ctx.Params["query"].(string); ok {
			return s
		}
	}
	return ""
}

func applyModify(key, section, action string, service, data map[string]any) ([]map[string]any, share.ProcessError) {
	list := readList(key)
	id := recordID(data)
	switch action {
	case "i":
		if section == "dbPlugins" {
			id = fmt.Sprint(data["cv_name"]) + ":" + fmt.Sprint(data["ck_d_provider"])
			data["ck_id"] = id
		}
		hidePasswords(section, data)
		list = append(list, toStore(section, data))
		writeList(key, list)
		return []map[string]any{{"ck_id": id, "cv_error": nil}}, nil
	case "u":
		if v := service["value_key"]; v != nil && fmt.Sprint(v) != "" {
			id = fmt.Sprint(v)
		}
		idx := indexOf(list, id)
		if idx < 0 {
			return []map[string]any{{"ck_id": "", "cv_error": map[string]any{"519": []any{}}}}, nil
		}
		merged := mergeRecord(section, list[idx], data)
		list[idx] = merged
		writeList(key, list)
		return []map[string]any{{"ck_id": id, "cv_error": nil}}, nil
	case "d":
		idx := indexOf(list, id)
		if idx >= 0 {
			list = append(list[:idx], list[idx+1:]...)
			writeList(key, list)
		}
		return []map[string]any{{"ck_id": id, "cv_error": nil}}, nil
	default:
		return nil, error_gate.JSON_PARSE
	}
}

func readList(key string) []map[string]any {
	arr, ok := share.GetConfig().GetConfigArray(key)
	if !ok {
		return []map[string]any{}
	}
	out := make([]map[string]any, 0, len(arr))
	for _, conf := range arr {
		out = append(out, anyMap(conf.GetAllTree()))
	}
	return out
}

func writeList(key string, list []map[string]any) {
	items := make([]any, len(list))
	for i, row := range list {
		items[i] = row
	}
	share.GetConfig().Set(key, items)
}

func indexOf(list []map[string]any, id string) int {
	for i, row := range list {
		if recordID(row) == id {
			return i
		}
	}
	return -1
}

func recordID(row map[string]any) string {
	for _, key := range []string{"ck_id", "name", "id"} {
		if v, ok := row[key]; ok && fmt.Sprint(v) != "" {
			return fmt.Sprint(v)
		}
	}
	return ""
}

func toStore(section string, data map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range data {
		out[k] = v
	}
	id := recordID(data)
	if id != "" {
		out["name"] = id
		out["ck_id"] = id
	}
	if pluginName := firstMap(data, "ck_d_plugin", "plugin"); pluginName != "" {
		out["plugin"] = pluginName
		out["ck_d_plugin"] = pluginName
	}
	if ctxName := firstMap(data, "ck_context", "context"); ctxName != "" {
		out["context"] = ctxName
		out["ck_context"] = ctxName
	}
	if params, ok := data["cct_params"]; ok {
		out["parameter"] = params
		out["cct_params"] = params
	} else if params, ok := data["parameter"]; ok {
		out["parameter"] = params
		out["cct_params"] = params
	}
	if path := firstMap(data, "cv_path", "path"); path != "" {
		out["path"] = path
		out["cv_path"] = path
	}
	if section == "dbServers" {
		if ip := firstMap(data, "cv_ip", "addr", "ip"); ip != "" {
			out["addr"] = ip
			out["cv_ip"] = ip
		}
		if port, ok := data["cn_port"]; ok {
			out["port"] = port
		} else if port, ok := data["port"]; ok {
			out["cn_port"] = port
		}
	}
	return out
}

func mergeRecord(section string, current, incoming map[string]any) map[string]any {
	merged := map[string]any{}
	for k, v := range current {
		merged[k] = v
	}
	paramsIn, hasParams := incoming["cct_params"]
	if !hasParams {
		paramsIn, hasParams = incoming["parameter"]
	}
	for k, v := range incoming {
		if k == "cct_params" || k == "parameter" || k == "cv_params" {
			continue
		}
		merged[k] = v
	}
	if hasParams {
		prev := map[string]any{}
		if cur, ok := current["parameter"].(map[string]any); ok {
			prev = cur
		} else if cur, ok := current["cct_params"].(map[string]any); ok {
			prev = cur
		}
		next, _ := paramsIn.(map[string]any)
		mergedParams := mergeParams(prev, next, paramsInfoFor(section, merged))
		merged["parameter"] = mergedParams
		merged["cct_params"] = mergedParams
	}
	return toStore(section, merged)
}

func mergeParams(target, source map[string]any, conf plugin.ParamsInfo) map[string]any {
	out := map[string]any{}
	for k, v := range target {
		out[k] = v
	}
	for k, v := range source {
		if v == passwordMask {
			continue
		}
		if nested, ok := v.(map[string]any); ok {
			prev, _ := out[k].(map[string]any)
			child := plugin.ParamsInfo{}
			if conf != nil {
				child = conf[k].Childs
			}
			out[k] = mergeParams(prev, nested, child)
			continue
		}
		out[k] = v
	}
	return out
}

func hidePasswords(section string, data map[string]any) {
	params, _ := data["cct_params"].(map[string]any)
	if params == nil {
		params, _ = data["parameter"].(map[string]any)
	}
	if params == nil {
		return
	}
	info := paramsInfoFor(section, data)
	stripMask(params, info)
}

func stripMask(params map[string]any, conf plugin.ParamsInfo) {
	for k, v := range params {
		if nested, ok := v.(map[string]any); ok {
			child := plugin.ParamsInfo{}
			if conf != nil {
				child = conf[k].Childs
			}
			stripMask(nested, child)
			continue
		}
		if v == passwordMask {
			delete(params, k)
		}
	}
}

func paramsInfoFor(section string, data map[string]any) plugin.ParamsInfo {
	kind := "provider"
	switch section {
	case "dbContexts":
		kind = "context"
	case "dbPlugins":
		kind = "data"
	case "dbEvents":
		kind = "event"
	case "dbSchedulers":
		kind = "scheduler"
	}
	name := firstMap(data, "ck_d_plugin", "plugin")
	return classParams(kind, name)
}

func firstMap(data map[string]any, keys ...string) string {
	for _, key := range keys {
		if v, ok := data[key]; ok && fmt.Sprint(v) != "" {
			return fmt.Sprint(v)
		}
	}
	return ""
}
