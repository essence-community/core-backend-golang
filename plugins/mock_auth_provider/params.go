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
	"users": {
		Name: "Пользователи",
		Type: plugin.ParamFormRepeater,
		Childs: plugin.ParamsInfo{
			"id":       {Name: "Id", Type: plugin.ParamString},
			"login":    {Name: "Логин", Type: plugin.ParamString},
			"password": {Name: "Пароль", Type: plugin.ParamPassword},
			"actions":  {Name: "Действия", Type: plugin.ParamLongString},
		},
	},
}
