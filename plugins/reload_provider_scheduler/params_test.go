package main

import (
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	for _, key := range []string{"providerName", "contextName", "shedlock"} {
		item, ok := info[key]
		if !ok {
			t.Fatalf("нет ключа %s", key)
		}
		if item.Name == "" || item.Type == "" {
			t.Fatalf("пустое описание %s", key)
		}
	}
	lock := info["shedlock"]
	if lock.Type != "form_nested" {
		t.Fatalf("shedlock type %s", lock.Type)
	}
	for _, key := range []string{"db", "table", "idField", "hostField", "dateField", "lockInterval"} {
		if _, ok := lock.Childs[key]; !ok {
			t.Fatalf("нет поля shedlock.%s", key)
		}
	}
	if len(info) != 3 {
		t.Fatalf("ключей %d", len(info))
	}
}
