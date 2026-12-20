package main

import (
	"share"
	"share/error_gate"
	"share/plugin"
	"testing"
)

func collect(t *testing.T, res *share.Result) []map[string]any {
	t.Helper()
	var rows []map[string]any
	for val := range res.Result {
		row, ok := val.(map[string]any)
		if !ok {
			t.Fatalf("row %T", val)
		}
		rows = append(rows, row)
	}
	return rows
}

func newPlugin(t *testing.T) *ProviderPlugin {
	t.Helper()
	pl, err := NewProviderPlugin("admin_gate", share.NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	return pl.(*ProviderPlugin)
}

func TestUnknownAndRiakAndBoolean(t *testing.T) {
	p := newPlugin(t)
	ctx := plugin.NewContext()
	ctx.QueryName = "nope"
	if err := p.InitContext(&ctx); err == nil || err.GetCode() != error_gate.NOTFOUND_QUERY.GetCode() {
		t.Fatalf("unknown init %v", err)
	}
	ctx.QueryName = "GTGETRIAKFILES"
	if err := p.InitContext(&ctx); err == nil || err.GetCode() != error_gate.NOTFOUND_QUERY.GetCode() {
		t.Fatalf("riak init %v", err)
	}
	if _, err := p.ProcessSingle(&ctx); err == nil || err.GetCode() != error_gate.NOTFOUND_QUERY.GetCode() {
		t.Fatalf("riak process %v", err)
	}
	ctx.QueryName = "gtgetboolean"
	if err := p.InitContext(&ctx); err != nil {
		t.Fatal(err)
	}
	res, err := p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows := collect(t, res)
	if len(rows) != 2 || rows[0]["ck_id"] != true || rows[1]["ck_id"] != false {
		t.Fatalf("boolean %#v", rows)
	}
}
