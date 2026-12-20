package main

import (
	"share/plugin"
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	for _, key := range []string{"bucket", "dirColumn", "dir", "s3Url", "keyId", "secretKey"} {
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

	if info["secretKey"].Type != plugin.ParamPassword {
		t.Fatalf("secretKey type %s", info["secretKey"].Type)
	}
}
