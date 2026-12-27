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
	Name          string
	Type          string
	Required      bool
	Default       any
	Hidden        bool
	Disabled      bool
	Description   string
	HiddenRules   string
	DisabledRules string
	DisplayField  string
	ValueField    []map[string]string
	Records       []map[string]any
	MinValue      *float64
	MaxValue      *float64
	Childs        ParamsInfo
}

// ParamsInfo — описание параметров класса: ключ поля и его свойства.
type ParamsInfo map[string]ParamInfo

// BaseParams возвращает базовое описание типа. Data и event без своего описания пусты.
// Context включает поля записи sessionStore, skipAccessLog, helmet, cors, лимиты и lvlLogger.
// Scheduler без своего описания отдаёт поля shedlock.
func BaseParams(kind PluginType) ParamsInfo {
	switch kind {
	case ProviderPluginType, AuthProviderPluginType:
		return providerBaseParams()
	case ContextPluginType:
		return contextBaseParams()
	case SchedulerPluginType:
		return schedulerBaseParams()
	default:
		return ParamsInfo{}
	}
}

// withSchedulerParams копирует описание класса и добавляет shedlock, если его ещё нет.
func withSchedulerParams(info ParamsInfo) ParamsInfo {
	return mergeParamsInfo(info, schedulerBaseParams())
}

// withContextParams копирует описание класса и добавляет поля записи context.
func withContextParams(info ParamsInfo) ParamsInfo {
	return mergeParamsInfo(info, contextRecordParams())
}

// mergeParamsInfo копирует описание и добавляет недостающие ключи.
func mergeParamsInfo(info, extra ParamsInfo) ParamsInfo {
	out := ParamsInfo{}
	for key, item := range info {
		out[key] = item
	}
	for key, item := range extra {
		if _, ok := out[key]; !ok {
			out[key] = item
		}
	}
	return out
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
		"lvlLogger": loggerCombo(),
	}
}

func contextBaseParams() ParamsInfo {
	return contextRecordParams()
}

