package main

import (
	"share/plugin"
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	for _, key := range []string{"s3Url", "s3Bucket", "s3KeyId", "s3SecretKey"} {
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

	if info["s3SecretKey"].Type != plugin.ParamPassword {
		t.Fatalf("s3SecretKey type %s", info["s3SecretKey"].Type)
	}
}
