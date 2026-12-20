package main

import "share/plugin"

func init() {
	p, ok := Plugin.(*plugin.NullInitPlugin)
	if !ok {
		return
	}
	p.SetParamsInfo(pluginParams)
}

var pluginParams = plugin.ParamsInfo{
	"readinessDataSource": {Name: "Readiness data source", Type: plugin.ParamLongString},
	"livenessDataSource":  {Name: "Liveness data source", Type: plugin.ParamLongString},
	"startupDataSource":   {Name: "Startup data source", Type: plugin.ParamLongString},
}
