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
	"adUrl":           {Name: "Урл к ldap", Type: plugin.ParamString, Required: true},
	"adLogin":         {Name: "Логин УЗ доступа к ldap", Type: plugin.ParamString},
	"adPassword":      {Name: "Пароль УЗ доступа к ldap", Type: plugin.ParamPassword},
	"adBaseDN":        {Name: "Начальный уровень поиска в ldap", Type: plugin.ParamString},
	"adDefaultAction": {Name: "Список экшенов по умолчанию", Type: plugin.ParamString},
	"adMapGroups":     {Name: "Мапинг групп и экшенов пользователя", Type: plugin.ParamString},
}
