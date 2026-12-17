package main

import (
	"context"
	"encoding/base64"
	"os"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	zap.ReplaceGlobals(zap.NewNop())
	os.Exit(m.Run())
}

func TestInitRequiresDataSource(t *testing.T) {
	pl, err := NewProviderPlugin("core_auth_pg", share.NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err = pl.Init(false); err == nil {
		t.Fatal("expected missing db.dataSource")
	}
}

func TestProcessAuth(t *testing.T) {
	store := &memStore{}
	ds := &fakeDS{ok: true, row: map[string]any{
		"ck_id": "u1",
		"json": map[string]any{
			"ck_id":      "u1",
			"cv_login":   "ann",
			"ca_actions": []any{"read", "write"},
		},
	}}
	pl := pluginWith(store, ds, "1h")
	ctx := newCtx(store)
	sess, err := pl.ProcessAuth(&ctx)
	if err != nil || sess == nil || sess.Id != "u1" || sess.Duration != time.Hour {
		t.Fatalf("sess %+v err %v", sess, err)
	}
	if strings.Join(sess.Action, ",") != "read,write" {
		t.Fatalf("actions %#v", sess.Action)
	}
	if time.Until(sess.Expire) < 59*time.Minute {
		t.Fatalf("expire %s", sess.Expire)
	}

	ds.row = map[string]any{
		"ck_id": "u2",
		"json":  map[string]any{"ca_actions": `["view"]`},
	}
	sess, err = pl.ProcessAuth(&ctx)
	if err != nil || sess.Id != "u2" || strings.Join(sess.Action, ",") != "view" {
		t.Fatalf("string json sess %+v err %v", sess, err)
	}

	ds.ok = false
	ds.row = nil
	before := store.n
	sess, err = pl.ProcessAuth(&ctx)
	if err != error_gate.AUTH_UNAUTHORIZED || sess != nil || store.n != before {
		t.Fatalf("empty sess %v err %v created %d", sess, err, store.n)
	}

	bare, e := NewProviderPlugin("core_auth_pg", share.NewConfig())
	if e != nil {
		t.Fatal(e)
	}
	auth := bare.(*ProviderPlugin)
	auth.dataSource = ds
	ds.ok = true
	ds.row = map[string]any{"ck_id": "u3", "json": map[string]any{"ca_actions": []any{"x"}}}
	ctx = newCtx(store)
	sess, err = auth.ProcessAuth(&ctx)
	if err != nil || sess.Duration != 30*time.Minute {
		t.Fatalf("default duration %v err %v", sess, err)
	}
}

func TestAfterSession(t *testing.T) {
	store := &memStore{}
	ds := &fakeDS{ok: true, row: map[string]any{
		"ck_id": "ann",
		"json":  map[string]any{"cv_login": "ann", "ca_actions": []any{"read"}},
	}}
	pl := pluginWith(store, ds, "")
	ctx := newCtx(store)
	ctx.RequestHeaders.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("ann:s3cret-pass")))
	if err := pl.AfterSessionInit(&ctx); err != nil || ctx.Session == nil || ctx.Session.Id != "ann" {
		t.Fatalf("basic sess %v err %v", ctx.Session, err)
	}
	if pass, _ := (*ds.last.GetInput())["cv_password"].(string); pass != "s3cret-pass" {
		t.Fatalf("password bind %q", pass)
	}

	ds.row["ck_id"] = "tok"
	ctx = newCtx(store)
	ctx.RequestHeaders.Set("Authorization", "Token s3cret-token")
	if err := pl.AfterSessionInit(&ctx); err != nil || ctx.Session == nil || ctx.Session.Id != "tok" {
		t.Fatalf("token sess %v err %v", ctx.Session, err)
	}

	ctx = newCtx(store)
	keep := share.NewSession()
	keep.Id = "keep"
	ctx.Session = &keep
	ctx.RequestHeaders.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("ann:s3cret-pass")))
	calls := ds.calls
	if err := pl.AfterSessionInit(&ctx); err != nil || ctx.Session.Id != "keep" || ds.calls != calls {
		t.Fatalf("replaced %s calls %d err %v", ctx.Session.Id, ds.calls, err)
	}

	ctx = newCtx(store)
	calls = ds.calls
	pl.guest = "guest-1"
	ctx.Params["connect_guest"] = "true"
	if err := pl.AfterSessionInit(&ctx); err != nil || ctx.Session == nil || ctx.Session.Id != "guest-1" || ds.calls != calls {
		t.Fatalf("guest sess %v calls %d err %v", ctx.Session, ds.calls, err)
	}

	ds.err = errLookup("db down s3cret-pass s3cret-token")
	ctx = newCtx(store)
	ctx.RequestHeaders.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("ann:s3cret-pass")))
	err := pl.AfterSessionInit(&ctx)
	if err == nil || strings.Contains(err.Error(), "s3cret-pass") || strings.Contains(err.Error(), "s3cret-token") {
		t.Fatalf("secret leaked: %v", err)
	}
}

