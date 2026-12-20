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
	"path":         {Name: "Путь", Type: plugin.ParamString},
	"before":       {Name: "До запроса", Type: plugin.ParamBoolean},
	"final":        {Name: "После запроса", Type: plugin.ParamBoolean},
	"politicPath":  {Name: "Путь политики", Type: plugin.ParamString},
	"inputPath":    {Name: "Путь input", Type: plugin.ParamString},
	"dataPath":     {Name: "Путь data", Type: plugin.ParamString},
	"queryPath":    {Name: "Путь query", Type: plugin.ParamString},
	"resultPath":   {Name: "Путь результата", Type: plugin.ParamString},
	"dataDefault":  {Name: "Data по умолчанию", Type: plugin.ParamString},
	"queryDefault": {Name: "Query по умолчанию", Type: plugin.ParamString},
}
