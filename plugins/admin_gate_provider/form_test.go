package main

import (
	"share"
	"share/error_gate"
	"share/plugin"
	"testing"
)

func TestProviderSettingForm(t *testing.T) {
	share.GetConfig().Set("plugin.provider", []any{
		map[string]any{
			"name":   "meta",
			"plugin": "database",
			"parameter": map[string]any{
				"url":      "http://db",
				"password": "secret",
			},
		},
	})
	share.RegisterRuntime(share.Runtime{
		PluginParams: func(kind, name string) any {
			return plugin.ParamsInfo{
				"url":      {Name: "URL", Type: plugin.ParamString},
				"password": {Name: "Password", Type: plugin.ParamPassword},
			}
		},
	})
	t.Cleanup(func() {
		share.RegisterRuntime(share.Runtime{})
		share.GetConfig().Set("plugin.provider", []any{})
	})

	p := newPlugin(t)
	ctx := plugin.NewContext()
	ctx.QueryName = "gtgetprovidersetting"
	if _, err := p.ProcessSingle(&ctx); err == nil || err.GetCode() != error_gate.JSON_PARSE.GetCode() {
		t.Fatalf("no json %v", err)
	}

	ctx.Params["json"] = `{"master":{"ck_id":""},"filter":{}}`
	res, err := p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	if rows := collect(t, res); len(rows) != 0 {
		t.Fatalf("empty master %#v", rows)
	}

	ctx.Params["json"] = `{"master":{"ck_id":"database"},"filter":{"cv_name":"meta","ck_page":1}}`
	res, err = p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows := collect(t, res)
	if len(rows) != 1 || rows[0]["type"] != "FORM_NESTED" {
		t.Fatalf("form %#v", rows)
	}
	childs, _ := rows[0]["childs"].([]any)
	foundURL, foundPass := false, false
	for _, item := range childs {
		field, _ := item.(map[string]any)
		switch field["column"] {
		case "url":
			foundURL = field["initvalue"] == "http://db"
		case "password":
			foundPass = field["initvalue"] == passwordMask
		}
	}
	if !foundURL || !foundPass {
		t.Fatalf("fields %#v", childs)
	}
}
