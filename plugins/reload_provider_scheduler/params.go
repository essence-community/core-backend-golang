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
	"providerName": {Name: "Наименование провайдера", Type: plugin.ParamString, Required: true},
	"contextName":  {Name: "Наименование контекста", Type: plugin.ParamString, Required: true},
}
