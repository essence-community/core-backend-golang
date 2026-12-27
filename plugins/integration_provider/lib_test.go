package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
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
	m.Run()
}

type fakeDS struct {
	typ  db.DBType
	conn *fakeConn
}

func (f *fakeDS) GetType() db.DBType      { return f.typ }
func (f *fakeDS) GetParam() *share.Config { return nil }
func (f *fakeDS) GetSchema() *string      { return nil }
func (f *fakeDS) Ping() bool              { return true }
func (f *fakeDS) GetConnection() (db.Connection, error) {
	return f.conn, nil
}
func (f *fakeDS) HandleResultWithQuery(context.Context, db.Query, db.OptionHandler) (*db.ResultConnection, error) {
	return nil, fmt.Errorf("ds stream")
}
func (f *fakeDS) HandleSingleWithQuery(context.Context, db.Query, db.OptionHandler) (map[string]any, bool, error) {
	return nil, false, fmt.Errorf("ds single")
}
func (f *fakeDS) HandleArrayWithQuery(context.Context, db.Query, db.OptionHandler) ([]map[string]any, error) {
	return nil, fmt.Errorf("ds array")
}

type fakeConn struct {
	typ     db.DBType
	sql     []string
	answers map[string][]map[string]any
	tx      int
}

func (f *fakeConn) GetType() db.DBType { return f.typ }
func (f *fakeConn) GetSchema() *string { return nil }
func (f *fakeConn) StartTx() error     { f.tx++; return nil }
func (f *fakeConn) Commit() error      { return nil }
func (f *fakeConn) RollBack() error    { return nil }
func (f *fakeConn) Close() error       { return nil }
func (f *fakeConn) Release() error     { return nil }
func (f *fakeConn) HandleSingleWithQuery(context.Context, db.Query, db.OptionHandler) (map[string]any, bool, error) {
	return nil, false, fmt.Errorf("single")
}
func (f *fakeConn) HandleArrayWithQuery(_ context.Context, q db.Query, _ db.OptionHandler) ([]map[string]any, error) {
	f.sql = append(f.sql, q.GetBody())
	return f.rows(q.GetBody()), nil
}
func (f *fakeConn) HandleResultWithQuery(_ context.Context, q db.Query, _ db.OptionHandler) (*db.ResultConnection, error) {
	f.sql = append(f.sql, q.GetBody())
	out := db.NewResultConnection()
	rows := f.rows(q.GetBody())
	go func() {
		for _, row := range rows {
			out.Result <- row
		}
		close(out.Result)
	}()
	return out, nil
}
func (f *fakeConn) rows(sql string) []map[string]any {
	if rows, ok := f.answers[sql]; ok {
		return rows
	}
	for key, rows := range f.answers {
		if strings.Contains(sql, key) {
			return rows
		}
	}
	return nil
}

func provider(t *testing.T, conn *fakeConn) *ProviderPlugin {
	t.Helper()
	cfg := share.NewConfig()
	cfg.Set("timeout", 1000)
	pl, err := newProvider("integration", cfg, &fakeDS{typ: conn.typ, conn: conn})
	if err != nil {
		t.Fatal(err)
	}
	return pl.(*ProviderPlugin)
}

func request(name string) plugin.Context {
	ctx := plugin.NewContext()
	ctx.QueryName = name
	ctx.Action = plugin.StreamAction
	ctx.Query.SetBody(pgWalk)
	return ctx
}

func collect(t *testing.T, res *share.Result) []map[string]any {
	t.Helper()
	var out []map[string]any
	for val := range res.Result {
		row, _ := val.(map[string]any)
		out = append(out, row)
	}
	return out
}

func TestConstructor(t *testing.T) {
	if _, err := NewProviderPlugin("integration", share.NewConfig()); err == nil {
		t.Fatal("missing db.dataSource")
	}
	if _, err := newProvider("integration", share.NewConfig(), &fakeDS{typ: db.DBType(-1), conn: &fakeConn{}}); err == nil {
		t.Fatal("foreign type")
	}
}

