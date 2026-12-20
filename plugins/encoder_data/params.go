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
	"typeEncode":     {Name: "Тип кодирования", Type: plugin.ParamString},
	"typeEncodePath": {Name: "Путь типа кодирования", Type: plugin.ParamString},
	"path":           {Name: "Путь", Type: plugin.ParamString},
	"before":         {Name: "До запроса", Type: plugin.ParamBoolean, Default: true},
	"final":          {Name: "После запроса", Type: plugin.ParamBoolean},
	"finalPath":      {Name: "Путь результата", Type: plugin.ParamString, Default: "jt_return_form_data.output"},
}
