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
	if section == "dbSchedulers" {
		storeScheduler(out)
	}
	if section == "dbContexts" {
		storeContext(out)
	}
	return out
}

// storeContext переносит sessionStore, skipAccessLog, cors, helmet, лимиты и lvlLogger из parameter на запись context.
func storeContext(out map[string]any) {
	params, _ := out["parameter"].(map[string]any)
	if params == nil {
		params, _ = out["cct_params"].(map[string]any)
	}
	if params == nil {
		return
	}
	delete(params, "paramSession")
	if v, ok := params["skipAccessLog"]; ok {
		delete(params, "skipAccessLog")
		out["skipAccessLog"] = schedulerEnabled(v)
	}
	for _, key := range []string{"maxFileSize", "maxLogParamLen", "maxPostSize", "lvlLogger"} {
		if v, ok := params[key]; ok {
			delete(params, key)
			out[key] = v
		}
	}
	if v, ok := params["lvl_logger"]; ok {
		delete(params, "lvl_logger")
		if _, exists := out["lvlLogger"]; !exists {
			out["lvlLogger"] = v
		}
	}
	if store, ok := params["sessionStore"]; ok {
		delete(params, "sessionStore")
		if sessionStoreEmpty(store) {
			delete(out, "sessionStore")
		} else {
			out["sessionStore"] = store
		}
	}
	if v, ok := params["enableCors"]; ok {
		delete(params, "enableCors")
		out["enableCors"] = schedulerEnabled(v)
	}
	if cors, ok := params["cors"]; ok {
		delete(params, "cors")
		out["cors"] = cors
	}
	if v, ok := params["enableHelmet"]; ok {
		delete(params, "enableHelmet")
		out["enableHelmet"] = schedulerEnabled(v)
	}
	if helmet, ok := params["helmet"]; ok {
		delete(params, "helmet")
		out["helmet"] = helmet
	}
	out["parameter"] = params
	out["cct_params"] = params
}

// sessionStoreEmpty проверяет, что секцию хранилища можно не хранить.
func sessionStoreEmpty(store any) bool {
	if store == nil {
		return true
	}
	m, ok := store.(map[string]any)
	if !ok {
		return false
	}
	if !emptyVal(m["plugin"]) || !emptyVal(m["secret"]) {
		return false
	}
	switch db := m["db"].(type) {
	case map[string]any:
		if !emptyVal(db["dataSource"]) {
			return false
		}
	case string:
		if strings.TrimSpace(db) != "" {
			return false
		}
	}
	cookie, _ := m["cookie"].(map[string]any)
	for _, v := range cookie {
		if !emptyVal(v) {
			return false
		}
	}
	return true
}

// storeScheduler пишет enable, cron и shedlock в ключи записи scheduler.
func storeScheduler(out map[string]any) {
	if v, ok := out["cl_enable"]; ok {
		out["enable"] = schedulerEnabled(v)
	} else if v, ok := out["enable"]; ok {
		out["enable"] = schedulerEnabled(v)
	}
	if cron := firstMap(out, "cv_cron", "cron"); cron != "" {
		out["cron"] = cron
		out["cv_cron"] = cron
	}
	if enabled, ok := out["enable"].(bool); ok {
		if enabled {
			out["cl_enable"] = 1
		} else {
			out["cl_enable"] = 0
		}
	}
	liftShedLock(out)
}

// schedulerEnabled приводит cl_enable и enable к bool.
func schedulerEnabled(v any) bool {
	switch n := v.(type) {
	case bool:
		return n
	case string:
		s := strings.ToLower(strings.TrimSpace(n))
		return s == "1" || s == "true" || s == "yes" || s == "on"
	case int:
		return n != 0
	case int64:
		return n != 0
	case float64:
		return n != 0
	default:
		return false
	}
}

// liftShedLock переносит shedlock из parameter на запись scheduler.
func liftShedLock(out map[string]any) {
	params, _ := out["parameter"].(map[string]any)
	if params == nil {
		params, _ = out["cct_params"].(map[string]any)
	}
	if params == nil {
		return
	}
	lock, ok := params["shedlock"]
	if !ok {
		return
	}
	delete(params, "shedlock")
	out["parameter"] = params
	out["cct_params"] = params
	if shedLockEmpty(lock) {
		delete(out, "shedlock")
		return
	}
	out["shedlock"] = lock
}

