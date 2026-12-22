package main

import (
	"context"
	"fmt"
	"os"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"strings"
	"testing"

	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	zap.ReplaceGlobals(zap.NewNop())
	os.Exit(m.Run())
}

type fakeDS struct {
	typ   db.DBType
	fail  string
	all   []map[string]any
	find  []map[string]any
	calls []string
}

func (f *fakeDS) GetType() db.DBType                    { return f.typ }
func (f *fakeDS) GetParam() *share.Config               { return nil }
func (f *fakeDS) GetSchema() *string                    { return nil }
func (f *fakeDS) GetConnection() (db.Connection, error) { return nil, fmt.Errorf("no conn") }
func (f *fakeDS) Ping() bool                            { return false }
func (f *fakeDS) HandleResultWithQuery(context.Context, db.Query, db.OptionHandler) (*db.ResultConnection, error) {
	return nil, fmt.Errorf("no stream")
}
func (f *fakeDS) HandleSingleWithQuery(context.Context, db.Query, db.OptionHandler) (map[string]any, bool, error) {
	return nil, false, fmt.Errorf("no single")
}
func (f *fakeDS) HandleArrayWithQuery(_ context.Context, query db.Query, _ db.OptionHandler) ([]map[string]any, error) {
	body := query.GetBody()
	f.calls = append(f.calls, body)
	kind := "load"
	if strings.Contains(body, "where") {
		kind = "find"
	}
	if f.fail == kind || f.fail == "all" {
		return nil, fmt.Errorf("db down")
	}
	if kind == "find" {
		return f.find, nil
	}
	return f.all, nil
}

func cfgDS(name string) *share.Config {
	c := share.NewConfig()
	c.Set("db.dataSource", name)
	return c
}

func TestConstructor(t *testing.T) {
	if _, err := NewContextPlugin("integration_context", share.NewConfig()); err == nil {
		t.Fatal("missing db.dataSource")
	}
	if _, err := NewContextPlugin("integration_context", cfgDS("missing-integration-ds")); err == nil {
		t.Fatal("missing source")
	}
	if _, err := newContext("integration_context", share.NewConfig(), &fakeDS{typ: db.DBType(-1)}); err == nil {
		t.Fatal("foreign type")
	}
}

func row(id, kind string, action any) map[string]any {
	return map[string]any{
		"ck_id":          id,
		"ck_d_interface": kind,
		"ck_d_provider":  "prov",
		"cn_action":      action,
		"cc_request":     "select auth body",
	}
}

func newCtx(name string, params map[string]any, action plugin.ActionType, sess *share.Session) *plugin.Context {
	ctx := plugin.NewContext()
	ctx.QueryName = name
	if params != nil {
		ctx.Params = params
	}
	ctx.Action = action
	ctx.Session = sess
	return &ctx
}

func iface(t *testing.T, ctx *plugin.Context) map[string]any {
	t.Helper()
	row, _ := ctx.ResponseMetadata["interface"].(map[string]any)
	if row == nil {
		t.Fatal("no interface")
	}
	return row
}

func TestInitContext(t *testing.T) {
	ds := &fakeDS{typ: db.PostgresType, find: []map[string]any{
		row("AbC", "dml", 10),
		row("other", "select", 1),
	}}
	pl, err := newContext("integration_context", share.NewConfig(), ds)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*contextPlugin)
	p.noCache = true

	ctx := newCtx("abc", nil, plugin.UnknownAction, &share.Session{Action: []string{"10"}})
	res, err := pl.InitContext(ctx)
	if err != nil || res != nil {
		t.Fatalf("res %v err %v", res, err)
	}
	if got := iface(t, ctx)["ck_id"]; got != "abc" {
		t.Fatalf("ck_id %v", got)
	}
	if ctx.ProviderName != "prov" || ctx.Action != plugin.SingleAction || !ctx.Query.IsNeedSession() {
		t.Fatalf("provider %s action %s session %v", ctx.ProviderName, ctx.Action, ctx.Query.IsNeedSession())
	}

	ctx = newCtx("abc", map[string]any{"action": "file"}, plugin.DownloadAction, &share.Session{Action: []string{"10"}})
	if _, err = pl.InitContext(ctx); err != nil || ctx.Action != plugin.DownloadAction {
		t.Fatalf("keep file: %s %v", ctx.Action, err)
	}

	ctx = newCtx("abc", map[string]any{"action": "auth"}, plugin.AuthAction, nil)
	ds.find = []map[string]any{row("abc", "upload", 10)}
	if _, err = pl.InitContext(ctx); err != nil || ctx.Action != plugin.UploadAction || !ctx.Query.IsNeedSession() {
		t.Fatalf("auth override %s session %v err %v", ctx.Action, ctx.Query.IsNeedSession(), err)
	}

	ds.find = []map[string]any{row("abc", "nope", 1)}
	ctx = newCtx("abc", nil, plugin.UnknownAction, &share.Session{Action: []string{"1"}})
	if _, err = pl.InitContext(ctx); err != nil || ctx.Action != plugin.StreamAction {
		t.Fatalf("unknown type %s %v", ctx.Action, err)
	}

	ds.find = []map[string]any{row("abc", "select", 10)}
	ctx = newCtx("abc", nil, plugin.StreamAction, &share.Session{Action: []string{"10"}})
	if _, err = pl.InitContext(ctx); err != nil || !ctx.Query.IsNeedSession() {
		t.Fatal(err)
	}

	ctx = newCtx("abc", nil, plugin.StreamAction, &share.Session{Action: []string{"9"}})
	if _, err = pl.InitContext(ctx); err != error_gate.AUTH_DENIED {
		t.Fatalf("denied %v", err)
	}
	ctx = newCtx("abc", nil, plugin.StreamAction, nil)
	if _, err = pl.InitContext(ctx); err != error_gate.AUTH_DENIED {
		t.Fatalf("no session %v", err)
	}

	ds.find = []map[string]any{row("abc", "auth", 1)}
	ctx = newCtx("abc", nil, plugin.UnknownAction, nil)
	if _, err = pl.InitContext(ctx); err != nil || ctx.Query.IsNeedSession() || ctx.Action != plugin.AuthAction {
		t.Fatalf("auth iface session %v action %s err %v", ctx.Query.IsNeedSession(), ctx.Action, err)
	}

	ds.find = nil
	if _, err = pl.InitContext(newCtx("abc", nil, plugin.StreamAction, nil)); err != error_gate.NOTFOUND_QUERY {
		t.Fatalf("missing %v", err)
	}
	ds.fail = "find"
	_, err = pl.InitContext(newCtx("abc", nil, plugin.StreamAction, nil))
	if err == nil || err == error_gate.NOTFOUND_QUERY || !strings.Contains(err.Error(), "db down") {
		t.Fatalf("driver %v", err)
	}
}

