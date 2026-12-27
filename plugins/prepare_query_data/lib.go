package main

import (
	"regexp"
	"share"
	"share/db"
	"share/plugin"
	"share/utils"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
)

var Plugin = plugin.NewNullInitDataPlugin("prepare_query", NewPlugin)

type DataPlugin struct {
	plugin.DataPlugin
	name         string
	param        *share.Config
	jsonField    string
	fetchPath    string
	offsetPath   string
	filterPath   string
	orderPath    string
	enableModify bool
	queryModify  string
}

var (
	MATCH_FETCH    = regexp.MustCompile(`&FETCH`)
	MATCH_OFFSET   = regexp.MustCompile(`&OFFSET`)
	MATCH_SORT     = regexp.MustCompile(`&SORT`)
	MATCH_FILTER   = regexp.MustCompile(`&FILTER`)
	MATCH_SCHEMA   = regexp.MustCompile(`&SCHEMA`)
	CHECK_PROPERTY = regexp.MustCompile(`^[A-z0-9_$]{2,30}$`)
	PATTERN_FILTER = regexp.MustCompile(`\/\x2a##([^\x2a]+)`)
	NULL_OPERATOR  = []string{"null", "is null", "notnull", "not null", "is not null"}
	DIRECTIONS     = []string{"DESC", "ASC"}
)

const FILTER_PREFIX = "cf_filter_"

/**
 * Функция преобразования даты в оракле
 * @param name
 * @param format
 */
func dateTruncOracle(name string, format string) string {
	switch format {
	case "1":
		return `trunc(` + name + `, 'YEAR')`
	case "2":
		return `trunc(` + name + `, 'MONTH')`
	case "3":
		return `trunc(` + name + `, 'DDD')`
	case "4":
		return `trunc(` + name + `, 'HH')`
	case "5":
		return `trunc(` + name + `, 'MI')`
	case "6":
		return `cast(` + name + ` as date)`
	default:
		return `trunc(` + name + `, 'DDD')`
	}
}

/**
 * Функция преобразования даты в потгрес
 * @param name
 * @param format
 */
func dateTruncPostgreSQL(name string, format string) string {
	switch format {
	case "1":
		return `date_trunc('year', (` + name + `)::timestamp)`
	case "2":
		return `date_trunc('month', (` + name + `)::timestamp)`
	case "3":
		return `date_trunc('day', (` + name + `):timestamp)`
	case "4":
		return `date_trunc('hour', (` + name + `)::timestamp)`
	case "5":
		return `date_trunc('minute', (` + name + `)::timestamp)`
	case "6":
		return `date_trunc('second', (` + name + `)::timestamp)`
	default:
		return `date_trunc('day', (` + name + `)::timestamp)`
	}
}

func isNotExist(param *utils.ValueMap, keys []string, key string) bool {
	var first string
	var nextKeys []string
	if len(keys) > 0 {
		first = keys[0]
		nextKeys = keys[1:]
	} else {
		first = ""
		nextKeys = make([]string, 0)
	}

	if obj, ok := param.Get(key); ok {
		switch val := obj.(type) {
		case map[string]any, map[string]utils.Value, utils.ValueMap:
			return isNotExist(param, nextKeys, key+"."+first)
		case []any:
			if len(val) == 0 {
				return true
			} else {
				return isNotExist(param, nextKeys, key+"["+first+"]")
			}
		case []utils.Value:
			if len(val) == 0 {
				return true
			} else {
				return isNotExist(param, nextKeys, key+"["+first+"]")
			}
		case string:
			if val == "" {
				return true
			} else {
				return false
			}
		case nil:
			return true
		default:
			return false
		}
	} else {
		return true
	}
}

func (d *DataPlugin) applyModify(context *plugin.Context) {
	conn := context.Query.GetConnection()
	if !d.enableModify || d.queryModify != context.QueryName || conn == nil {
		return
	}
	switch (*conn).GetType() {
	case db.PostgresType:
		context.Query.HandleMacro(regexp.MustCompile(`[\s\S]*`), "select "+context.Query.GetBody()+"(:sess_ck_id, :sess_session, :json) as result")
		return
	case db.OracleType:
		context.Query.HandleMacro(regexp.MustCompile(`[\s\S]*`), "begin\n"+
			":result := "+context.Query.GetBody()+"(:sess_ck_id, :sess_session, :json);\n"+
			"end;")
		return
	}
}

