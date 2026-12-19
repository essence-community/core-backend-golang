package main

import (
	"os"
	"path/filepath"
	"share"
	"share/plugin"
	"strings"
	"testing"

	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	zap.ReplaceGlobals(zap.NewNop())
	os.Exit(m.Run())
}

func script(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "opa")
	body := "#!/bin/sh\ncat >/dev/null\nprintf '%s' '{\"result\":[{\"bindings\":{\"allow\":true}}]}'\n"
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestBefore(t *testing.T) {
	cfg := share.NewConfig()
	cfg.Set("fvPath", script(t))
	cfg.Set("flBefore", true)
	cfg.Set("flFinal", false)
	cfg.Set("fvPoliticPath", "policy")
	cfg.Set("fvInputPath", "input")
	pl, _ := NewPlugin("opa_render", cfg)
	ctx := plugin.NewContext()
	(*ctx.Query.GetInput())["policy"] = "package p"
	(*ctx.Query.GetInput())["input"] = "{}"
	if _, err := pl.BeforeQueryExecutePerform(&ctx); err != nil {
		t.Fatal(err)
	}
	got, _ := (*ctx.Query.GetInput())["jt_rego_result"].(string)
	if !strings.Contains(got, "allow") {
		t.Fatalf("%#v", (*ctx.Query.GetInput())["jt_rego_result"])
	}
}

func TestAfter(t *testing.T) {
	cfg := share.NewConfig()
	cfg.Set("fvPath", script(t))
	cfg.Set("flBefore", false)
	cfg.Set("fvPoliticPath", "jt_result.0.policy")
	cfg.Set("fvInputPath", "jt_result.0.input")
	pl, _ := NewPlugin("opa_render", cfg)
	ctx := plugin.NewContext()
	in := share.NewResult()
	go func() {
		in.Result <- map[string]any{"policy": "package p", "input": "{}"}
		close(in.Result)
	}()
	out, err := pl.AfterQueryExecutePerform(&ctx, in)
	if err != nil || out == nil {
		t.Fatal(err)
	}
	row := (<-out.Result).(map[string]any)
	if row["allow"] != true {
		t.Fatalf("%#v", row)
	}
}

func TestNoPolicy(t *testing.T) {
	cfg := share.NewConfig()
	cfg.Set("fvPath", script(t))
	cfg.Set("flBefore", true)
	cfg.Set("fvPoliticPath", "policy")
	cfg.Set("fvInputPath", "input")
	pl, _ := NewPlugin("opa_render", cfg)
	ctx := plugin.NewContext()
	(*ctx.Query.GetInput())["input"] = "{}"
	if _, err := pl.BeforeQueryExecutePerform(&ctx); err == nil {
		t.Fatal("expected error")
	}
	if _, ok := (*ctx.Query.GetInput())["jt_rego_result"]; ok {
		t.Fatal("eval ran")
	}
}
