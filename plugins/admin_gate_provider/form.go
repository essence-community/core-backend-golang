package main

import (
	"encoding/json"
	"fmt"
	"share"
	"share/error_gate"
	"share/plugin"

	"github.com/google/uuid"
)

func loadSetting(ctx *plugin.Context, kind, key string) ([]map[string]any, share.ProcessError) {
	jsonObj, ok := requestJSON(ctx)
	if !ok {
		return nil, error_gate.JSON_PARSE
	}
	master, _ := jsonObj["master"].(map[string]any)
	className := ""
	if master != nil {
		className = fmt.Sprint(master["ck_id"])
		if master["ck_id"] == nil {
			className = ""
		}
	}
	if className == "" {
		return []map[string]any{}, nil
	}
	params := classParams(kind, className)
	base := plugin.ParamsInfo{}
	switch kind {
	case "provider":
		base = plugin.BaseParams(plugin.ProviderPluginType)
	case "context":
		base = plugin.BaseParams(plugin.ContextPluginType)
	}
	merged := plugin.ParamsInfo{}
	for k, v := range params {
		merged[k] = v
	}
	for k, v := range base {
		if _, ok := merged[k]; !ok {
			merged[k] = v
		}
	}
	filter, _ := jsonObj["filter"].(map[string]any)
	recordName := ""
	ckPage := any(nil)
	if filter != nil {
		if filter["cv_name"] != nil {
			recordName = fmt.Sprint(filter["cv_name"])
		}
		ckPage = filter["ck_page"]
	}
	current := map[string]any{}
	if recordName != "" {
		if rec := findRecord(key, recordName); rec != nil {
			current = paramMap(rec)
			if kind == "scheduler" {
				if sub, ok := rec.GetConfig("shedlock"); ok {
					current["shedlock"] = anyMap(sub.GetAllTree())
				}
			}
			if kind == "context" {
				if v, ok := rec.GetBool("skipAccessLog"); ok {
					current["skipAccessLog"] = v
				}
				if v, ok := rec.GetInt("maxFileSize"); ok {
					current["maxFileSize"] = v
				}
				if v, ok := rec.GetInt("maxLogParamLen"); ok {
					current["maxLogParamLen"] = v
				}
				if v, ok := rec.GetInt("maxPostSize"); ok {
					current["maxPostSize"] = v
				}
				if v, ok := rec.GetString("lvlLogger"); ok {
					current["lvlLogger"] = v
				} else if v, ok := rec.GetString("lvl_logger"); ok {
					current["lvlLogger"] = v
				}
				if sub, ok := rec.GetConfig("sessionStore"); ok {
					current["sessionStore"] = anyMap(sub.GetAllTree())
				}
				if v, ok := rec.GetBool("enableCors"); ok {
					current["enableCors"] = v
				}
				if sub, ok := rec.GetConfig("cors"); ok {
					current["cors"] = anyMap(sub.GetAllTree())
				}
				if v, ok := rec.GetBool("enableHelmet"); ok {
					current["enableHelmet"] = v
				}
				if sub, ok := rec.GetConfig("helmet"); ok {
					current["helmet"] = anyMap(sub.GetAllTree())
				} else if raw, ok := current["helmet"].(string); ok {
					var obj map[string]any
					if json.Unmarshal([]byte(raw), &obj) == nil && obj != nil {
						current["helmet"] = obj
					}
				} else if raw, ok := rec.GetString("helmet"); ok {
					var obj map[string]any
					if json.Unmarshal([]byte(raw), &obj) == nil && obj != nil {
						current["helmet"] = obj
					}
				}
			}
		}
	}
	initValue := map[string]any{}
	for name, info := range merged {
		initValue[name] = checkData(name, info, current)
	}
	childs := make([]any, 0, len(merged))
	for name, info := range merged {
		field := createField(name, ckPage, info, current)
		if len(field) > 0 {
			childs = append(childs, field)
		}
	}
	return []map[string]any{{
		"childs":         childs,
		"ck_page":        ckPage,
		"ck_page_object": uuid.NewString(),
		"initvalue":      initValue,
		"defaultvalue":   initValue,
		"column":         "cct_params",
		"contentview":    "vbox",
		"type":           "FORM_NESTED",
	}}, nil
}

func findRecord(key, id string) *share.Config {
	arr, ok := share.GetConfig().GetConfigArray(key)
	if !ok {
		return nil
	}
	for _, conf := range arr {
		if firstString(conf, "ck_id", "name", "id") == id {
			return conf
		}
	}
	return nil
}

