package main

import (
	"share/plugin"
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	for _, key := range []string{"url", "username", "password", "extra"} {
		item, ok := info[key]
		if !ok {
			t.Fatalf("нет ключа %s", key)
		}
		if item.Name == "" || item.Type == "" {
			t.Fatalf("пустое описание %s", key)
		}
	}
	if len(info) != 4 {
		t.Fatalf("ключей %d", len(info))
	}

	if info["password"].Type != plugin.ParamPassword {
		t.Fatalf("password type %s", info["password"].Type)
	}
}
