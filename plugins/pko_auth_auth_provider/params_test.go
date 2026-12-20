package main

import (
	"share/plugin"
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	for _, key := range []string{"db", "adUrl", "adLogin", "adPassword", "adBaseDN", "adDefaultAction", "adMapGroups"} {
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

	db := info["db"]
	if db.Type != plugin.ParamFormNested {
		t.Fatalf("db type %s", db.Type)
	}
	if _, ok := db.Childs["dataSource"]; !ok {
		t.Fatal("нет db.dataSource")
	}
	if _, ok := info["connectString"]; ok {
		t.Fatal("лишний connectString")
	}

	if info["adPassword"].Type != plugin.ParamPassword {
		t.Fatalf("adPassword type %s", info["adPassword"].Type)
	}
}
