package main

import (
	"os"
	"path/filepath"
	"share"
	"share/plugin"
	"testing"

	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	zap.ReplaceGlobals(zap.NewNop())
	os.Exit(m.Run())
}

type memStore struct{ obj map[string][]byte }

func (m *memStore) Put(key string, body []byte) error {
	if m.obj == nil {
		m.obj = map[string][]byte{}
	}
	m.obj[key] = append([]byte(nil), body...)
	return nil
}
func (m *memStore) Get(key string) ([]byte, error) { return m.obj[key], nil }
func (m *memStore) Del(key string) error           { delete(m.obj, key); return nil }

func TestDir(t *testing.T) {
	dir := t.TempDir()
	cfg := share.NewConfig()
	cfg.Set("typeStorage", "dir")
	cfg.Set("dirPath", dir)
	pl, err := NewPlugin("assets_storage", cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx := plugin.NewContext()
	ctx.Params["files"] = []any{map[string]any{"name": "a.txt", "body": []byte("hi")}}
	if _, err = pl.BeforeQueryExecutePerform(&ctx); err != nil {
		t.Fatal(err)
	}
	meta, _ := (*ctx.Query.GetInput())["file"].(map[string]any)
	id, _ := meta["key"].(string)
	if id == "" {
		t.Fatal("no key")
	}
	b, err := os.ReadFile(filepath.Join(dir, id))
	if err != nil || string(b) != "hi" {
		t.Fatalf("file %q %v", b, err)
	}
}

func TestS3(t *testing.T) {
	mem := &memStore{}
	pl := &DataPlugin{DataPlugin: plugin.NewNullDataPlugin("assets_storage", nil), kind: "aws", bucket: "b", store: mem}
	ctx := plugin.NewContext()
	ctx.Params["files"] = []any{map[string]any{"name": "a.txt", "body": []byte("hi")}}
	if _, err := pl.BeforeQueryExecutePerform(&ctx); err != nil {
		t.Fatal(err)
	}
	id := (*ctx.Query.GetInput())["file"].(map[string]any)["key"].(string)
	if string(mem.obj[id]) != "hi" {
		t.Fatalf("store %#v", mem.obj)
	}
}

func TestFinal(t *testing.T) {
	mem := &memStore{obj: map[string][]byte{"k1": []byte("bytes")}}
	pl := &DataPlugin{DataPlugin: plugin.NewNullDataPlugin("assets_storage", nil), kind: "aws", final: true, keyPath: "ck_id", store: mem}
	ctx := plugin.NewContext()
	ctx.Action = plugin.DownloadAction
	in := share.NewResult()
	go func() {
		in.Result <- map[string]any{"ck_id": "k1"}
		close(in.Result)
	}()
	out, err := pl.AfterQueryExecutePerform(&ctx, in)
	if err != nil || out == nil {
		t.Fatal(err)
	}
	row := (<-out.Result).(map[string]any)
	if string(row["filedata"].([]byte)) != "bytes" {
		t.Fatalf("%#v", row)
	}
}
