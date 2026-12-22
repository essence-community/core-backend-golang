package main

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"share"
	"share/db"
	"share/plugin"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	zap.ReplaceGlobals(zap.NewNop())
	os.Exit(m.Run())
}

type fakeConn struct {
	calls int
	body  string
	rows  func(string) []map[string]any
}

func (f *fakeConn) GetType() db.DBType { return db.PostgresType }
func (f *fakeConn) GetSchema() *string { return nil }
func (f *fakeConn) StartTx() error     { return nil }
func (f *fakeConn) HandleResultWithQuery(context.Context, db.Query, db.OptionHandler) (*db.ResultConnection, error) {
	return nil, nil
}
func (f *fakeConn) HandleSingleWithQuery(context.Context, db.Query, db.OptionHandler) (map[string]any, bool, error) {
	return nil, false, nil
}
func (f *fakeConn) HandleArrayWithQuery(_ context.Context, q db.Query, _ db.OptionHandler) ([]map[string]any, error) {
	f.calls++
	f.body = q.GetBody()
	if f.rows != nil {
		return f.rows(f.body), nil
	}
	return nil, nil
}
func (f *fakeConn) Commit() error   { return nil }
func (f *fakeConn) RollBack() error { return nil }
func (f *fakeConn) Close() error    { return nil }
func (f *fakeConn) Release() error  { return nil }

func TestMeta(t *testing.T) {
	pl, _ := NewPlugin("patcher", share.NewConfig())
	ctx := plugin.NewContext()
	ctx.Action = plugin.DownloadAction
	ctx.Query.SetBody("select meta")
	conn := &fakeConn{}
	var c db.Connection = conn
	ctx.Query.SetConnection(&c)
	(*ctx.Query.GetInput())["json"] = `{"service":{"cv_action":"meta"},"data":{}}`
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err != nil || res == nil {
		t.Fatal(err)
	}
	if conn.calls != 1 || conn.body != "select meta" {
		t.Fatalf("calls %d body %q", conn.calls, conn.body)
	}
	row := (<-res.Result).(map[string]any)
	body := row["filedata"].([]byte)
	zr, zerr := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if zerr != nil {
		t.Fatal(zerr)
	}
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
		if f.Name == "liquibase.properties" {
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			rc.Close()
			if !bytes.Contains(b, []byte("core")) {
				t.Fatalf("props %s", b)
			}
		}
	}
	if len(names) < 3 {
		t.Fatalf("zip %v", names)
	}
	foundGradle := false
	for _, n := range names {
		if n == "build.gradle" {
			foundGradle = true
		}
	}
	if !foundGradle {
		t.Fatalf("zip %v", names)
	}
}

func TestPageSQL(t *testing.T) {
	pl, _ := NewPlugin("patcher", share.NewConfig())
	ctx := plugin.NewContext()
	ctx.Action = plugin.DownloadAction
	ctx.Query.SetBody("select meta")
	conn := &fakeConn{rows: func(body string) []map[string]any {
		if strings.Contains(body, "with recursive page as") {
			return []map[string]any{{
				"ck_id": "p1", "cr_type": "2", "cv_name": "Имя",
				"cn_order": 1, "cl_static": 0, "cl_menu": 0, "cl_multi": 0,
				"ct_change": time.Date(2020, 1, 2, 3, 4, 5, 6e6, time.FixedZone("x", 3*3600)),
			}}
		}
		return nil
	}}
	var c db.Connection = conn
	ctx.Query.SetConnection(&c)
	(*ctx.Query.GetInput())["json"] = `{"service":{"cv_action":"meta"},"data":{"cct_page":["p1"]}}`
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err != nil || res == nil {
		t.Fatal(err)
	}
	if conn.calls < 2 || conn.body != "select meta" {
		t.Fatalf("calls %d body %q", conn.calls, conn.body)
	}
	row := (<-res.Result).(map[string]any)
	body := row["filedata"].([]byte)
	zr, zerr := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if zerr != nil {
		t.Fatal(zerr)
	}
	var sql []byte
	for _, f := range zr.File {
		if f.Name == "meta/page/Page_p1.sql" {
			rc, _ := f.Open()
			sql, _ = io.ReadAll(rc)
			rc.Close()
		}
	}
	if !bytes.Contains(sql, []byte("p_remove_page('p1')")) || !bytes.Contains(sql, []byte("'Имя'")) || !bytes.Contains(sql, []byte("2020-01-02T03:04:05.006+0300")) {
		t.Fatalf("%s", sql)
	}
}

func TestNoJSON(t *testing.T) {
	pl, _ := NewPlugin("patcher", share.NewConfig())
	ctx := plugin.NewContext()
	conn := &fakeConn{}
	var c db.Connection = conn
	ctx.Query.SetConnection(&c)
	_, err := pl.BeforeQueryExecutePerform(&ctx)
	if err == nil || conn.calls != 0 {
		t.Fatalf("err %v calls %d", err, conn.calls)
	}
}

func TestDownload(t *testing.T) {
	pl, _ := NewPlugin("patcher", share.NewConfig())
	p := pl.(*DataPlugin)
	_ = p.files.Put("id1", []byte("zip-bytes"))
	ctx := plugin.NewContext()
	ctx.Action = plugin.DownloadAction
	(*ctx.Query.GetInput())["json"] = `{"service":{"cv_action":"download"},"data":{"ck_id":"id1"}}`
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err != nil || res == nil {
		t.Fatal(err)
	}
	row := (<-res.Result).(map[string]any)
	if string(row["filedata"].([]byte)) != "zip-bytes" {
		t.Fatalf("%#v", row)
	}
}

func TestDelete(t *testing.T) {
	pl, _ := NewPlugin("patcher", share.NewConfig())
	p := pl.(*DataPlugin)
	_ = p.files.Put("id1", []byte("zip-bytes"))
	ctx := plugin.NewContext()
	ctx.Action = plugin.SingleAction
	(*ctx.Query.GetInput())["json"] = `{"service":{"cv_action":"D"},"data":{"ck_id":"id1"}}`
	if _, err := pl.BeforeQueryExecutePerform(&ctx); err != nil {
		t.Fatal(err)
	}
	b, _ := p.files.Get("id1")
	if len(b) != 0 {
		t.Fatalf("left %q", b)
	}
}
