package plugin

import (
	"context"
	"strings"
	"testing"
	"time"

	"share"
	"share/db"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestParseShedLock(t *testing.T) {
	c := share.NewConfig()
	if err := c.LoadYamlString(`
item:
  shedlock:
    db:
      dataSource: core
    table: s_mt.t_lock
    idField: ck_id
    hostField: cv_host
    dateField: ct_lock
    lockInterval: 5m
plain:
  name: x
`); err != nil {
		t.Fatal(err)
	}
	item, ok := c.GetConfig("item")
	if !ok {
		t.Fatal("item")
	}
	lock, err := parseShedLock("job", item)
	if err != nil {
		t.Fatal(err)
	}
	if lock.dsName != "core" || lock.interval != 5*time.Minute || lock.name != "job" || lock.host == "" {
		t.Fatalf("%+v", lock)
	}
	if !strings.HasPrefix(lock.releaseSQL, "DELETE FROM") || !strings.Contains(lock.releaseSQL, `"s_mt"."t_lock"`) {
		t.Fatalf("release %s", lock.releaseSQL)
	}
	for _, part := range []string{`"s_mt"."t_lock"`, `"ck_id"`, `"cv_host"`, `"ct_lock"`} {
		if !strings.Contains(lock.sql, part) {
			t.Fatalf("sql missing %s: %s", part, lock.sql)
		}
	}
	plain, ok := c.GetConfig("plain")
	if !ok {
		t.Fatal("plain")
	}
	if lock, err := parseShedLock("job", plain); lock != nil || err != nil {
		t.Fatalf("plain %v %v", lock, err)
	}
	item.Set("shedlock.table", "t;drop")
	if _, err := parseShedLock("job", item); err == nil {
		t.Fatal("bad ident")
	}
}

func TestShedLockRun(t *testing.T) {
	core, logs := observer.New(zapcore.ErrorLevel)
	zap.ReplaceGlobals(zap.New(core))
	t.Cleanup(func() { zap.ReplaceGlobals(zap.NewNop()) })

	lock := &shedLock{name: "job", host: "h", interval: 5 * time.Minute, sql: "select 1", releaseSQL: "DELETE FROM t"}
	var n int
	held := &fakeConn{ok: true}
	lock.ds = fakeSource{conn: held}
	lock.run(func() { n++ })
	if n != 1 || held.secs != int64(300) || len(held.bodies) != 2 || held.bodies[1] != "DELETE FROM t" {
		t.Fatalf("n=%d secs=%v bodies=%v", n, held.secs, held.bodies)
	}
	n = 0
	lock.ds = fakeSource{conn: &fakeConn{}}
	lock.run(func() { n++ })
	if n != 0 {
		t.Fatal("held")
	}
	lock.ds = fakeSource{conn: &fakeConn{err: context.Canceled}}
	lock.run(func() { n++ })
	if n != 0 || !loggedName(logs, "shedlock", "job") {
		t.Fatal("error")
	}
	var called bool
	(*shedLock)(nil).run(func() { called = true })
	if !called {
		t.Fatal("nil lock")
	}
}

type fakeConn struct {
	ok     bool
	err    error
	secs   any
	bodies []string
}

func (f *fakeConn) GetType() db.DBType { return db.PostgresType }
func (f *fakeConn) GetSchema() *string { return nil }
func (f *fakeConn) StartTx() error     { return nil }
func (f *fakeConn) HandleResultWithQuery(context.Context, db.Query, db.OptionHandler) (*db.ResultConnection, error) {
	return nil, nil
}
func (f *fakeConn) HandleSingleWithQuery(_ context.Context, q db.Query, _ db.OptionHandler) (map[string]any, bool, error) {
	f.bodies = append(f.bodies, q.GetBody())
	if v, ok := (*q.GetInput())["secs"]; ok {
		f.secs = v
	}
	if f.err != nil {
		return nil, false, f.err
	}
	if !f.ok {
		return nil, false, nil
	}
	return map[string]any{"id": "job"}, true, nil
}
func (f *fakeConn) HandleArrayWithQuery(context.Context, db.Query, db.OptionHandler) ([]map[string]any, error) {
	return nil, nil
}
func (f *fakeConn) Commit() error   { return nil }
func (f *fakeConn) RollBack() error { return nil }
func (f *fakeConn) Close() error    { return nil }
func (f *fakeConn) Release() error  { return nil }

type fakeSource struct{ conn db.Connection }

func (f fakeSource) GetType() db.DBType      { return db.PostgresType }
func (f fakeSource) GetParam() *share.Config { return nil }
func (f fakeSource) GetSchema() *string      { return nil }
func (f fakeSource) GetConnection() (db.Connection, error) {
	return f.conn, nil
}
func (f fakeSource) Ping() bool { return true }
func (f fakeSource) HandleResultWithQuery(context.Context, db.Query, db.OptionHandler) (*db.ResultConnection, error) {
	return nil, nil
}
func (f fakeSource) HandleSingleWithQuery(context.Context, db.Query, db.OptionHandler) (map[string]any, bool, error) {
	return nil, false, nil
}
func (f fakeSource) HandleArrayWithQuery(context.Context, db.Query, db.OptionHandler) ([]map[string]any, error) {
	return nil, nil
}
