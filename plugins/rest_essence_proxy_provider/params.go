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
	"defaultGateUrl":   {Name: "URL шлюза", Type: plugin.ParamString},
	"timeout":          {Name: "Таймаут", Type: plugin.ParamInteger, Default: 660},
	"includeHeaderIn":  {Name: "Заголовки запроса", Type: plugin.ParamString},
	"includeHeaderOut": {Name: "Заголовки ответа", Type: plugin.ParamString},
	"excludeHeaderOut": {Name: "Исключить заголовки ответа", Type: plugin.ParamString},
	"proxy":            {Name: "Прокси", Type: plugin.ParamString},
	"httpsAgent":       {Name: "HTTPS agent", Type: plugin.ParamLongString},
}