// helmetParams описывает опции Helmet 8 для формы context.
func helmetParams() ParamInfo {
	return ParamInfo{
		Name:        "Helmet config",
		Type:        ParamFormNested,
		Hidden:      true,
		HiddenRules: "!g_context_helmet",
		Description: "Default: https://github.com/helmetjs/helmet",
		Childs: ParamsInfo{
			"contentSecurityPolicy": {
				Name: "Content-Security-Policy", Type: ParamFormNested,
				Childs: ParamsInfo{
					"enable":      {Name: "Включить", Type: ParamBoolean, Default: true},
					"reportOnly":  {Name: "Report-Only", Type: ParamBoolean, Default: false},
					"useDefaults": {Name: "Директивы по умолчанию", Type: ParamBoolean, Default: true},
					"directives": {
						Name: "Directives", Type: ParamFormNested,
						Childs: ParamsInfo{
							"defaultSrc":              cspSource("default-src"),
							"baseUri":                 cspSource("base-uri"),
							"childSrc":                cspSource("child-src"),
							"connectSrc":              cspSource("connect-src"),
							"fontSrc":                 cspSource("font-src"),
							"formAction":              cspSource("form-action"),
							"frameAncestors":          cspSource("frame-ancestors"),
							"frameSrc":                cspSource("frame-src"),
							"imgSrc":                  cspSource("img-src"),
							"manifestSrc":             cspSource("manifest-src"),
							"mediaSrc":                cspSource("media-src"),
							"objectSrc":               cspSource("object-src"),
							"scriptSrc":               cspSource("script-src"),
							"scriptSrcAttr":           cspSource("script-src-attr"),
							"scriptSrcElem":           cspSource("script-src-elem"),
							"styleSrc":                cspSource("style-src"),
							"styleSrcAttr":            cspSource("style-src-attr"),
							"styleSrcElem":            cspSource("style-src-elem"),
							"workerSrc":               cspSource("worker-src"),
							"sandbox":                 cspSource("sandbox"),
							"reportTo":                cspSource("report-to"),
							"upgradeInsecureRequests": {Name: "upgrade-insecure-requests", Type: ParamBoolean, Default: true},
						},
					},
				},
			},
			"crossOriginEmbedderPolicy": {
				Name: "Cross-Origin-Embedder-Policy", Type: ParamFormNested,
				Childs: ParamsInfo{
					"enable": {Name: "Включить", Type: ParamBoolean, Default: false},
					"policy": helmetCombo("policy", "require-corp", "require-corp", "credentialless", "unsafe-none"),
				},
			},
			"crossOriginOpenerPolicy": {
				Name: "Cross-Origin-Opener-Policy", Type: ParamFormNested,
				Childs: ParamsInfo{
					"enable": {Name: "Включить", Type: ParamBoolean, Default: true},
					"policy": helmetCombo("policy", "same-origin", "same-origin", "same-origin-allow-popups", "noopener-allow-popups", "unsafe-none"),
				},
			},
			"crossOriginResourcePolicy": {
				Name: "Cross-Origin-Resource-Policy", Type: ParamFormNested,
				Childs: ParamsInfo{
					"enable": {Name: "Включить", Type: ParamBoolean, Default: true},
					"policy": helmetCombo("policy", "same-origin", "same-origin", "same-site", "cross-origin"),
				},
			},
			"originAgentCluster": {Name: "Origin-Agent-Cluster", Type: ParamBoolean, Default: true},
			"referrerPolicy": {
				Name: "Referrer-Policy", Type: ParamFormNested,
				Childs: ParamsInfo{
					"enable": {Name: "Включить", Type: ParamBoolean, Default: true},
					"policy": helmetCombo("policy", "no-referrer", "no-referrer", "no-referrer-when-downgrade", "same-origin", "origin", "strict-origin", "origin-when-cross-origin", "strict-origin-when-cross-origin", "unsafe-url"),
				},
			},
			"strictTransportSecurity": {
				Name: "Strict-Transport-Security", Type: ParamFormNested,
				Childs: ParamsInfo{
					"enable":            {Name: "Включить", Type: ParamBoolean, Default: true},
					"maxAge":            {Name: "maxAge", Type: ParamInteger, Default: 31536000},
					"includeSubDomains": {Name: "includeSubDomains", Type: ParamBoolean, Default: true},
					"preload":           {Name: "preload", Type: ParamBoolean, Default: false},
				},
			},
			"xContentTypeOptions": {Name: "X-Content-Type-Options", Type: ParamBoolean, Default: true},
			"xDnsPrefetchControl": {
				Name: "X-DNS-Prefetch-Control", Type: ParamFormNested,
				Childs: ParamsInfo{
					"enable": {Name: "Включить", Type: ParamBoolean, Default: true},
					"allow":  {Name: "allow", Type: ParamBoolean, Default: false},
				},
			},
			"xDownloadOptions": {Name: "X-Download-Options", Type: ParamBoolean, Default: true},
			"xFrameOptions": {
				Name: "X-Frame-Options", Type: ParamFormNested,
				Childs: ParamsInfo{
					"enable": {Name: "Включить", Type: ParamBoolean, Default: true},
					"action": helmetCombo("action", "sameorigin", "deny", "sameorigin"),
				},
			},
			"xPermittedCrossDomainPolicies": {
				Name: "X-Permitted-Cross-Domain-Policies", Type: ParamFormNested,
				Childs: ParamsInfo{
					"enable":            {Name: "Включить", Type: ParamBoolean, Default: true},
					"permittedPolicies": helmetCombo("permittedPolicies", "none", "none", "master-only", "by-content-type", "all"),
				},
			},
			"xPoweredBy":     {Name: "Скрыть X-Powered-By", Type: ParamBoolean, Default: true},
			"xXssProtection": {Name: "X-XSS-Protection", Type: ParamBoolean, Default: true},
		},
	}
}

// cspSource описывает список источников директивы CSP.
func cspSource(name string) ParamInfo {
	return ParamInfo{Name: name, Type: ParamLongString, Description: "Источники через пробел"}
}

