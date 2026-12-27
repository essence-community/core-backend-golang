package main

import (
	"share/plugin"
	"testing"
)

func TestParamsInfo(t *testing.T) {
	info := Plugin.ParamsInfo()
	for _, key := range []string{"db", "enableCache", "headerPrefixSetting", "sessionStore", "skipAccessLog", "enableCors", "cors", "enableHelmet", "helmet", "maxFileSize", "maxLogParamLen", "maxPostSize", "lvlLogger"} {
		item, ok := info[key]
		if !ok {
			t.Fatalf("нет ключа %s", key)
		}
		if item.Name == "" || item.Type == "" {
			t.Fatalf("пустое описание %s", key)
		}
	}
	if len(info) != 13 {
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
}