// AfterInitQueryPerform implements plugin.DataPlugin.
func (d *DataPlugin) AfterInitQueryPerform(context *plugin.Context) share.ProcessError {
	plugin.DebugRequest(context, d.Name(), "AfterInitQueryPerform")
	logger := context.Logger.With(zap.String("data_plugin", d.name))
	param := utils.NewValueMapDisabledFormattedWithAnyData(context.Params)
	json, ok := param.GetValueMap(d.jsonField)
	if !ok {
		logger.Log(share.TraceLevel, "Not found json param")
		json = utils.NewValueMap()
	}

	if val, ok := json.GetInt(d.fetchPath); ok {
		logger.Log(share.TraceLevel, "Fetch", zap.Int("value", val))
		context.Query.HandleMacro(MATCH_FETCH, strconv.Itoa(val))
	} else {
		context.Query.HandleMacro(MATCH_FETCH, "1000")
	}
	if val, ok := json.GetInt(d.offsetPath); ok {
		logger.Log(share.TraceLevel, "Offset", zap.Int("value", val))
		context.Query.HandleMacro(MATCH_OFFSET, strconv.Itoa(val))
	} else {
		context.Query.HandleMacro(MATCH_OFFSET, "0")
	}
	if conn := context.Query.GetConnection(); conn != nil {
		if schema := (*conn).GetSchema(); schema != nil {
			context.Query.HandleMacro(MATCH_SCHEMA, *schema)
		}
	}
	filter := ""
	if arr, ok := json.GetValueMapArray(d.filterPath); ok {
		logger.Log(share.TraceLevel, "Filter param", zap.Any("filter", arr))
		ind := 0
		for _, conf := range arr {
			property, ok := conf.GetString("property")
			if !ok || property == "" || !CHECK_PROPERTY.MatchString(property) {
				continue
			}
			operator, ok := conf.GetString("operator")
			if !ok || operator == "" {
				continue
			}
			value, _ := conf.Get("value")
			if !ok {
				continue
			}
			if value == nil && !slices.Contains(NULL_OPERATOR, operator) {
				continue
			}
			conn := context.Query.GetConnection()
			datatype, _ := conf.GetString("datatype")
			format, _ := conf.GetString("format")
			key := FILTER_PREFIX + strconv.Itoa(ind)
			nmColumn := strings.ToUpper(property)
			param := ":" + key
			switch operator {
			case "gt", ">":
				switch value.(type) {
				case time.Time:
					operator = ">="
				case string:
					if datatype == "date" || strings.HasPrefix(nmColumn, "CD_") || strings.HasPrefix(nmColumn, "DT_") {
						operator = ">="
					} else {
						operator = ">"
					}
				default:
					operator = ">"
				}
			case "ge", ">=":
				operator = ">="
			case "lt", "<":
				switch value.(type) {
				case time.Time:
					operator = "<="
				case string:
					if datatype == "date" || strings.HasPrefix(nmColumn, "CD_") || strings.HasPrefix(nmColumn, "DT_") {
						operator = "<="
					} else {
						operator = "<"
					}
				default:
					operator = "<"
				}
			case "le", "<=":
				operator = "<="
			case "eq", "=":
				operator = "="
			case "ne", "<>", "!=":
				operator = "<>"
			case "like", "~":
				switch val := value.(type) {
				case string:
					if len(val) == 0 {
						continue
					}
					nmColumn = "UPPER(" + nmColumn + ")"
					param = "'%' || UPPER(" + param + ") || '%'"
				default:
					continue
				}
				operator = "like"
			case "not like", "notlike", "!~", "nl":
				switch val := value.(type) {
				case string:
					if len(val) == 0 {
						continue
					}
					nmColumn = "UPPER(" + nmColumn + ")"
					param = "'%' || UPPER(" + param + ") || '%'"
				default:
					continue
				}
				operator = "not like"
			case "null", "is null":
				operator = "is"
				param = "null"
			case "notnull", "not null", "is not null":
				operator = "is"
				param = "not null"
			case "in", "not in", "notin":
				if operator == "notin" {
					operator = "not in"
				}
				switch val := value.(type) {
				case []any:
					if len(val) == 0 {
						continue
					}
					attr := ""
					for i := range val {
						attr += "," + key + "_" + strconv.Itoa(i)
					}
					param = "(" + attr[1:] + ")"
				default:
					continue
				}
			default:
				continue
			}
			switch val := value.(type) {
			case string:
				if datatype == "date" ||
					strings.HasPrefix(nmColumn, "CD_") ||
					strings.HasPrefix(nmColumn, "DT_") {
					if v, ok := context.StringToDate(val); ok {
						(*context.Query.GetInput())[key] = v
					} else {
						(*context.Query.GetInput())[key] = val
					}
				} else {
					(*context.Query.GetInput())[key] = val
				}
			case []any:
				for i := range val {
					(*context.Query.GetInput())[key+"_"+strconv.Itoa(i)] = val
				}
			default:
				(*context.Query.GetInput())[key] = val
			}
			if !slices.Contains(NULL_OPERATOR, param) && datatype == "date" && conn != nil {
				switch (*conn).GetType() {
				case db.PostgresType:
					nmColumn = dateTruncPostgreSQL(nmColumn, format)
					param = dateTruncPostgreSQL(param, format)
				case db.OracleType:
					nmColumn = dateTruncOracle(nmColumn, format)
					param = dateTruncOracle(param, format)
				}
			}
			if ind > 0 {
				filter += " and " + nmColumn + " " + operator + " " + param
			} else {
				filter += nmColumn + " " + operator + " " + param
			}
			ind += 1
		}
	}

	if len(filter) == 0 {
		filter = "1 = 1"
	}
	logger.Log(share.TraceLevel, "Filter", zap.String("filter", filter))
	context.Query.HandleMacro(MATCH_FILTER, filter)

	sort := ""
	if arr, ok := json.GetValueMapArray(d.orderPath); ok {
		logger.Log(share.TraceLevel, "Sort param", zap.Any("sort", arr))
		ind := 0
		for _, conf := range arr {
			property, ok := conf.GetString("property")
			if !ok || property == "" || !CHECK_PROPERTY.MatchString(property) {
				continue
			}
			direction, ok := conf.GetString("direction")
			direction = strings.ToUpper(direction)
			if !ok || direction == "" || !slices.Contains(DIRECTIONS, direction) {
				continue
			}

			if ind > 0 {
				sort += " ," + property + " " + direction
			} else {
				sort += property + " " + direction
			}
			ind += 1
		}
	}

	if len(sort) == 0 {
		sort = "1 ASC"
	}
	logger.Log(share.TraceLevel, "Sort", zap.String("sort", sort))
	context.Query.HandleMacro(MATCH_SORT, sort)

	for _, matches := range PATTERN_FILTER.FindAllStringSubmatch(context.Query.GetBody(), -1) {
		if len(matches) < 2 {
			continue
		}
		if match := matches[1]; match != "" {
			logger.Log(share.TraceLevel, "Match", zap.String("match", match))
			keys := strings.Split(match, ".")
			if isNotExist(json, keys[1:], keys[0]) {
				logger.Log(share.TraceLevel, "Delete", zap.String("match", match))
				context.Query.HandleMacro(regexp.MustCompile(`\/\x2a##`+match+`[\s\S]*?`+match+`##\x2a\/`), "")
			}
		}
	}

	d.applyModify(context)

	return nil
}

func NewPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	if param == nil {
		param = share.NewConfig()
	}
	jsonField := share.JSON_PARAM
	if val, ok := param.GetString("jsonField"); ok && len(strings.TrimSpace(val)) > 0 {
		jsonField = val
	}
	fetchPath := "filter.jn_fetch"
	if val, ok := param.GetString("fetchPath"); ok && len(strings.TrimSpace(val)) > 0 {
		fetchPath = val
	}
	offsetPath := "filter.jn_offset"
	if val, ok := param.GetString("offsetPath"); ok && len(strings.TrimSpace(val)) > 0 {
		offsetPath = val
	}
	filterPath := "filter.jl_filter"
	if val, ok := param.GetString("filterPath"); ok && len(strings.TrimSpace(val)) > 0 {
		filterPath = val
	}
	orderPath := "filter.jl_sort"
	if val, ok := param.GetString("orderPath"); ok && len(strings.TrimSpace(val)) > 0 {
		orderPath = val
	}
	enableModify := true
	if val, ok := param.GetBool("enableModify"); ok {
		enableModify = val
	}
	queryModify := "MODIFY"
	if val, ok := param.GetString("queryModify"); ok && len(strings.TrimSpace(val)) > 0 {
		queryModify = strings.ToUpper(val)
	}
	pl := DataPlugin{
		DataPlugin:   plugin.NewNullDataPlugin(name, param),
		name:         name,
		param:        param,
		jsonField:    jsonField,
		fetchPath:    fetchPath,
		offsetPath:   offsetPath,
		filterPath:   filterPath,
		orderPath:    orderPath,
		enableModify: enableModify,
		queryModify:  queryModify,
	}
	return &pl, nil
}
