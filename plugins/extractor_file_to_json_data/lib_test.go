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

func TestCSV(t *testing.T) {
	pl, _ := NewPlugin("extractor_file_to_json", share.NewConfig())
	ctx := plugin.NewContext()
	ctx.Action = plugin.UploadAction
	(*ctx.Query.GetInput())["json"] = `{}`
	ctx.Params["files"] = []any{
		map[string]any{"name": "a.csv", "body": []byte("a;1\nb;2\n")},
	}
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err != nil || res != nil {
		t.Fatal(err)
	}
	raw := (*ctx.Query.GetInput())["json"].(string)
	if !strings.Contains(raw, `"A":"a"`) || !strings.Contains(raw, "page") || !strings.Contains(raw, "cv_file_guid") {
		t.Fatalf("json %s", raw)
	}
}

func TestNoFile(t *testing.T) {
	pl, _ := NewPlugin("extractor_file_to_json", share.NewConfig())
	ctx := plugin.NewContext()
	ctx.Action = plugin.UploadAction
	(*ctx.Query.GetInput())["json"] = `{}`
	_, err := pl.BeforeQueryExecutePerform(&ctx)
	if err == nil || !strings.Contains(err.Error(), "файл") {
		t.Fatalf("err %v", err)
	}
}

func TestNoJSON(t *testing.T) {
	pl, _ := NewPlugin("extractor_file_to_json", share.NewConfig())
	ctx := plugin.NewContext()
	ctx.Action = plugin.UploadAction
	ctx.Params["files"] = []any{map[string]any{"name": "a.csv", "body": []byte("a\n")}}
	_, err := pl.BeforeQueryExecutePerform(&ctx)
	if err == nil || !strings.Contains(err.Error(), "json") {
		t.Fatalf("err %v", err)
	}
}
