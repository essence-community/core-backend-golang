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

func TestModifyScheduler(t *testing.T) {
	share.GetConfig().Set("plugin.scheduler", []any{})
	t.Cleanup(func() {
		share.GetConfig().Set("plugin.scheduler", []any{})
	})
	p := newPlugin(t)
	ctx := plugin.NewContext()
	ctx.QueryName = "modify"
	ctx.Query.SetBody("dbSchedulers")
	ctx.Params["json"] = `{"service":{"cv_action":"i"},"data":{"ck_id":"job","ck_d_plugin":"reload_provider","cl_enable":1,"cv_cron":"0 0 1 * * *","cct_params":{"providerName":"meta","contextName":"core","shedlock":{"db":{"dataSource":"core"},"table":"s_mt.t_lock","idField":"ck_id","hostField":"cv_host","dateField":"ct_lock","lockInterval":"5m"}}}}`
	res, err := p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows := collect(t, res)
	if len(rows) != 1 || rows[0]["ck_id"] != "job" {
		t.Fatalf("insert %#v", rows)
	}
	rec := findRecord("plugin.scheduler", "job")
	if rec == nil {
		t.Fatal("record missing")
	}
	if enable, ok := rec.GetBool("enable"); !ok || !enable {
		t.Fatalf("enable %v %v", enable, ok)
	}
	if cron, _ := rec.GetString("cron"); cron != "0 0 1 * * *" {
		t.Fatalf("cron %q", cron)
	}
	params := paramMap(rec)
	if params["providerName"] != "meta" {
		t.Fatalf("params %#v", params)
	}
	if _, ok := params["shedlock"]; ok {
		t.Fatalf("shedlock left in parameter %#v", params)
	}
	lock, ok := rec.GetConfig("shedlock")
	if !ok {
		t.Fatal("shedlock missing")
	}
	if table, _ := lock.GetString("table"); table != "s_mt.t_lock" {
		t.Fatalf("table %q", table)
	}

	ctx.Params["json"] = `{"service":{"cv_action":"u"},"data":{"ck_id":"job","cl_enable":0,"cv_cron":"0 */5 * * * *","cct_params":{"providerName":"auth","shedlock":{"table":"s_mt.t_lock2"}}}}`
	res, err = p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows = collect(t, res)
	if len(rows) != 1 || rows[0]["ck_id"] != "job" {
		t.Fatalf("update %#v", rows)
	}
	rec = findRecord("plugin.scheduler", "job")
	if rec == nil {
		t.Fatal("updated missing")
	}
	if enable, ok := rec.GetBool("enable"); !ok || enable {
		t.Fatalf("enable after update %v %v", enable, ok)
	}
	if cron, _ := rec.GetString("cron"); cron != "0 */5 * * * *" {
		t.Fatalf("cron after update %q", cron)
	}
	params = paramMap(rec)
	if params["providerName"] != "auth" || params["contextName"] != "core" {
		t.Fatalf("merged params %#v", params)
	}
	if _, ok := params["shedlock"]; ok {
		t.Fatalf("shedlock left in parameter %#v", params)
	}
	lock, ok = rec.GetConfig("shedlock")
	if !ok {
		t.Fatal("shedlock missing after update")
	}
	if table, _ := lock.GetString("table"); table != "s_mt.t_lock2" {
		t.Fatalf("table after update %q", table)
	}
	if ds, _ := lock.GetString("db.dataSource"); ds != "core" {
		t.Fatalf("dataSource after update %q", ds)
	}
}

