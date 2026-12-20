package main

import (
	"share"
	"share/plugin"
	"strings"
	"testing"
)

func TestConfigListsClassesUsersSessions(t *testing.T) {
	share.GetConfig().Set("plugin.provider", []any{
		map[string]any{
			"name":   "meta",
			"plugin": "database",
			"parameter": map[string]any{
				"password": "secret",
				"url":      "http://db",
			},
		},
		map[string]any{"name": "auth", "plugin": "mock_auth"},
	})
	share.GetConfig().Set("plugin.context", []any{
		map[string]any{"name": "gate", "plugin": "essence", "path": "/api"},
	})
	share.GetConfig().Set("cluster.node", "self")
	share.GetConfig().Set("cluster.servers", []any{
		map[string]any{"name": "peer", "addr": "10.0.0.2", "port": 9443},
	})
	share.RegisterRuntime(share.Runtime{
		ContextUsers: func(contextName string) []map[string]any {
			if contextName != "gate" {
				return nil
			}
			return []map[string]any{{"ck_id": "u1", "cv_login": "admin", "ck_d_provider": "auth"}}
		},
		ContextSessions: func() []map[string]any {
			return []map[string]any{{"id": "s1", "login": "admin"}}
		},
		PluginClasses: func(kind string) []string {
			if kind == "provider" {
				return []string{"database"}
			}
			return nil
		},
		PluginParams: func(kind, name string) any {
			if name == "database" {
				return plugin.ParamsInfo{"password": {Name: "Password", Type: plugin.ParamPassword}}
			}
			return nil
		},
	})
	t.Cleanup(func() {
		share.RegisterRuntime(share.Runtime{})
		share.GetConfig().Set("plugin.provider", []any{})
		share.GetConfig().Set("plugin.context", []any{})
		share.GetConfig().Set("cluster.servers", []any{})
	})

	p := newPlugin(t)
	ctx := plugin.NewContext()
	ctx.ContextPlugin = plugin.NewNullContextPlugin("gate", nil)

	ctx.QueryName = "gtgetconfproviders"
	res, err := p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows := collect(t, res)
	found := false
	for _, row := range rows {
		if row["ck_id"] == "meta" && row["ck_d_plugin"] == "database" {
			found = true
			if !strings.Contains(fmtString(row["cv_params"]), "password=***") {
				t.Fatalf("password not hidden: %v", row["cv_params"])
			}
		}
	}
	if !found {
		t.Fatalf("providers %#v", rows)
	}

	ctx.QueryName = "gtgetconfquery"
	res, err = p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	if rows = collect(t, res); len(rows) != 0 {
		t.Fatalf("query %#v", rows)
	}

	ctx.QueryName = "gtgetprovidersclass"
	res, err = p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows = collect(t, res)
	if len(rows) != 1 || rows[0]["ck_id"] != "database" {
		t.Fatalf("classes %#v", rows)
	}

	ctx.QueryName = "gtgetusers"
	res, err = p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows = collect(t, res)
	if len(rows) != 1 || rows[0]["ck_id"] != "u1" || rows[0]["cv_login"] != "admin" {
		t.Fatalf("users %#v", rows)
	}

	ctx.QueryName = "gtgetsessions"
	res, err = p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows = collect(t, res)
	if len(rows) != 1 || rows[0]["id"] != "s1" {
		t.Fatalf("sessions %#v", rows)
	}

	ctx.QueryName = "gtgetservers"
	res, err = p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows = collect(t, res)
	ids := map[string]bool{}
	for _, row := range rows {
		ids[fmtString(row["ck_id"])] = true
	}
	if !ids["peer"] || !ids["self"] {
		t.Fatalf("servers %#v", rows)
	}

	ctx.QueryName = "gtgetconfproviders"
	ctx.Params["json"] = `{"filter":{"jl_sort":[{"property":"ck_id","direction":"DESC"}],"jl_filter":[{"property":"ck_id","operator":"eq","value":"meta"}]}}`
	res, err = p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows = collect(t, res)
	if len(rows) != 1 || rows[0]["ck_id"] != "meta" {
		t.Fatalf("filter %#v", rows)
	}
}

func fmtString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
