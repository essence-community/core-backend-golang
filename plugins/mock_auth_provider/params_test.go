package main

import (
	"share/plugin"
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	for _, key := range []string{"users"} {
		item, ok := info[key]
		if !ok {
			t.Fatalf("нет ключа %s", key)
		}
		if item.Name == "" || item.Type == "" {
			t.Fatalf("пустое описание %s", key)
		}
	}
	if len(info) != 1 {
		t.Fatalf("ключей %d", len(info))
	}

	users := info["users"]
	if users.Type != plugin.ParamFormRepeater {
		t.Fatalf("users type %s", users.Type)
	}
	for _, key := range []string{"id", "login", "password", "actions"} {
		if _, ok := users.Childs[key]; !ok {
			t.Fatalf("нет users.%s", key)
		}
	}
	if _, ok := users.Childs["cv_login"]; ok {
		t.Fatal("users.cv_login")
	}
}