// helmetCombo описывает допустимые значения опции Helmet.
func helmetCombo(name, def string, values ...string) ParamInfo {
	records := make([]map[string]any, 0, len(values))
	for _, value := range values {
		records = append(records, map[string]any{"ck_id": value})
	}
	return ParamInfo{
		Name: name, Type: ParamCombo, DisplayField: "ck_id",
		ValueField: []map[string]string{{"in": "ck_id"}},
		Records:    records, Default: def,
	}
}

// corsParams описывает параметры CORS для формы context.
func corsParams() ParamInfo {
	return ParamInfo{
		Name:        "cors params",
		Type:        ParamFormNested,
		Hidden:      true,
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
	}
}

// contextRecordParams описывает поля записи context: sessionStore, skipAccessLog, helmet, cors, лимиты и lvlLogger.
func contextRecordParams() ParamsInfo {
	return ParamsInfo{
		"skipAccessLog":  {Name: "Не писать access log", Type: ParamBoolean, Default: false},
		"maxFileSize":    {Name: "Размер файла в байтах", Type: ParamInteger, Default: 10485760},
		"maxLogParamLen": {Name: "Максимальная длина лога", Type: ParamInteger, Default: 2048},
		"maxPostSize":    {Name: "Размер POST в байтах", Type: ParamInteger, Default: 10485760},
		"lvlLogger":      loggerCombo(),
		"enableCors":     {Name: "Включаем защиту Cors", Type: ParamBoolean, Default: true},
		"cors":           corsParams(),
		"enableHelmet":   {Name: "Включаем защиту helmet", Type: ParamBoolean, Default: true, Description: "Helmet: https://www.npmjs.com/package/helmet"},
		"helmet":         helmetParams(),
		"sessionStore": {
			Name: "Хранилище сессий",
			Type: ParamFormNested,
			Childs: ParamsInfo{
				"plugin": {Name: "Плагин хранилища", Type: ParamString, Description: "database — сессии в Postgres, иначе память"},
				"secret": {Name: "Секрет cookie", Type: ParamPassword},
				"db": {
					Name: "Источник данных",
					Type: ParamFormNested,
					Childs: ParamsInfo{
						"dataSource": {Name: "Имя источника сессий", Type: ParamString},
					},
				},
				"cookie": {
					Name: "Cookie",
					Type: ParamFormNested,
					Childs: ParamsInfo{
						"name":        {Name: "Имя cookie", Type: ParamString, Default: "essence.sid"},
						"path":        {Name: "Path", Type: ParamString},
						"domain":      {Name: "Domain", Type: ParamString},
						"maxAge":      {Name: "Max-Age", Type: ParamInteger},
						"secure":      {Name: "Secure", Type: ParamBoolean},
						"httpOnly":    {Name: "HttpOnly", Type: ParamBoolean, Default: true},
						"partitioned": {Name: "Partitioned", Type: ParamBoolean},
						"sameSite": {
							Name: "SameSite", Type: ParamCombo, DisplayField: "ck_id",
							ValueField: []map[string]string{{"in": "ck_id"}},
							Records:    []map[string]any{{"ck_id": "LAX"}, {"ck_id": "STRICT"}, {"ck_id": "NONE"}},
						},
					},
				},
			},
		},
	}
}

// schedulerBaseParams описывает блокировку задания на записи scheduler.
func schedulerBaseParams() ParamsInfo {
	return ParamsInfo{
		"shedlock": {
			Name: "Блокировка задания",
			Type: ParamFormNested,
			Childs: ParamsInfo{
				"db": {
					Name: "Источник данных",
					Type: ParamFormNested,
					Childs: ParamsInfo{
						"dataSource": {Name: "Имя источника Postgres", Type: ParamString},
					},
				},
				"table":        {Name: "Таблица блокировок", Type: ParamString},
				"idField":      {Name: "Колонка идентификатора", Type: ParamString, Description: "Колонка должна быть UNIQUE"},
				"hostField":    {Name: "Колонка хоста", Type: ParamString},
				"dateField":    {Name: "Колонка времени захвата", Type: ParamString},
				"lockInterval": {Name: "Срок блокировки", Type: ParamString, Default: "5m", Description: "Длительность Go, пусто — 5m"},
			},
		},
	}
}
