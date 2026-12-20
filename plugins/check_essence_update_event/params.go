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
	"db": {
		Name:     "Источник данных",
		Type:     plugin.ParamFormNested,
		Required: true,
		Childs: plugin.ParamsInfo{
			"dataSource": {Name: "Имя источника данных", Type: plugin.ParamString, Required: true},
		},
	},
	"timeoutTimer": {Name: "Период опроса", Type: plugin.ParamInteger, Default: 5000},
	"enableListen": {Name: "Включаем постоянный слушатель", Type: plugin.ParamBoolean, Default: false},
}