func TestWalkByDataSource(t *testing.T) {
	pg := &fakeConn{typ: db.PostgresType, answers: map[string][]map[string]any{
		"t_interface":   {{"ck_id": "q1", "cc_request": "select 1 as n"}},
		"select 1 as n": {{"n": 1}},
	}}
	p := provider(t, pg)
	ctx := request("q1")
	ctx.Query.SetBody("")
	if err := p.InitContext(&ctx); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pg.sql[0], "with recursive") || ctx.Query.GetBody() != pgWalk {
		t.Fatalf("postgres walk %s", pg.sql[0])
	}
	res, err := p.ProcessStream(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows := collect(t, res)
	if len(rows) != 1 || rows[0]["n"] != 1 {
		t.Fatalf("rows %#v", rows)
	}

	ora := &fakeConn{typ: db.OracleType, answers: map[string][]map[string]any{
		"t_interface":             {{"ck_id": "q1", "cc_request": "select 2 as n from dual"}},
		"select 2 as n from dual": {{"n": 2}},
	}}
	p = provider(t, ora)
	ctx = request("q1")
	ctx.Query.SetBody("")
	if err := p.InitContext(&ctx); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ora.sql[0], "connect by") || ctx.Query.GetBody() != oracleWalk {
		t.Fatalf("oracle walk %s", ora.sql[0])
	}
}

func TestChainStopsOnSQLStream(t *testing.T) {
	conn := &fakeConn{typ: db.PostgresType, answers: map[string][]map[string]any{
		"t_interface": {
			{"ck_id": "child", "cc_request": "select child"},
			{"ck_id": "parent", "cc_request": "select parent"},
		},
		"select child":  {{"id": "child"}},
		"select parent": {{"id": "parent"}},
	}}
	p := provider(t, conn)
	ctx := request("child")
	if err := p.InitContext(&ctx); err != nil {
		t.Fatal(err)
	}
	res, err := p.ProcessStream(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows := collect(t, res)
	if len(rows) != 1 || rows[0]["id"] != "child" {
		t.Fatalf("rows %#v", rows)
	}
	for _, sql := range conn.sql {
		if sql == "select parent" {
			t.Fatal("parent must not run")
		}
	}
}

func TestResultErrorAndRemote(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("session") == "" && r.Header.Get("Cookie") != "sid=1" {
			t.Errorf("session or cookie")
		}
		body, _ := io.ReadAll(r.Body)
		if string(body) != `{"a":1}` {
			t.Errorf("body %s", body)
		}
		w.Header().Set("X-Answer", "ok")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	conn := &fakeConn{typ: db.PostgresType, answers: map[string][]map[string]any{
		"t_interface": {{
			"ck_id": "call", "cc_request": "select call", "cv_url_request": srv.URL,
			"cc_response": "select answer",
		}},
		"select call":   {{"result": `{"method":"POST","body":"{\"a\":1}"}`}},
		"select answer": {{"result": `{"cv_error":"stop"}`}},
	}}
	p := provider(t, conn)
	ctx := request("call")
	ctx.RequestHeaders.Set("Cookie", "sid=1")
	if err := p.InitContext(&ctx); err != nil {
		t.Fatal(err)
	}
	res, err := p.ProcessStream(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows := collect(t, res)
	if len(rows) != 1 || rows[0]["cv_error"] != "stop" {
		t.Fatalf("rows %#v", rows)
	}
	found := false
	for _, sql := range conn.sql {
		if sql == "select answer" {
			found = true
		}
	}
	if !found {
		t.Fatal("cc_response missing")
	}
}

func TestMissingChain(t *testing.T) {
	conn := &fakeConn{typ: db.PostgresType, answers: map[string][]map[string]any{}}
	p := provider(t, conn)
	ctx := request("missing")
	err := p.InitContext(&ctx)
	if err == nil || err.GetCode() != error_gate.NOTFOUND_QUERY.GetCode() {
		t.Fatalf("err %v", err)
	}
}

func TestAuthRowFromMetadata(t *testing.T) {
	conn := &fakeConn{typ: db.OracleType, answers: map[string][]map[string]any{
		"select auth": {{"ok": true}},
	}}
	p := provider(t, conn)
	ctx := request("login")
	ctx.Query.SetBody("select auth")
	ctx.ResponseMetadata["interface"] = map[string]any{"ck_id": "login", "cc_request": "select auth"}
	if err := p.InitContext(&ctx); err != nil {
		t.Fatal(err)
	}
	for _, sql := range conn.sql {
		if strings.Contains(sql, "t_interface") {
			t.Fatal("auth must not walk")
		}
	}
	res, err := p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows := collect(t, res)
	if len(rows) != 1 || rows[0]["ok"] != true {
		t.Fatalf("rows %#v", rows)
	}
}

func TestParseProxy(t *testing.T) {
	u, err := parseProxy("http://user:pass@127.0.0.1:8080")
	if err != nil || u.Host != "127.0.0.1:8080" {
		t.Fatalf("url %v %v", u, err)
	}
	raw, _ := json.Marshal(map[string]any{"host": "proxy.local", "port": 3128, "protocol": "http"})
	u, err = parseProxy(string(raw))
	if err != nil || u.Host != "proxy.local:3128" {
		t.Fatalf("json %v %v", u, err)
	}
}
