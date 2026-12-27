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
	"gateUrl":    {Name: "URL шлюза", Type: plugin.ParamString},
	"timeout":    {Name: "Таймаут", Type: plugin.ParamInteger, Default: 660},
	"httpsAgent": {Name: "Настройки https agent", Type: plugin.ParamLongString},
}
