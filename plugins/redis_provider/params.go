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
	"url":      {Name: "Url", Type: plugin.ParamString, Description: "[redis[s]:]//[[user][:password@]][host][:port][/db-number]"},
	"username": {Name: "Пользователь", Type: plugin.ParamString},
	"password": {Name: "Пароль", Type: plugin.ParamPassword},
	"extra":    {Name: "Доп настройки", Type: plugin.ParamLongString, Default: "{}"},
}
