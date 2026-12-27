package main

import (
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	for _, key := range []string{"defaultGateUrl", "timeout", "defaultIncludeHeader", "extraParam", "extraHeaderIn", "httpsAgent"} {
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
}
