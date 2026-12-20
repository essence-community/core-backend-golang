package main

import (
	"share/plugin"
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	for _, key := range []string{"host", "port", "typeCredentials", "privateKey", "certChain", "proto", "cacheClient", "timeout"} {
		item, ok := info[key]
		if !ok {
			t.Fatalf("нет ключа %s", key)
		}
		if item.Name == "" || item.Type == "" {
			t.Fatalf("пустое описание %s", key)
		}
	}
	if len(info) != 8 {
		t.Fatalf("ключей %d", len(info))
	}

	if info["privateKey"].Type != plugin.ParamPassword {
		t.Fatalf("privateKey type %s", info["privateKey"].Type)
	}
}
