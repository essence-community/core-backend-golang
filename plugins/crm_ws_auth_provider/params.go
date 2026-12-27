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
	"urlWSDL":               {Name: "URL WSDL", Type: plugin.ParamString},
	"nsiGateUrl":            {Name: "NSI gate URL", Type: plugin.ParamString},
	"urlCrmTemplate":        {Name: "CRM URL template", Type: plugin.ParamString},
	"sessionDuration":       {Name: "Длительность сессии", Type: plugin.ParamInteger, Default: 60},
	"audit":                 {Name: "Audit", Type: plugin.ParamString},
	"system":                {Name: "System", Type: plugin.ParamString},
	"queryAuth":             {Name: "Query auth", Type: plugin.ParamString},
	"queryMetaUsers":        {Name: "Query meta users", Type: plugin.ParamString},
	"queryUsersActions":     {Name: "Query users actions", Type: plugin.ParamString},
	"queryUsersDepartments": {Name: "Query users departments", Type: plugin.ParamString},
	"queryGetCrmUrl":        {Name: "Query CRM URL", Type: plugin.ParamString},
	"queryToken":            {Name: "Query token", Type: plugin.ParamString},
	"httpsAgent":            {Name: "Настройки https agent", Type: plugin.ParamLongString},
}
