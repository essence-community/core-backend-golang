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
	"authProvider": {Name: "Провайдер авторизации", Type: plugin.ParamString},
	"timeoutTimer": {Name: "Время опроса сервера в сек", Type: plugin.ParamInteger, Default: 5},
}
