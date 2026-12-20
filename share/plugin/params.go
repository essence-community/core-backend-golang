package plugin

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Типы полей описания параметров плагина.
const (
	ParamString       = "string"
	ParamBoolean      = "boolean"
	ParamInteger      = "integer"
	ParamNumeric      = "numeric"
	ParamDate         = "date"
	ParamPassword     = "password"
	ParamLongString   = "long_string"
	ParamCombo        = "combo"
	ParamFormNested   = "form_nested"
	ParamFormRepeater = "form_repeater"
)

// ParamInfo — одно поле описания параметров.
type ParamInfo struct {
	Name         string
	Type         string
	Required     bool
	Default      any
	Hidden       bool
	Disabled     bool
	Description  string
	HiddenRules  string
	DisabledRules string
	DisplayField string
	ValueField   []map[string]string
	Records      []map[string]any
	MinValue     *float64
	MaxValue     *float64
	Childs       ParamsInfo
}

// ParamsInfo — описание параметров класса: ключ поля и его свойства.
type ParamsInfo map[string]ParamInfo

// BaseParams возвращает базовое описание типа. Data, event и scheduler без своего описания пусты.
func BaseParams(kind PluginType) ParamsInfo {
	switch kind {
	case ProviderPluginType, AuthProviderPluginType:
		return providerBaseParams()
	case ContextPluginType:
		return contextBaseParams()
	default:
		return ParamsInfo{}
	}
}

// InitParams собирает рабочие значения по описанию. Лишние ключи сохраняются.
func InitParams(conf ParamsInfo, param map[string]any) (map[string]any, error) {
	if param == nil {
		param = map[string]any{}
	}
	result := make(map[string]any, len(param)+len(conf))
	for k, v := range param {
		result[k] = v
	}
	var missing []string
	for key, info := range conf {
		val, ok := param[key]
		if !ok || isEmptyParam(val) {
			if info.Required && isEmptyParam(info.Default) {
				missing = append(missing, key)
				continue
			}
			if !isEmptyParam(info.Default) || info.Default == false || info.Default == 0 {
				result[key] = info.Default
			}
			continue
		}
		result[key] = parseParam(info, val)
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("Not found require params %s", strings.Join(missing, ","))
	}
	return result, nil
}

func isEmptyParam(v any) bool {
	if v == nil {
		return true
	}
	if s, ok := v.(string); ok {
		return s == ""
	}
	return false
}

func parseParam(conf ParamInfo, value any) any {
	switch conf.Type {
	case ParamString, ParamLongString, ParamPassword:
		if conf.Type != ParamPassword {
			if _, ok := value.(map[string]any); ok {
				raw, err := json.Marshal(value)
				if err == nil {
					return string(raw)
				}
			}
		}
		return fmt.Sprint(value)
	case ParamBoolean:
		return parseBool(value)
	case ParamInteger:
		n, _ := strconv.ParseInt(strings.TrimSpace(fmt.Sprint(value)), 10, 64)
		if s, ok := value.(string); ok {
			if f, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
				return int64(f)
			}
		}
		switch nval := value.(type) {
		case int:
			return int64(nval)
		case int64:
			return nval
		case float64:
			return int64(nval)
		case json.Number:
			i, err := nval.Int64()
			if err == nil {
				return i
			}
		}
		return n
	case ParamNumeric:
		switch nval := value.(type) {
		case float64:
			return nval
		case int:
			return float64(nval)
		case int64:
			return float64(nval)
		case json.Number:
			f, err := nval.Float64()
			if err == nil {
				return f
			}
		}
		f, _ := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(value)), 64)
		return f
	case ParamDate:
		if t, ok := value.(time.Time); ok {
			return t
		}
		s := fmt.Sprint(value)
		for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
			if t, err := time.Parse(layout, s); err == nil {
				return t
			}
		}
		return value
	case ParamFormNested:
		obj := nestedMap(value)
		if obj == nil {
			if def, ok := conf.Default.(map[string]any); ok {
				obj = def
			} else {
				obj = map[string]any{}
			}
		}
		out := map[string]any{}
		for key, child := range conf.Childs {
			cv, ok := obj[key]
			if ok && !isEmptyParam(cv) {
				out[key] = parseParam(child, cv)
				continue
			}
			if !isEmptyParam(child.Default) || child.Default == false || child.Default == 0 {
				out[key] = child.Default
			}
		}
		return out
	case ParamFormRepeater:
		arr := nestedSlice(value)
		if arr == nil {
			if def, ok := conf.Default.([]any); ok {
				arr = def
			}
		}
		out := make([]any, 0, len(arr))
		for _, item := range arr {
			row, _ := item.(map[string]any)
			if row == nil {
				row = map[string]any{}
			}
			parsed := map[string]any{}
			for key, child := range conf.Childs {
				cv, ok := row[key]
				if ok && !isEmptyParam(cv) {
					parsed[key] = parseParam(child, cv)
					continue
				}
				if !isEmptyParam(child.Default) || child.Default == false || child.Default == 0 {
					parsed[key] = child.Default
				}
			}
			out = append(out, parsed)
		}
		return out
	default:
		return value
	}
}

func parseBool(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		s := strings.ToLower(strings.TrimSpace(v))
		return s == "true" || s == "1" || s == "yes" || s == "on"
	case int:
		return v != 0
	case int64:
		return v != 0
	case float64:
		return v != 0
	default:
		return value != nil
	}
}

