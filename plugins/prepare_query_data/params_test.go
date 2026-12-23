package main

import (
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	for _, key := range []string{"jsonField", "fetchPath", "offsetPath", "filterPath", "orderPath", "enableModify", "queryModify"} {
		item, ok := info[key]
		if !ok {
			t.Fatalf("нет ключа %s", key)
		}
		if item.Name == "" || item.Type == "" {
			t.Fatalf("пустое описание %s", key)
		}
	}
	if len(info) != 7 {
		t.Fatalf("ключей %d", len(info))
	}
}

func TestNewPluginNilParam(t *testing.T) {
	pl, err := NewPlugin("prepare_query", nil)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := pl.(*DataPlugin)
	if !ok {
		t.Fatal("type")
	}
	if got.jsonField == "" || got.fetchPath == "" {
		t.Fatalf("defaults %+v", got)
	}
}
