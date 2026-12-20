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
	"columns":             {Name: "Колонки", Type: plugin.ParamString},
	"extractSingleColumn": {Name: "Одна колонка", Type: plugin.ParamBoolean},
}
