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
	"jsonField":    {Name: "Поле JSON", Type: plugin.ParamString, Default: "json"},
	"fetchPath":    {Name: "Путь fetch", Type: plugin.ParamString, Default: "filter.jn_fetch"},
	"offsetPath":   {Name: "Путь offset", Type: plugin.ParamString, Default: "filter.jn_offset"},
	"filterPath":   {Name: "Путь фильтра", Type: plugin.ParamString, Default: "filter.jl_filter"},
	"orderPath":    {Name: "Путь сортировки", Type: plugin.ParamString, Default: "filter.jl_sort"},
	"enableModify": {Name: "Обработка Modify", Type: plugin.ParamBoolean, Default: true},
	"queryModify":  {Name: "Имя запроса Modify", Type: plugin.ParamString, Default: "MODIFY"},
}
