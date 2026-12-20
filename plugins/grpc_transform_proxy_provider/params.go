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
	"host":            {Name: "Host", Type: plugin.ParamString, Required: true},
	"port":            {Name: "Port", Type: plugin.ParamString, Required: true},
	"typeCredentials": {Name: "Тип учётных данных", Type: plugin.ParamString},
	"privateKey":      {Name: "Private key", Type: plugin.ParamPassword},
	"certChain":       {Name: "Cert chain", Type: plugin.ParamLongString},
	"proto":           {Name: "Proto", Type: plugin.ParamLongString},
	"cacheClient":     {Name: "Кэш клиента", Type: plugin.ParamBoolean, Default: true},
	"timeout":         {Name: "Таймаут", Type: plugin.ParamInteger, Default: 660},
}
