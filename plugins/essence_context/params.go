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
	"enableCache":         {Name: "Кэш", Type: plugin.ParamBoolean},
	"getSysSettings":      {Name: "Наименование запроса настроек", Type: plugin.ParamString},
	"headerPrefixSetting": {Name: "Префикс header параметров", Type: plugin.ParamString},
}
