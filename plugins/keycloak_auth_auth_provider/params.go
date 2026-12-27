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
	"redirectUrl":           {Name: "Redirect Url", Type: plugin.ParamString},
	"idKey":                 {Name: "Id key", Type: plugin.ParamString, Default: "sub"},
	"keyCloakParamName":     {Name: "KeyCloak param key use front", Type: plugin.ParamString, Default: "jt_keycloak"},
	"isSaveToken":           {Name: "Save token", Type: plugin.ParamBoolean},
	"isEnableRecursiveAuth": {Name: "Recursive auth", Type: plugin.ParamBoolean},
	"disableRecursiveAuth":  {Name: "Disable recursive auth", Type: plugin.ParamBoolean},
	"isTokenBearer":         {Name: "Token bearer", Type: plugin.ParamBoolean},
	"needRefreshToken":      {Name: "Need refresh token", Type: plugin.ParamBoolean, Default: true},
	"adminPathParam":        {Name: "Admin path parameter", Type: plugin.ParamString, Default: "jv_keycloak_path_callback"},
	"httpsAgent":            {Name: "Настройки https agent", Type: plugin.ParamLongString},
	"grantManagerConfig": {
		Name: "manager",
		Type: plugin.ParamFormNested,
		Childs: plugin.ParamsInfo{
			"realmUrl":               {Name: "URL Realm", Type: plugin.ParamString},
			"clientId":               {Name: "Client ID", Type: plugin.ParamString},
			"secret":                 {Name: "Secret", Type: plugin.ParamPassword},
			"proxyUrl":               {Name: "Proxy URL Realm", Type: plugin.ParamString},
			"certsUrl":               {Name: "URL Certs", Type: plugin.ParamString},
			"publicKey":              {Name: "Realm public key", Type: plugin.ParamLongString},
			"isIgnoreCheckSignature": {Name: "Ignore check sig", Type: plugin.ParamBoolean},
		},
	},
	"grantManagerConfigs": {
		Name: "Grant Manager Configs",
		Type: plugin.ParamFormRepeater,
		Childs: plugin.ParamsInfo{
			"grantManagerConfig": {
				Name: "Manager",
				Type: plugin.ParamFormNested,
				Childs: plugin.ParamsInfo{
					"realmUrl":               {Name: "URL Realm", Type: plugin.ParamString},
					"clientId":               {Name: "Client ID", Type: plugin.ParamString},
					"secret":                 {Name: "Secret", Type: plugin.ParamPassword},
					"proxyUrl":               {Name: "Proxy URL Realm", Type: plugin.ParamString},
					"certsUrl":               {Name: "URL Certs", Type: plugin.ParamString},
					"publicKey":              {Name: "Realm public key", Type: plugin.ParamLongString},
					"isIgnoreCheckSignature": {Name: "Ignore check sig", Type: plugin.ParamBoolean},
				},
			},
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
	"mapKeyCloakGrantRole": {
		Name: "Grant Map Role",
		Type: plugin.ParamFormRepeater,
		Childs: plugin.ParamsInfo{
			"grant": {Name: "Grant", Type: plugin.ParamString},
			"role":  {Name: "Role", Type: plugin.ParamString},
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