func TestBodyAndSnapshot(t *testing.T) {
	auth := row("Auth", "auth", 1)
	plain := row("Q", "select", 3)
	for _, typ := range []db.DBType{db.PostgresType, db.OracleType} {
		ds := &fakeDS{typ: typ, all: []map[string]any{plain, auth}}
		pl, err := newContext("integration_context", share.NewConfig(), ds)
		if err != nil {
			t.Fatal(err)
		}
		if err = pl.Init(false); err != nil {
			t.Fatal(err)
		}
		n := len(ds.calls)
		ctx := newCtx("q", nil, plugin.StreamAction, &share.Session{Action: []string{"3"}})
		if _, err = pl.InitContext(ctx); err != nil {
			t.Fatal(err)
		}
		if len(ds.calls) != n {
			t.Fatal("hit queried")
		}
		if typ == db.PostgresType && !strings.Contains(ctx.Query.GetBody(), "with recursive") {
			t.Fatalf("pg body %s", ctx.Query.GetBody())
		}
		if typ == db.OracleType && !strings.Contains(strings.ToLower(ctx.Query.GetBody()), "connect by") {
			t.Fatalf("oracle body %s", ctx.Query.GetBody())
		}
		if !strings.Contains(ctx.Query.GetBody(), "ck_parent") || ctx.Query.GetBody() == "select auth body" {
			t.Fatalf("walk %s", ctx.Query.GetBody())
		}

		ctx = newCtx("auth", nil, plugin.UnknownAction, nil)
		if _, err = pl.InitContext(ctx); err != nil || ctx.Query.GetBody() != "select auth body" {
			t.Fatalf("cached auth %q %v", ctx.Query.GetBody(), err)
		}
	}

	ds := &fakeDS{typ: db.PostgresType, find: []map[string]any{auth}}
	pl, err := newContext("integration_context", share.NewConfig(), ds)
	if err != nil {
		t.Fatal(err)
	}
	ctx := newCtx("auth", nil, plugin.UnknownAction, nil)
	if _, err = pl.InitContext(ctx); err != nil || !strings.Contains(ctx.Query.GetBody(), "with recursive") {
		t.Fatalf("miss %q %v", ctx.Query.GetBody(), err)
	}
	ctx = newCtx("auth", nil, plugin.UnknownAction, nil)
	if _, err = pl.InitContext(ctx); err != nil || ctx.Query.GetBody() != "select auth body" {
		t.Fatalf("second %q %v", ctx.Query.GetBody(), err)
	}
	if finds(ds) != 1 {
		t.Fatalf("finds %d", finds(ds))
	}

	off := share.NewConfig()
	off.Set("disableCache", true)
	ds = &fakeDS{typ: db.OracleType, find: []map[string]any{auth}}
	pl, err = newContext("integration_context", off, ds)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		ctx = newCtx("auth", nil, plugin.UnknownAction, nil)
		if _, err = pl.InitContext(ctx); err != nil || !strings.Contains(strings.ToLower(ctx.Query.GetBody()), "connect by") {
			t.Fatalf("nocache %q %v", ctx.Query.GetBody(), err)
		}
	}
	if finds(ds) != 2 {
		t.Fatalf("finds %d", finds(ds))
	}

	ds = &fakeDS{typ: db.PostgresType, all: []map[string]any{plain}}
	pl, err = newContext("integration_context", share.NewConfig(), ds)
	if err != nil {
		t.Fatal(err)
	}
	if err = pl.Init(false); err != nil {
		t.Fatal(err)
	}
	ds.fail = "load"
	if err = pl.Init(true); err == nil || !strings.Contains(err.Error(), "db down") {
		t.Fatalf("reload %v", err)
	}
	n := len(ds.calls)
	ctx = newCtx("q", nil, plugin.StreamAction, &share.Session{Action: []string{"3"}})
	if _, err = pl.InitContext(ctx); err != nil || !strings.Contains(ctx.Query.GetBody(), "with recursive") {
		t.Fatalf("kept %q %v", ctx.Query.GetBody(), err)
	}
	if len(ds.calls) != n {
		t.Fatal("reload dropped snapshot")
	}
}

func finds(f *fakeDS) int {
	n := 0
	for _, body := range f.calls {
		if strings.Contains(body, "where") {
			n++
		}
	}
	return n
}
