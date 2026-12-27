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
	"urlReceiver":       {Name: "URL receiver", Type: plugin.ParamString},
	"prefixPath":        {Name: "Prefix path", Type: plugin.ParamString},
	"queryNotification": {Name: "Query notification", Type: plugin.ParamString},
	"callBackUrl":       {Name: "Callback URL", Type: plugin.ParamString},
	"exportUrl":         {Name: "Export URL", Type: plugin.ParamString},
	"maxExcelRows":      {Name: "Max excel rows", Type: plugin.ParamInteger, Default: 50000},
	"httpsAgent":        {Name: "Настройки https agent", Type: plugin.ParamLongString},
}
