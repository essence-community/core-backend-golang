package db

import (
	"encoding/json"
	"share"
	"share/utils"
	"strings"

	"go.uber.org/zap"
)

// traceQuery пишет trace с телом SQL и параметрами, секреты заменяет на ***.
func traceQuery(query string, input *map[string]any) {
	if zap.L().Level() != share.TraceLevel {
		return
	}
	zap.L().Log(share.TraceLevel, "query",
		zap.String("sql", query),
		zap.String("params", hiddenQueryParams(input)),
	)
}

// hiddenQueryParams собирает JSON параметров и прячет ключи из HIDDEN_PARAM, как accessLog.
func hiddenQueryParams(input *map[string]any) string {
	conf := utils.NewValueMap()
	if len(*input) > 0 {
		_ = conf.LoadMap(*input)
	}
	hidden := map[string]struct{}{}
	for _, key := range share.HIDDEN_PARAM {
		hidden[key] = struct{}{}
		if _, ok := conf.Get(key); ok {
			conf.Set(key, "***")
		}
	}
	flat := map[string]any{}
	_ = json.Unmarshal([]byte(conf.GetAllJson()), &flat)
	for key := range flat {
		for name := range hidden {
			if key == name || strings.HasSuffix(key, "."+name) {
				conf.Set(key, "***")
			}
		}
	}
	return conf.GetAllTreeJson()
}
