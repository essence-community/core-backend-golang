package main

import (
	"os"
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

func pluginEncode(t *testing.T, code, path string, before bool) plugin.DataPlugin {
	t.Helper()
	cfg := share.NewConfig()
	cfg.Set("fvTypeEncode", code)
	cfg.Set("fvPath", path)
	cfg.Set("flBefore", before)
	cfg.Set("flFinal", false)
	pl, err := NewPlugin("encoder", cfg)
	if err != nil {
		t.Fatal(err)
	}
	return pl
}

func TestEncodeYAML(t *testing.T) {
	pl := pluginEncode(t, "1", "jt_inparam.payload", true)
	ctx := plugin.NewContext()
	(*ctx.Query.GetInput())["payload"] = `{"a":1}`
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err != nil || res != nil {
		t.Fatalf("res %v err %v", res, err)
	}
	got, _ := (*ctx.Query.GetInput())["payload"].(string)
	if !strings.Contains(got, "a:") {
		t.Fatalf("yaml %q", got)
	}
}

func TestEncodeUnknownType(t *testing.T) {
	pl := pluginEncode(t, "9", "jt_inparam.payload", true)
	ctx := plugin.NewContext()
	(*ctx.Query.GetInput())["payload"] = `{"a":1}`
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err == nil || res != nil {
		t.Fatalf("res %v err %v", res, err)
	}
	if _, ok := (*ctx.Query.GetInput())["payload"].(string); !ok || (*ctx.Query.GetInput())["payload"] != `{"a":1}` {
		t.Fatal("input replaced")
	}
}

func TestEncodeEmptyPath(t *testing.T) {
	pl := pluginEncode(t, "1", "jt_inparam.missing", true)
	ctx := plugin.NewContext()
	_, err := pl.BeforeQueryExecutePerform(&ctx)
	if err == nil || !strings.Contains(err.Error(), "input") {
		t.Fatalf("err %v", err)
	}
}