// shedLockEmpty проверяет, что секцию блокировки можно не хранить.
func shedLockEmpty(lock any) bool {
	if lock == nil {
		return true
	}
	m, ok := lock.(map[string]any)
	if !ok {
		return false
	}
	for _, key := range []string{"table", "idField", "hostField", "dateField", "lockInterval"} {
		if !emptyVal(m[key]) {
			return false
		}
	}
	switch db := m["db"].(type) {
	case map[string]any:
		return emptyVal(db["dataSource"])
	case string:
		return strings.TrimSpace(db) == ""
	default:
		return db == nil
	}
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
		if section == "dbSchedulers" || section == "dbContexts" {
			copied := map[string]any{}
			for k, v := range prev {
				copied[k] = v
			}
			prev = copied
		}
		if section == "dbSchedulers" {
			if lock, ok := current["shedlock"].(map[string]any); ok {
				prev["shedlock"] = lock
			}
		}
		if section == "dbContexts" {
			if v, ok := current["skipAccessLog"]; ok {
				prev["skipAccessLog"] = v
			}
			for _, key := range []string{"maxFileSize", "maxLogParamLen", "maxPostSize", "lvlLogger"} {
				if v, ok := current[key]; ok {
					prev[key] = v
				}
			}
			if store, ok := current["sessionStore"].(map[string]any); ok {
				prev["sessionStore"] = store
			}
			if v, ok := current["enableCors"]; ok {
				prev["enableCors"] = v
			}
			if cors, ok := current["cors"]; ok {
				prev["cors"] = cors
			}
			if v, ok := current["enableHelmet"]; ok {
				prev["enableHelmet"] = v
			}
			if helmet, ok := current["helmet"]; ok {
				prev["helmet"] = helmet
			}
		}
		mergedParams := mergeParams(prev, next, paramsInfoFor(section, merged))
		merged["parameter"] = mergedParams
		merged["cct_params"] = mergedParams
	}
	if section == "dbSchedulers" {
		if v, ok := incoming["cl_enable"]; ok {
			merged["cl_enable"] = v
			merged["enable"] = schedulerEnabled(v)
		} else if v, ok := incoming["enable"]; ok {
			merged["enable"] = schedulerEnabled(v)
		}
		if cron := firstMap(incoming, "cv_cron", "cron"); cron != "" {
			merged["cron"] = cron
			merged["cv_cron"] = cron
		}
		if _, fromParams := nextShedLock(paramsIn); !fromParams {
			if lock, ok := incoming["shedlock"]; ok {
				merged["shedlock"] = lock
			}
		}
	}
	if section == "dbContexts" {
		next, _ := paramsIn.(map[string]any)
		if next == nil || next["skipAccessLog"] == nil {
			if v, ok := incoming["skipAccessLog"]; ok {
				merged["skipAccessLog"] = v
			}
		}
		for _, key := range []string{"maxFileSize", "maxLogParamLen", "maxPostSize", "lvlLogger"} {
			if next == nil || next[key] == nil {
				if v, ok := incoming[key]; ok {
					merged[key] = v
				}
			}
		}
		if next == nil || next["sessionStore"] == nil {
			if store, ok := incoming["sessionStore"]; ok {
				merged["sessionStore"] = store
			}
		}
		if next == nil || next["enableCors"] == nil {
			if v, ok := incoming["enableCors"]; ok {
				merged["enableCors"] = v
			}
		}
		if next == nil || next["cors"] == nil {
			if cors, ok := incoming["cors"]; ok {
				merged["cors"] = cors
			}
		}
		if next == nil || next["enableHelmet"] == nil {
			if v, ok := incoming["enableHelmet"]; ok {
				merged["enableHelmet"] = v
			}
		}
		if next == nil || next["helmet"] == nil {
			if helmet, ok := incoming["helmet"]; ok {
				merged["helmet"] = helmet
			}
		}
	}
	return toStore(section, merged)
}

// nextShedLock проверяет, что входящие параметры содержат shedlock.
func nextShedLock(params any) (any, bool) {
	m, ok := params.(map[string]any)
	if !ok {
		return nil, false
	}
	lock, ok := m["shedlock"]
	return lock, ok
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
