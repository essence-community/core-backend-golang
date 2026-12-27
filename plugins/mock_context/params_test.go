package main

import (
	"share/plugin"
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	base := plugin.BaseParams(plugin.ContextPluginType)
	if len(info) != len(base) {
		t.Fatalf("описание %d, база %d", len(info), len(base))
	}
	for key := range base {
		if _, ok := info[key]; !ok {
			t.Fatalf("нет базового ключа %s", key)
		}
	}

	if _, ok := info["maxPostSize"]; !ok {
		t.Fatal("нет базового поля контекста")
	}
	if _, ok := info["attachmentType"]; ok {
		t.Fatal("attachmentType")
	}
}
