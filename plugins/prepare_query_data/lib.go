package main

import (
	"fmt"
	"regexp"
	"share"
	"share/db"
	"share/plugin"
	"share/utils"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/phuslu/log"
)

type IPlugin struct{}

var Plugin = NewPluginInit()

// InitAuthProviderPlugin implements plugin.PluginInit.
func (p IPlugin) InitAuthProviderPlugin(name string, param *share.Config) (plugin.AuthProviderPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// InitContextPlugin implements plugin.PluginInit.
func (p IPlugin) InitContextPlugin(name string, param *share.Config) (plugin.ContextPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// InitDataPlugin implements plugin.PluginInit.
func (p IPlugin) InitDataPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	return NewPlugin(name, param)
}

// InitProviderPlugin implements plugin.PluginInit.
func (p IPlugin) InitProviderPlugin(name string, param *share.Config) (plugin.ProviderPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// Name implements plugin.PluginInit.
func (p IPlugin) Name() string {
	return "prepare_query"
}

// PluginType implements plugin.PluginInit.
func (p IPlugin) PluginType() plugin.PluginType {
	return plugin.DataPluginType
}

func NewPluginInit() plugin.PluginInit {
	return IPlugin{}
}

type DataPlugin struct {
	name  string
	param *share.Config
}

var (
	MATCH_FETCH    = regexp.MustCompile(`&FETCH`)
	MATCH_OFFSET   = regexp.MustCompile(`&OFFSET`)
	MATCH_SORT     = regexp.MustCompile(`&SORT`)
	MATCH_FILTER   = regexp.MustCompile(`&FILTER`)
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

func isNotExist(param *utils.ValueFlatMap, keys []string, key string) bool {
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
		case map[string]any, map[string]utils.Value, utils.ValueFlatMap:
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

// AfterInitQueryPerform implements plugin.DataPlugin.
func (d *DataPlugin) AfterInitQueryPerform(context *plugin.Context) share.ProcessError {
	jsonobj, ok := context.Params[share.JSON_PARAM]
	logger := context.Logger
	logger.Context = log.NewContext(nil).Context(context.Logger.Context).Str("data_plugin", d.name).Value()
	if !ok {
		jsonobj = "{}"
	}
	jsonstr, ok := jsonobj.(string)
	if !ok {
		jsonstr = "{}"
	}
	json := utils.NewValueFlatMap()
	json.LoadJsonString(jsonstr)
	if val, ok := json.GetInt("filter.jn_fetch"); ok {
		logger.Trace().Msgf("Fetch %v", val)
		context.Query.HandleMacro(MATCH_FETCH, strconv.Itoa(val))
	} else {
		context.Query.HandleMacro(MATCH_FETCH, "1000")
	}
	if val, ok := json.GetInt("filter.jn_offset"); ok {
		logger.Trace().Msgf("Offset %v", val)
		context.Query.HandleMacro(MATCH_OFFSET, strconv.Itoa(val))
	} else {
		context.Query.HandleMacro(MATCH_OFFSET, "0")
	}
	filter := ""
	if arr, ok := json.GetValueFlatMapArray("filter.jl_filter"); ok {
		logger.Trace().Msgf("Filter param %v", arr)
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
	logger.Trace().Msgf("Filter %v", filter)
	context.Query.HandleMacro(MATCH_FILTER, filter)

	sort := ""
	if arr, ok := json.GetValueFlatMapArray("filter.jl_sort"); ok {
		logger.Trace().Msgf("Sort param %v", arr)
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
	logger.Trace().Msgf("Sort %v", sort)
	context.Query.HandleMacro(MATCH_SORT, sort)

	for _, matches := range PATTERN_FILTER.FindAllStringSubmatch(context.Query.GetBody(), -1) {
		if len(matches) < 2 {
			continue
		}
		if match := matches[1]; match != "" {
			logger.Trace().Msgf("Match %v", match)
			keys := strings.Split(match, ".")
			if isNotExist(json, keys[1:], keys[0]) {
				logger.Trace().Msgf("Delete %v", match)
				context.Query.HandleMacro(regexp.MustCompile(`\/\x2a##`+match+`[\s\S]*?`+match+`##\x2a\/`), "")
			}
		}
	}

	return nil
}

// AfterQueryExecutePerform implements plugin.DataPlugin.
func (d *DataPlugin) AfterQueryExecutePerform(context *plugin.Context, result *share.Result) (*share.Result, share.ProcessError) {
	return nil, nil
}

// BeforeInitQueryPerform implements plugin.DataPlugin.
func (d *DataPlugin) BeforeInitQueryPerform(context *plugin.Context) share.ProcessError {
	return nil
}

// BeforeQueryExecutePerform implements plugin.DataPlugin.
func (d *DataPlugin) BeforeQueryExecutePerform(context *plugin.Context) (*share.Result, share.ProcessError) {
	return nil, nil
}

// BeforeSession implements plugin.DataPlugin.
func (d *DataPlugin) BeforeSession(context *plugin.Context) (*share.Session, share.ProcessError) {
	return nil, nil
}

// Destroy implements plugin.DataPlugin.
func (d *DataPlugin) Destroy() error {
	return nil
}

// HandleError implements plugin.DataPlugin.
func (d *DataPlugin) HandleError(context *plugin.Context, err share.ProcessError) (*share.Result, share.ProcessError) {
	return nil, nil
}

// Init implements plugin.DataPlugin.
func (d *DataPlugin) Init(reload bool) error {
	return nil
}

// Name implements plugin.DataPlugin.
func (d *DataPlugin) Name() string {
	return d.name
}

func NewPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	pl := DataPlugin{
		name:  name,
		param: param,
	}
	return &pl, nil
}