func checkData(name string, conf plugin.ParamInfo, params map[string]any) any {
	if params == nil {
		params = map[string]any{}
	}
	switch conf.Type {
	case plugin.ParamPassword:
		if emptyVal(params[name]) {
			return ""
		}
		return passwordMask
	case plugin.ParamFormNested:
		src, _ := params[name].(map[string]any)
		if src == nil {
			src, _ = conf.Default.(map[string]any)
		}
		out := map[string]any{}
		for key, child := range conf.Childs {
			out[key] = checkData(key, child, src)
		}
		return out
	case plugin.ParamBoolean:
		if emptyVal(params[name]) {
			if emptyVal(conf.Default) {
				return nil
			}
			return boolInt(conf.Default)
		}
		return boolInt(params[name])
	default:
		if emptyVal(params[name]) {
			return conf.Default
		}
		if conf.Type == plugin.ParamString || conf.Type == plugin.ParamLongString {
			if _, ok := params[name].(map[string]any); ok {
				raw, _ := json.Marshal(params[name])
				return string(raw)
			}
		}
		return params[name]
	}
}

func createField(name string, ckPage any, conf plugin.ParamInfo, params map[string]any) map[string]any {
	field := map[string]any{
		"ck_page":        ckPage,
		"ck_page_object": uuid.NewString(),
		"hiddenrules":    conf.HiddenRules,
		"disabledrules":  conf.DisabledRules,
		"column":         name,
		"disabled":       conf.Disabled,
		"hidden":         conf.Hidden,
		"cv_displayed":   conf.Name,
		"info":           conf.Description,
		"required":       conf.Required,
	}
	switch conf.Type {
	case plugin.ParamString, plugin.ParamLongString:
		val := checkData(name, conf, params)
		field["initvalue"] = val
		field["defaultvalue"] = val
		field["type"] = "IFIELD"
		if conf.Type == plugin.ParamLongString {
			field["datatype"] = "textarea"
		} else {
			field["datatype"] = "text"
		}
	case plugin.ParamPassword:
		val := checkData(name, conf, params)
		field["datatype"] = "password"
		field["initvalue"] = val
		field["defaultvalue"] = val
		field["type"] = "IFIELD"
	case plugin.ParamInteger, plugin.ParamNumeric:
		val := checkData(name, conf, params)
		field["datatype"] = "integer"
		field["initvalue"] = val
		field["defaultvalue"] = val
		field["type"] = "IFIELD"
		field["maxvalue"] = conf.MaxValue
		field["minvalue"] = conf.MinValue
	case plugin.ParamBoolean:
		val := checkData(name, conf, params)
		field["type"] = "IFIELD"
		field["initvalue"] = val
		field["defaultvalue"] = val
		if emptyVal(conf.Default) {
			field["datatype"] = "combo"
			field["displayfield"] = "cv_name"
			field["records"] = []map[string]any{
				{"ck_id": 1, "cv_name": "dacf7ab025c344cb81b700cfcc50e403"},
				{"ck_id": 0, "cv_name": "f0e9877df106481eb257c2c04f8eb039"},
			}
			field["valuefield"] = []map[string]string{{"in": "ck_id"}}
		} else {
			field["datatype"] = "checkbox"
		}
	case plugin.ParamCombo:
		val := checkData(name, conf, params)
		field["datatype"] = "combo"
		field["displayfield"] = conf.DisplayField
		field["valuefield"] = conf.ValueField
		field["records"] = conf.Records
		field["initvalue"] = val
		field["defaultvalue"] = val
		field["type"] = "IFIELD"
	case plugin.ParamFormNested, plugin.ParamFormRepeater:
		src, _ := params[name].(map[string]any)
		childs := make([]any, 0, len(conf.Childs))
		for key, child := range conf.Childs {
			childs = append(childs, createField(key, ckPage, child, src))
		}
		field["childs"] = childs
		if conf.Type == plugin.ParamFormRepeater {
			field["datatype"] = "repeater"
			field["type"] = "IFIELD"
		} else {
			field["type"] = "FORM_NESTED"
		}
	default:
		return map[string]any{}
	}
	return field
}

func emptyVal(v any) bool {
	return v == nil || v == ""
}

func boolInt(v any) int {
	switch n := v.(type) {
	case bool:
		if n {
			return 1
		}
		return 0
	case string:
		if n == "1" || n == "true" || n == "yes" || n == "on" {
			return 1
		}
		return 0
	case int:
		if n != 0 {
			return 1
		}
		return 0
	case float64:
		if n != 0 {
			return 1
		}
		return 0
	default:
		return 0
	}
}
