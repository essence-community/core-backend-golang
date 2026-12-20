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
	"realmUrl":              {Name: "URL Realm", Type: plugin.ParamString},
	"clientId":              {Name: "Client ID", Type: plugin.ParamString},
	"secret":                {Name: "Secret", Type: plugin.ParamPassword},
	"redirectUri":           {Name: "Redirect Uri", Type: plugin.ParamString},
	"idKey":                 {Name: "Id key", Type: plugin.ParamString, Default: "sub"},
	"keyCloakParamName":     {Name: "KeyCloak param key use front", Type: plugin.ParamString, Default: "jt_keycloak"},
	"isSaveToken":           {Name: "Save token", Type: plugin.ParamBoolean},
	"isEnableRecursiveAuth": {Name: "Recursive auth", Type: plugin.ParamBoolean},
	"grantManagerConfig": {
		Name: "manager",
		Type: plugin.ParamFormNested,
		Childs: plugin.ParamsInfo{
			"realmUrl": {Name: "URL Realm", Type: plugin.ParamString},
		},
	},
	"mapKeyCloakGrant": {
		Name: "Grant map",
		Type: plugin.ParamFormRepeater,
		Childs: plugin.ParamsInfo{
			"role":   {Name: "Role", Type: plugin.ParamString},
			"action": {Name: "Action", Type: plugin.ParamString},
		},
	},
	"mapKeyCloakUserInfo": {
		Name: "User info map",
		Type: plugin.ParamFormRepeater,
		Childs: plugin.ParamsInfo{
			"inKey":  {Name: "In key", Type: plugin.ParamString},
			"outKey": {Name: "Out key", Type: plugin.ParamString},
		},
	},
}
