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
	"defaultGateUrl":       {Name: "URL шлюза", Type: plugin.ParamString},
	"timeout":              {Name: "Таймаут", Type: plugin.ParamInteger, Default: 660},
	"defaultIncludeHeader": {Name: "Копировать заголовки", Type: plugin.ParamString},
	"extraParam":           {Name: "Доп. параметры", Type: plugin.ParamLongString},
	"extraHeaderIn":        {Name: "Доп. заголовки", Type: plugin.ParamLongString},
	"httpsAgent":           {Name: "Настройки https agent", Type: plugin.ParamLongString},
}
