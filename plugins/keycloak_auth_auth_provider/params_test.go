package main

import (
	"share/plugin"
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	for _, key := range []string{"realmUrl", "clientId", "secret", "redirectUri", "redirectUrl", "idKey", "keyCloakParamName", "isSaveToken", "isEnableRecursiveAuth", "disableRecursiveAuth", "isTokenBearer", "needRefreshToken", "adminPathParam", "httpsAgent", "grantManagerConfig", "grantManagerConfigs", "mapKeyCloakGrant", "mapKeyCloakGrantRole", "mapKeyCloakUserInfo"} {
		item, ok := info[key]
		if !ok {
			t.Fatalf("нет ключа %s", key)
		}
		if item.Name == "" || item.Type == "" {
			t.Fatalf("пустое описание %s", key)
		}
	}
	if len(info) != 19 {
		t.Fatalf("ключей %d", len(info))
	}

	if info["secret"].Type != plugin.ParamPassword {
		t.Fatalf("secret type %s", info["secret"].Type)
	}
}
