package main

import (
	"share/plugin"
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	base := plugin.BaseParams(plugin.DataPluginType)
	if len(info) != len(base) {
		t.Fatalf("описание %d, база %d", len(info), len(base))
	}
	for key := range base {
		if _, ok := info[key]; !ok {
			t.Fatalf("нет базового ключа %s", key)
		}
	}

	if len(info) != 0 {
		t.Fatalf("описание %v", info)
	}
}
