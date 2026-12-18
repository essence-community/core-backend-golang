package main

import (
	"archive/zip"
	"bytes"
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

func zipModule(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	files := map[string]string{
		"config.json": `{"name":"mod","version":"1","versionapi":"2","manifest":"/m.txt","files":["/a.txt"]}`,
		"a.txt":       "hi",
		"m.txt":       "man",
	}
	for name, body := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestUnzip(t *testing.T) {
	dir := t.TempDir()
	cfg := share.NewConfig()
	cfg.Set("cvTypeStorage", "dir")
	cfg.Set("cvPath", dir)
	pl, _ := NewPlugin("module_storage", cfg)
	ctx := plugin.NewContext()
	ctx.Action = plugin.UploadAction
	(*ctx.Query.GetInput())["json"] = `{"data":{}}`
	ctx.Params["files"] = []any{map[string]any{"name": "m.zip", "body": zipModule(t)}}
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err != nil || res != nil {
		t.Fatalf("res %v err %v", res, err)
	}
	b, readErr := os.ReadFile(filepath.Join(dir, "mod", "1", "a.txt"))
	if readErr != nil || string(b) != "hi" {
		t.Fatalf("%q %v", b, readErr)
	}
	raw := (*ctx.Query.GetInput())["json"].(string)
	if !strings.Contains(raw, `"cv_name":"mod"`) || !strings.Contains(raw, "man") {
		t.Fatalf("json %s", raw)
	}
}

func TestNoFile(t *testing.T) {
	pl, _ := NewPlugin("module_storage", share.NewConfig())
	ctx := plugin.NewContext()
	ctx.Action = plugin.UploadAction
	(*ctx.Query.GetInput())["json"] = `{}`
	_, err := pl.BeforeQueryExecutePerform(&ctx)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDeleteVersion(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "mod", "1"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := share.NewConfig()
	cfg.Set("cvTypeStorage", "dir")
	cfg.Set("cvPath", dir)
	pl, _ := NewPlugin("module_storage", cfg)
	ctx := plugin.NewContext()
	ctx.Action = plugin.SingleAction
	(*ctx.Query.GetInput())["json"] = `{"service":{"cv_action":"D"},"data":{"cv_name":"mod","cv_version":"1"}}`
	if _, err := pl.BeforeQueryExecutePerform(&ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "mod", "1")); !os.IsNotExist(err) {
		t.Fatalf("still there %v", err)
	}
}
