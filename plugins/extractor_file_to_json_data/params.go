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
	"csvDelimiter": {Name: "Разделитель CSV", Type: plugin.ParamString, Default: ";"},
	"rowSize":      {Name: "Размер пачки", Type: plugin.ParamInteger, Default: 500000},
}