type errLookup string

func (e errLookup) Error() string { return string(e) }

func pluginWith(store *memStore, ds *fakeDS, duration string) *ProviderPlugin {
	cfg := share.NewConfig()
	if duration != "" {
		cfg.Set("sessionDuration", duration)
	}
	pl, err := NewProviderPlugin("core_auth_pg", cfg)
	if err != nil {
		panic(err)
	}
	auth := pl.(*ProviderPlugin)
	auth.dataSource = ds
	return auth
}

func newCtx(store *memStore) plugin.Context {
	ctx := plugin.NewContext()
	ctx.SessionStore = store
	ctx.Ctx = context.Background()
	return ctx
}

type memStore struct {
	n int
}

func (m *memStore) CreateSession(id string, provider string, duration time.Duration, data map[string]any) (*share.Session, bool) {
	m.n++
	s := share.NewSession()
	s.Id = id
	s.Provider = provider
	s.Data = data
	s.Duration = duration
	s.Expire = time.Now().Add(duration)
	return &s, true
}
func (m *memStore) LoadSession(uuid.UUID) (*share.Session, bool)         { return nil, false }
func (m *memStore) SaveSession(*share.Session) bool                      { return true }
func (m *memStore) DeleteSession(uuid.UUID) bool                         { return true }
func (m *memStore) IsExpire(uuid.UUID) bool                              { return false }
func (m *memStore) IsExpires([]uuid.UUID) uuid.UUIDs                     { return nil }
func (m *memStore) SaveUser(string, string, string, map[string]any) bool { return true }
func (m *memStore) DeleteUser(string, string) bool                       { return true }
func (m *memStore) LoadUser(string, string) (map[string]any, bool)       { return nil, false }
func (m *memStore) LoadUsers(string) ([]map[string]any, bool)            { return nil, false }
func (m *memStore) SaveCache(string, map[string]any) bool                { return true }
func (m *memStore) DeleteCache(string) bool                              { return true }
func (m *memStore) LoadCache(string) (map[string]any, bool)              { return nil, false }

type fakeDS struct {
	row   map[string]any
	ok    bool
	err   error
	calls int
	last  db.Query
}

func (f *fakeDS) GetType() db.DBType                    { return db.PostgresType }
func (f *fakeDS) GetParam() *share.Config               { return nil }
func (f *fakeDS) GetConnection() (db.Connection, error) { return nil, errLookup("no conn") }
func (f *fakeDS) Ping() bool                            { return false }
func (f *fakeDS) HandleResultWithQuery(context.Context, db.Query, db.OptionHandler) (*db.ResultConnection, error) {
	return nil, errLookup("no stream")
}
func (f *fakeDS) HandleArrayWithQuery(context.Context, db.Query, db.OptionHandler) ([]map[string]any, error) {
	return nil, errLookup("no array")
}
func (f *fakeDS) HandleSingleWithQuery(_ context.Context, query db.Query, _ db.OptionHandler) (map[string]any, bool, error) {
	f.calls++
	f.last = query
	if f.err != nil {
		return nil, false, f.err
	}
	return f.row, f.ok, nil
}
