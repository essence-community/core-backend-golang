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
	"realmUrl":    {Name: "URL Realm", Type: plugin.ParamString},
	"clientId":    {Name: "Client ID", Type: plugin.ParamString},
	"secret":      {Name: "Secret", Type: plugin.ParamPassword},
	"redirectUrl": {Name: "Redirect Url", Type: plugin.ParamString},
	"idKey":       {Name: "Id key", Type: plugin.ParamString, Default: "sub"},
	"mapKeyCloakGrant": {
		Name: "Grant map",
		Type: plugin.ParamFormRepeater,
		Childs: plugin.ParamsInfo{
			"role":   {Name: "Role", Type: plugin.ParamString},
			"action": {Name: "Action", Type: plugin.ParamString},
		},
	},
}