func TestModifyContext(t *testing.T) {
	share.GetConfig().Set("plugin.context", []any{})
	t.Cleanup(func() {
		share.GetConfig().Set("plugin.context", []any{})
	})
	p := newPlugin(t)
	ctx := plugin.NewContext()
	ctx.QueryName = "modify"
	ctx.Query.SetBody("dbContexts")
	ctx.Params["json"] = `{"service":{"cv_action":"i"},"data":{"ck_id":"kube","ck_d_plugin":"probe","cv_path":"/probe/:path","cct_params":{"startupDataSource":["core"],"skipAccessLog":true,"maxPostSize":1024,"maxFileSize":2048,"maxLogParamLen":16,"lvlLogger":"DEBUG","enableHelmet":true,"helmet":{"xFrameOptions":{"enable":true,"action":"deny"}},"sessionStore":{"plugin":"database","db":{"dataSource":"core_session"},"cookie":{"name":"essence.sid","path":"/"}}}}}`
	res, err := p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows := collect(t, res)
	if len(rows) != 1 || rows[0]["ck_id"] != "kube" {
		t.Fatalf("insert %#v", rows)
	}
	rec := findRecord("plugin.context", "kube")
	if rec == nil {
		t.Fatal("record missing")
	}
	if skip, ok := rec.GetBool("skipAccessLog"); !ok || !skip {
		t.Fatalf("skipAccessLog %v %v", skip, ok)
	}
	params := paramMap(rec)
	if _, ok := params["sessionStore"]; ok {
		t.Fatalf("sessionStore left in parameter %#v", params)
	}
	if _, ok := params["skipAccessLog"]; ok {
		t.Fatalf("skipAccessLog left in parameter %#v", params)
	}
	if _, ok := params["helmet"]; ok {
		t.Fatalf("helmet left in parameter %#v", params)
	}
	if _, ok := params["enableHelmet"]; ok {
		t.Fatalf("enableHelmet left in parameter %#v", params)
	}
	for _, key := range []string{"maxPostSize", "maxFileSize", "maxLogParamLen", "lvlLogger"} {
		if _, ok := params[key]; ok {
			t.Fatalf("%s left in parameter %#v", key, params)
		}
	}
	if v, ok := rec.GetInt("maxPostSize"); !ok || v != 1024 {
		t.Fatalf("maxPostSize %v %v", v, ok)
	}
	if v, ok := rec.GetString("lvlLogger"); !ok || v != "DEBUG" {
		t.Fatalf("lvlLogger %q %v", v, ok)
	}
	helmet, ok := rec.GetConfig("helmet")
	if !ok {
		t.Fatal("helmet missing")
	}
	frame, ok := helmet.GetConfig("xFrameOptions")
	if !ok {
		t.Fatal("xFrameOptions missing")
	}
	if action, _ := frame.GetString("action"); action != "deny" {
		t.Fatalf("frame action %q", action)
	}
	store, ok := rec.GetConfig("sessionStore")
	if !ok {
		t.Fatal("sessionStore missing")
	}
	if pluginName, _ := store.GetString("plugin"); pluginName != "database" {
		t.Fatalf("plugin %q", pluginName)
	}

	ctx.Params["json"] = `{"service":{"cv_action":"u"},"data":{"ck_id":"kube","cct_params":{"skipAccessLog":false,"sessionStore":{"cookie":{"path":"/kube"}}}}}`
	res, err = p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows = collect(t, res)
	if len(rows) != 1 || rows[0]["ck_id"] != "kube" {
		t.Fatalf("update %#v", rows)
	}
	rec = findRecord("plugin.context", "kube")
	if rec == nil {
		t.Fatal("updated missing")
	}
	if skip, ok := rec.GetBool("skipAccessLog"); !ok || skip {
		t.Fatalf("skipAccessLog after update %v %v", skip, ok)
	}
	params = paramMap(rec)
	if _, ok := params["sessionStore"]; ok {
		t.Fatalf("sessionStore left in parameter %#v", params)
	}
	store, ok = rec.GetConfig("sessionStore")
	if !ok {
		t.Fatal("sessionStore missing after update")
	}
	if path, _ := store.GetString("cookie.path"); path != "/kube" {
		t.Fatalf("cookie.path %q", path)
	}
	if pluginName, _ := store.GetString("plugin"); pluginName != "database" {
		t.Fatalf("plugin after update %q", pluginName)
	}
	if ds, _ := store.GetString("db.dataSource"); ds != "core_session" {
		t.Fatalf("dataSource after update %q", ds)
	}
}
