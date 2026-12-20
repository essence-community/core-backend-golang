package utils

import "testing"

func TestApplyJSONSortFilter(t *testing.T) {
	rows := []map[string]any{
		{"ck_id": "b", "cn_n": 2},
		{"ck_id": "a", "cn_n": 1},
		{"ck_id": "c", "cn_n": 3},
	}
	got := ApplyJSONSortFilter(rows, `{"filter":{"jl_sort":[{"property":"ck_id","direction":"DESC"}],"jl_filter":[{"property":"cn_n","operator":"ge","value":2}]}}`)
	if len(got) != 2 || got[0]["ck_id"] != "c" || got[1]["ck_id"] != "b" {
		t.Fatalf("got %#v", got)
	}
}

func TestApplyJSONSortFilterLikeAndIn(t *testing.T) {
	rows := []map[string]any{
		{"ck_id": "meta"},
		{"ck_id": "auth"},
		{"ck_id": "probe"},
	}
	got := ApplyJSONSortFilter(rows, map[string]any{
		"filter": map[string]any{
			"jl_filter": []any{
				map[string]any{"property": "ck_id", "operator": "like", "value": "a"},
			},
		},
	})
	if len(got) != 2 {
		t.Fatalf("like %#v", got)
	}
	got = ApplyJSONSortFilter(rows, `{"filter":{"jl_filter":[{"property":"ck_id","operator":"in","value":["meta","probe"]}]}}`)
	if len(got) != 2 || got[0]["ck_id"] != "meta" || got[1]["ck_id"] != "probe" {
		t.Fatalf("in %#v", got)
	}
}

func TestApplyJSONSortFilterEmpty(t *testing.T) {
	rows := []map[string]any{{"ck_id": "a"}}
	got := ApplyJSONSortFilter(rows, nil)
	if len(got) != 1 || got[0]["ck_id"] != "a" {
		t.Fatalf("got %#v", got)
	}
}
