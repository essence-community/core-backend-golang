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
	"proxy":      {Name: "Прокси сервер", Type: plugin.ParamString},
	"timeout":    {Name: "Время ожидания внешнего сервиса", Type: plugin.ParamInteger, Description: "Миллисекунды, пусто — 660000"},
	"httpsAgent": {Name: "Настройки https agent", Type: plugin.ParamLongString},
}
