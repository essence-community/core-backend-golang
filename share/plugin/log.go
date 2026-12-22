package plugin

import (
	"go.uber.org/zap"
)

// DebugInit пишет debug об инициализации плагина.
func DebugInit(name string, reload bool) {
	zap.L().Debug("init plugin", zap.String("plugin", name), zap.Bool("reload", reload))
}

// DebugPlugin пишет debug о вызове метода плагина без контекста запроса.
func DebugPlugin(name, method string, fields ...zap.Field) {
	all := make([]zap.Field, 0, 2+len(fields))
	all = append(all, zap.String("plugin", name), zap.String("method", method))
	all = append(all, fields...)
	zap.L().Debug("plugin", all...)
}

// DebugRequest пишет debug о вызове метода плагина по запросу.
func DebugRequest(ctx *Context, name, method string, fields ...zap.Field) {
	logger := zap.L()
	query, action := "", ""
	if ctx != nil {
		if ctx.Logger != nil {
			logger = ctx.Logger
		}
		query = ctx.QueryName
		action = ctx.Action.String()
	}
	all := make([]zap.Field, 0, 4+len(fields))
	all = append(all,
		zap.String("plugin", name),
		zap.String("method", method),
		zap.String("query", query),
		zap.String("action", action),
	)
	all = append(all, fields...)
	logger.Debug("plugin", all...)
}
