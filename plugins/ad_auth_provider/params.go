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
	"adUrl":      {Name: "Урл к ldap", Type: plugin.ParamString, Required: true, Description: "Пример: ldap://dc.domain.com"},
	"adLogin":    {Name: "Логин УЗ доступа к ldap", Type: plugin.ParamString, Required: true},
	"adPassword": {Name: "Пароль УЗ доступа к ldap", Type: plugin.ParamPassword, Required: true},
	"adBaseDN":   {Name: "Начальный уровень поиска в ldap", Type: plugin.ParamString},
	"adMapGroups": {
		Name: "Мапинг групп и экшенов пользователя",
		Type: plugin.ParamFormRepeater,
		Childs: plugin.ParamsInfo{
			"group":  {Name: "Group", Type: plugin.ParamString, Required: true},
			"action": {Name: "Action", Type: plugin.ParamString, Required: true},
		},
	},
	"adMapUserAttr": {
		Name: "Мапинг атрибутов пользователя",
		Type: plugin.ParamFormRepeater,
		Childs: plugin.ParamsInfo{
			"inKey":  {Name: "In key", Type: plugin.ParamString},
			"outKey": {Name: "Out key", Type: plugin.ParamString},
		},
	},
}
