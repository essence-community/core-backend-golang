package main

import (
	"share/plugin"
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	for _, key := range []string{"typeStorage", "dirPath", "dirColumn", "dirDefault", "s3Bucket", "s3Url", "s3KeyId", "s3SecretKey", "finalOut", "keyFilePath"} {
		item, ok := info[key]
		if !ok {
			t.Fatalf("нет ключа %s", key)
		}
		if item.Name == "" || item.Type == "" {
			t.Fatalf("пустое описание %s", key)
		}
	}
	if len(info) != 10 {
		t.Fatalf("ключей %d", len(info))
	}

	if info["s3SecretKey"].Type != plugin.ParamPassword {
		t.Fatalf("s3SecretKey type %s", info["s3SecretKey"].Type)
	}
}
