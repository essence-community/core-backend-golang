package main

import (
	"share/plugin"
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	base := plugin.BaseParams(plugin.ProviderPluginType)
	if len(info) != len(base) {
		t.Fatalf("описание %d, база %d", len(info), len(base))
	}
	for key := range base {
		if _, ok := info[key]; !ok {
			t.Fatalf("нет базового ключа %s", key)
		}
	}

	if _, ok := info["defaultNeedSession"]; !ok {
		t.Fatal("нет базового поля провайдера")
	}
}
