package main

import (
	"share/plugin"
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	for _, key := range []string{"adUrl", "adLogin", "adPassword", "adBaseDN", "adMapGroups", "adMapUserAttr"} {
		item, ok := info[key]
		if !ok {
			t.Fatalf("нет ключа %s", key)
		}
		if item.Name == "" || item.Type == "" {
			t.Fatalf("пустое описание %s", key)
		}
	}
	if len(info) != 6 {
		t.Fatalf("ключей %d", len(info))
	}

	if info["adPassword"].Type != plugin.ParamPassword {
		t.Fatalf("adPassword type %s", info["adPassword"].Type)
	}
}
