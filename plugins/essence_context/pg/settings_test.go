package pg

import (
	"fmt"
	"share"
	"strings"
	"testing"
)

func TestOnlineSysSettings(t *testing.T) {
	share.GetConfig().Set("server.AppVersion", "0.0.1_test")
	ds := &fakeDS{rows: map[string][]map[string]any{
		"settings": {{
			"ck_id":          "g_sys_title",
			"cv_value":       "Essence",
			"cv_description": "title",
		}},
	}}
	pl, err := NewOnlineContextPlugin("essence", nil, ds)
	if err != nil {
		t.Fatal(err)
	}
	ctx := newCtx(GET_SYS_SETTINGS_QUERY, nil)
	ctx.RequestHeaders["Essence-Lang"] = []string{"ru"}
	res, err := pl.InitContext(ctx)
	if err != nil || res == nil {
		t.Fatalf("res %v err %v", res, err)
	}
	rows := readRows(t, res)
	if !hasSetting(rows, "core_gate_version", "0.0.1_test") {
		t.Fatalf("нет версии шлюза: %#v", rows)
	}
	if !hasSetting(rows, "g_sys_title", "Essence") {
		t.Fatalf("нет настройки: %#v", rows)
	}
	if !hasSetting(rows, "g_sys_header_Lang", "ru") {
		t.Fatalf("нет header: %#v", rows)
	}
	if ds.arrays != 1 {
		t.Fatalf("online читал настройки %d раз", ds.arrays)
	}
}

func TestOnlineSysSettingsJSAndFilter(t *testing.T) {
	ds := &fakeDS{rows: map[string][]map[string]any{
		"settings": {{
			"ck_id":    "g_sys_title",
			"cv_value": "Essence",
		}, {
			"ck_id":    "g_sys_other",
			"cv_value": "x",
		}},
	}}
	pl, err := NewOnlineContextPlugin("essence", nil, ds)
	if err != nil {
		t.Fatal(err)
	}

	jsCtx := newCtx(GET_SYS_SETTINGS_QUERY, map[string]any{"js": "true"})
	res, err := pl.InitContext(jsCtx)
	if err != nil || res == nil || res.Code != share.Break {
		t.Fatalf("js res %v err %v", res, err)
	}
	body := readRows(t, res)
	if len(body) != 1 || !strings.HasPrefix(body[0].(string), "window.SETTINGS = ") {
		t.Fatalf("js body %#v", body)
	}
	if jsCtx.ResponseHeaders.Get("Content-Type") != jsContentType {
		t.Fatalf("content-type %q", jsCtx.ResponseHeaders.Get("Content-Type"))
	}

	filterCtx := newCtx(GET_SYS_SETTINGS_QUERY, map[string]any{
		"json": `{"filter":{"ck_id":"g_sys_title"}}`,
	})
	res, err = pl.InitContext(filterCtx)
	if err != nil || res == nil {
		t.Fatal(err)
	}
	rows := readRows(t, res)
	if len(rows) != 1 || !hasSetting(rows, "g_sys_title", "Essence") {
		t.Fatalf("filter %#v", rows)
	}

	sortCtx := newCtx(GET_SYS_SETTINGS_QUERY, map[string]any{
		"json": `{"filter":{"jl_sort":[{"property":"ck_id","direction":"DESC"}],"jl_filter":[{"property":"ck_id","operator":"like","value":"g_sys_"}]}}`,
	})
	res, err = pl.InitContext(sortCtx)
	if err != nil || res == nil {
		t.Fatal(err)
	}
	rows = readRows(t, res)
	if len(rows) != 2 {
		t.Fatalf("jl_filter %#v", rows)
	}
	first, _ := rows[0].(map[string]any)
	second, _ := rows[1].(map[string]any)
	if fmt.Sprint(first["ck_id"]) != "g_sys_title" || fmt.Sprint(second["ck_id"]) != "g_sys_other" {
		t.Fatalf("jl_sort %#v", rows)
	}
}

func TestCacheSysSettingsUsesSnapshot(t *testing.T) {
	ds := &fakeDS{rows: testRows()}
	ds.rows["settings"] = []map[string]any{{
		"ck_id":    "g_sys_title",
		"cv_value": "from-snap",
	}}
	pl, err := NewCacheContextPlugin("essence", nil, ds)
	if err != nil {
		t.Fatal(err)
	}
	if err := pl.Init(false); err != nil {
		t.Fatal(err)
	}
	arrays := ds.arrays
	res, err := pl.InitContext(newCtx(GET_SYS_SETTINGS_QUERY, nil))
	if err != nil || res == nil {
		t.Fatalf("res %v err %v", res, err)
	}
	if !hasSetting(readRows(t, res), "g_sys_title", "from-snap") {
		t.Fatal("снимок не использован")
	}
	if ds.arrays != arrays {
		t.Fatalf("кэш снова читал БД %d -> %d", arrays, ds.arrays)
	}

	ds.rows["settings"] = []map[string]any{{
		"ck_id":    "g_sys_title",
		"cv_value": "reloaded",
	}}
	res, err = pl.InitContext(newCtx(GET_SYS_SETTINGS_QUERY, map[string]any{
		"json": `{"filter":{"ck_id":"g_sys_title"}}`,
	}))
	if err != nil || res == nil {
		t.Fatal(err)
	}
	if !hasSetting(readRows(t, res), "g_sys_title", "reloaded") {
		t.Fatal("ck_id не перечитал настройки")
	}
	if ds.arrays != arrays+1 {
		t.Fatalf("перечитывание %d", ds.arrays)
	}
}

func hasSetting(rows []any, id, value string) bool {
	for _, item := range rows {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if fmt.Sprint(row["ck_id"]) == id && fmt.Sprint(row["cv_value"]) == value {
			return true
		}
	}
	return false
}
