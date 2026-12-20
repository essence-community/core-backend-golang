package main

import (
	"share"
	"share/error_gate"
	"share/plugin"
	"testing"
)

func TestModifyProviderAndMissing(t *testing.T) {
	share.GetConfig().Set("plugin.provider", []any{})
	t.Cleanup(func() {
		share.GetConfig().Set("plugin.provider", []any{})
	})
	p := newPlugin(t)
	ctx := plugin.NewContext()
	ctx.QueryName = "modify"
	ctx.Query.SetBody("dbProviders")
	ctx.Params["json"] = `{"service":{"cv_action":"i"},"data":{"ck_id":"meta","ck_d_plugin":"database","ck_context":"essence","cct_params":{"url":"http://db","password":"secret"}}}`
	res, err := p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows := collect(t, res)
	if len(rows) != 1 || rows[0]["ck_id"] != "meta" || rows[0]["cv_error"] != nil {
		t.Fatalf("insert %#v", rows)
	}

	ctx.QueryName = "gtgetconfproviders"
	ctx.Params = map[string]any{}
	res, err = p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows = collect(t, res)
	if len(rows) != 1 || rows[0]["ck_id"] != "meta" || rows[0]["ck_d_plugin"] != "database" {
		t.Fatalf("list after insert %#v", rows)
	}

	ctx.QueryName = "modify"
	ctx.Query.SetBody("dbProviders")
	ctx.Params["json"] = `{"service":{"cv_action":"u"},"data":{"ck_id":"meta","cct_params":{"password":"` + passwordMask + `","url":"http://next"}}}`
	res, err = p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows = collect(t, res)
	if len(rows) != 1 || rows[0]["ck_id"] != "meta" {
		t.Fatalf("update %#v", rows)
	}
	rec := findRecord("plugin.provider", "meta")
	if rec == nil {
		t.Fatal("record missing")
	}
	params := paramMap(rec)
	if params["password"] != "secret" || params["url"] != "http://next" {
		t.Fatalf("mask %#v", params)
	}

	ctx.Params["json"] = `{"service":{"cv_action":"u"},"data":{"ck_id":"gone"}}`
	res, err = p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows = collect(t, res)
	if len(rows) != 1 {
		t.Fatalf("missing %#v", rows)
	}
	cv, _ := rows[0]["cv_error"].(map[string]any)
	if _, ok := cv["519"]; !ok {
		t.Fatalf("519 %#v", rows[0])
	}

	ctx.Query.SetBody("dbQuerys")
	ctx.Params["json"] = `{"service":{"cv_action":"i"},"data":{"ck_id":"q"}}`
	if _, err = p.ProcessSingle(&ctx); err == nil || err.GetCode() != error_gate.JSON_PARSE.GetCode() {
		t.Fatalf("dbQuerys %v", err)
	}
}