func nestedMap(value any) map[string]any {
	switch v := value.(type) {
	case map[string]any:
		return v
	case string:
		if strings.HasPrefix(strings.TrimSpace(v), "{") {
			var obj map[string]any
			if json.Unmarshal([]byte(v), &obj) == nil {
				return obj
			}
		}
	}
	return nil
}

func nestedSlice(value any) []any {
	switch v := value.(type) {
	case []any:
		return v
	case []map[string]any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = item
		}
		return out
	case string:
		s := strings.TrimSpace(v)
		if strings.HasPrefix(s, "[") {
			var arr []any
			if json.Unmarshal([]byte(s), &arr) == nil {
				return arr
			}
		}
	}
	return nil
}

func loggerCombo() ParamInfo {
	return ParamInfo{
		Name:         "Level logger",
		Type:         ParamCombo,
		DisplayField: "ck_id",
		ValueField:   []map[string]string{{"in": "ck_id"}},
		Records: []map[string]any{
			{"ck_id": "NOTSET"},
			{"ck_id": "VERBOSE"},
			{"ck_id": "DEBUG"},
			{"ck_id": "INFO"},
			{"ck_id": "WARNING"},
			{"ck_id": "ERROR"},
			{"ck_id": "CRITICAL"},
			{"ck_id": "WARN"},
			{"ck_id": "TRACE"},
			{"ck_id": "FATAL"},
		},
	}
}

func providerBaseParams() ParamsInfo {
	return ParamsInfo{
		"defaultNeedSession": {Name: "По умолчанию необходимость авторизации для запросов", Type: ParamBoolean, Default: true},
		"defaultType":        {Name: "По умолчанию тип запроса", Type: ParamInteger, Default: 0},
		"defaultUseMacros":   {Name: "По умолчанию разрешены ли входящие макросы", Type: ParamBoolean, Default: false},
		"needSession":        {Name: "Необходимость авторизации для запросов", Type: ParamBoolean},
		"type":               {Name: "Тип запроса", Type: ParamInteger},
		"useMacros":          {Name: "Разрешены ли входящие макросы", Type: ParamBoolean},
		"lvl_logger":         loggerCombo(),
	}
}

func contextBaseParams() ParamsInfo {
	return ParamsInfo{
		"attachmentType": {Name: "Mimetype file download", Type: ParamString, Default: "attachment"},
		"enableCors":     {Name: "Включаем защиту Cors", Type: ParamBoolean, Default: true},
		"cors": {
			Name:   "cors params",
			Type:   ParamFormNested,
			Hidden: true,
			HiddenRules: "!g_context_cors",
			Default: map[string]any{
				"origin":               "*",
				"methods":              "GET,PUT,POST,DELETE",
				"preflightContinue":    false,
				"optionsSuccessStatus": 200,
			},
			Childs: ParamsInfo{
				"origin":               {Name: "Access-Control-Allow-Origin", Type: ParamString, Default: "*"},
				"methods":              {Name: "Access-Control-Allow-Methods", Type: ParamString, Default: "GET,PUT,POST,DELETE"},
				"allowedHeaders":       {Name: "Access-Control-Allow-Headers", Type: ParamString},
				"exposedHeaders":       {Name: "Access-Control-Expose-Headers", Type: ParamString},
				"credentials":          {Name: "Access-Control-Allow-Credentials", Type: ParamBoolean},
				"maxAge":               {Name: "Access-Control-Max-Age", Type: ParamInteger},
				"preflightContinue":    {Name: "Pass the CORS preflight response to the next handler", Type: ParamBoolean, Default: false},
				"optionsSuccessStatus": {Name: "Success Status", Type: ParamInteger, Default: 200},
			},
		},
		"enableHelmet": {Name: "Включаем защиту helmet", Type: ParamBoolean, Default: true, Description: "Helmet: https://www.npmjs.com/package/helmet"},
		"helmet":       {Name: "Helmet config", Type: ParamLongString, Hidden: true, HiddenRules: "!g_context_helmet", Required: true, Default: "{}"},
		"paramSession": {
			Name: "session params",
			Type: ParamFormNested,
			Childs: ParamsInfo{
				"name":              {Name: "Наименование сессии", Type: ParamString, Required: true, Default: "essence.sid"},
				"proxy":             {Name: "Session proxy", Type: ParamBoolean, Default: true},
				"resave":            {Name: "Session resave", Type: ParamBoolean, Default: false},
				"rolling":           {Name: "Session rolling", Type: ParamBoolean, Default: false},
				"saveUninitialized": {Name: "Session saveUninitialized", Type: ParamBoolean, Default: true},
				"unset": {
					Name: "Session unset", Type: ParamCombo, DisplayField: "ck_id",
					ValueField: []map[string]string{{"in": "ck_id"}},
					Records:    []map[string]any{{"ck_id": "keep"}, {"ck_id": "destroy"}},
					Default:    "keep",
				},
				"typeStore": {
					Name: "Type store", Type: ParamCombo, DisplayField: "ck_id",
					ValueField: []map[string]string{{"in": "ck_id"}},
					Records:    []map[string]any{{"ck_id": "local"}, {"ck_id": "typeorm"}},
					Default:    "local",
				},
			},
		},
		"maxFileSize":    {Name: "Размер файла в байтах", Type: ParamInteger, Default: 10485760},
		"maxLogParamLen": {Name: "Максимальная длина лога", Type: ParamInteger, Default: 2048},
		"maxPostSize":    {Name: "Размер POST в байтах", Type: ParamInteger, Default: 10485760},
		"lvl_logger":     loggerCombo(),
	}
}
