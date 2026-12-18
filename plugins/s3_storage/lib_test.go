package main

import (
	"os"
	"share/plugin"
	"testing"

	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	zap.ReplaceGlobals(zap.NewNop())
	os.Exit(m.Run())
}

type memObj struct {
	Body []byte
	Name string
	Type string
}

type memStore struct{ obj map[string]memObj }

func (m *memStore) Put(key string, body []byte, name, ctype string) error {
	if m.obj == nil {
		m.obj = map[string]memObj{}
	}
	m.obj[key] = memObj{Body: append([]byte(nil), body...), Name: name, Type: ctype}
	return nil
}

func (m *memStore) Get(key string) ([]byte, string, string, error) {
	o := m.obj[key]
	return o.Body, o.Name, o.Type, nil
}

func (m *memStore) Del(key string) error {
	delete(m.obj, key)
	return nil
}

func TestUpload(t *testing.T) {
	pl := &DataPlugin{DataPlugin: plugin.NewNullDataPlugin("s3_storage", nil), bucket: "b", store: &memStore{}}
	ctx := plugin.NewContext()
	ctx.Action = plugin.UploadAction
	(*ctx.Query.GetInput())["json"] = `{}`
	ctx.Params["files"] = []any{map[string]any{"name": "a.txt", "body": []byte("hi")}}
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err != nil || res == nil {
		t.Fatal(err)
	}
	row := (<-res.Result).(map[string]any)
	id, _ := row["ck_id"].(string)
	if id == "" || string(pl.store.(*memStore).obj[id].Body) != "hi" || pl.store.(*memStore).obj[id].Name != "a.txt" {
		t.Fatalf("row %#v store %#v", row, pl.store)
	}
}

func TestUploadNoJSON(t *testing.T) {
	pl := &DataPlugin{DataPlugin: plugin.NewNullDataPlugin("s3_storage", nil), store: &memStore{obj: map[string]memObj{}}}
	ctx := plugin.NewContext()
	ctx.Action = plugin.UploadAction
	ctx.Params["files"] = []any{map[string]any{"name": "a.txt", "body": []byte("hi")}}
	_, err := pl.BeforeQueryExecutePerform(&ctx)
	if err == nil || len(pl.store.(*memStore).obj) != 0 {
		t.Fatalf("err %v store %v", err, pl.store)
	}
}

func TestDelete(t *testing.T) {
	mem := &memStore{obj: map[string]memObj{"fold/id1": {Body: []byte("x")}}}
	pl := &DataPlugin{DataPlugin: plugin.NewNullDataPlugin("s3_storage", nil), dirColumn: "cv_dir", store: mem}
	ctx := plugin.NewContext()
	ctx.Action = plugin.SingleAction
	(*ctx.Query.GetInput())["json"] = `{"service":{"cv_action":"d"},"data":{"cv_dir":"fold","cv_file_guid":"id1"}}`
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err != nil || res != nil {
		t.Fatalf("res %v err %v", res, err)
	}
	if _, ok := mem.obj["fold/id1"]; ok {
		t.Fatal("not deleted")
	}
}
