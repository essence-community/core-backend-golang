package main

import (
	"context"
	"encoding/base64"
	"fmt"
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
	pl, err := NewProviderPlugin("core_auth", share.NewConfig())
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

	bare, e := NewProviderPlugin("core_auth", share.NewConfig())
	if e != nil {
		t.Fatal(e)
	}
	auth := bare.(*ProviderPlugin)
	auth.dataSource = ds
	ds.ok = true
	ds.row = map[string]any{"ck_id": "u3", "json": map[string]any{"ca_actions": []any{"x"}}}
	ctx = newCtx(store)
	sess, err = auth.ProcessAuth(&ctx)
	if err != nil || sess.Duration != 60*time.Minute {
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
	pl, err := NewProviderPlugin("core_auth", cfg)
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

func TestOracle(t *testing.T) {
	store := &memStore{}
	ds := &fakeDS{typ: db.OracleType, ok: true, row: map[string]any{
		"ck_id":      "7",
		"cv_login":   "ora",
		"ca_actions": []any{10, 20},
	}}
	pl := pluginWith(store, ds, "")
	ctx := newCtx(store)
	ctx.Action = plugin.StreamAction
	if err := pl.InitContext(&ctx); err != error_gate.UNSUPPORTED_METHOD {
		t.Fatalf("action %v", err)
	}
	ctx.Action = plugin.AuthAction
	ctx.Query = db.NewQuery("")
	if err := pl.InitContext(&ctx); err != error_gate.NOTFOUND_QUERY {
		t.Fatalf("empty %v", err)
	}
	ctx.Query = db.NewQuery("select 1")
	if err := pl.InitContext(&ctx); err != nil {
		t.Fatal(err)
	}
	sess, err := pl.ProcessAuth(&ctx)
	if err != nil || sess.Id != "7" || sess.Login != "ora" || strings.Join(sess.Action, ",") != "10,20" {
		t.Fatalf("sess %+v err %v", sess, err)
	}
	if sess.Data["cv_login"] != "ora" {
		t.Fatalf("data %#v", sess.Data)
	}

	calls := ds.calls
	ctx = newCtx(store)
	ctx.RequestHeaders.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("ora:pw")))
	ctx.Params["connect_guest"] = true
	pl.guest = "guest-1"
	if e := pl.AfterSessionInit(&ctx); e != nil || ctx.Session != nil || ds.calls != calls {
		t.Fatalf("header sess %v calls %d err %v", ctx.Session, ds.calls, e)
	}

	ds.arrays = [][]map[string]any{
		{{"ck_id": "7", "cv_login": "ora", "cv_name": "O"}},
		{{"ck_user": "7", "ck_d_action": 10}},
	}
	if e := pl.InitSessionStore(store); e != nil {
		t.Fatal(e)
	}
	if len(store.users) != 1 || store.users[0]["cv_login"] != "ora" {
		t.Fatalf("users %#v", store.users)
	}
	got, _ := store.users[0]["ca_actions"].([]any)
	if len(got) != 1 || got[0] != 10 {
		t.Fatalf("actions %#v", store.users[0]["ca_actions"])
	}
}

func TestWatchTable(t *testing.T) {
	if !watchTable(`{"table":"s_at.t_account"}`) || !watchTable(`{"table":"T_ROLE_ACTION"}`) {
		t.Fatal("expected watch")
	}
	if watchTable(`{"table":"t_user"}`) || watchTable(`not-json`) {
		t.Fatal("unexpected watch")
	}
}

func TestRoleUserCache(t *testing.T) {
	store := &memStore{}
	ds := &fakeDS{arrays: [][]map[string]any{
		{{"role": "Администратор", "ca_action": `[514,10]`}},
		{{"json": map[string]any{"ck_id": "u1", "cv_login": "ann", "ck_provider_ext": "keycloak_auth"}}},
		{{"ck_account": "u1", "ck_action": "514"}},
	}}
	pl := pluginWith(store, ds, "")
	if err := pl.InitSessionStore(store); err != nil {
		t.Fatal(err)
	}
	got, ok := store.cache["role_user"]["Администратор"].([]any)
	if !ok || len(got) != 2 || fmt.Sprint(got[0]) != "514" {
		t.Fatalf("cache %#v", store.cache)
	}
	if len(store.users) != 1 || store.users[0]["cv_login"] != "ann" || store.users[0]["ck_provider_ext"] != nil {
		t.Fatalf("users %#v", store.users)
	}
	acts, _ := store.users[0]["ca_actions"].([]any)
	if len(acts) != 1 || acts[0] != 514 || store.providers[0] != "keycloak_auth" {
		t.Fatalf("actions %#v provider %v", store.users[0]["ca_actions"], store.providers)
	}
}

type memStore struct {
	n         int
	users     []map[string]any
	providers []string
	cache     map[string]map[string]any
}

func (m *memStore) CreateSession(id string, provider string, duration time.Duration, login string, action []string, data map[string]any) (*share.Session, bool) {
	m.n++
	s := share.NewSession()
	s.Id = id
	s.Provider = provider
	s.Login = login
	s.Action = action
	s.Data = data
	s.Duration = duration
	s.Expire = time.Now().Add(duration)
	return &s, true
}
func (m *memStore) LoadSession(uuid.UUID) (*share.Session, bool) { return nil, false }
func (m *memStore) SaveSession(*share.Session) bool              { return true }
func (m *memStore) DeleteSession(uuid.UUID) bool                 { return true }
func (m *memStore) IsExpire(uuid.UUID) bool                      { return false }
func (m *memStore) IsExpires([]uuid.UUID) uuid.UUIDs             { return nil }
func (m *memStore) SaveUser(_ string, provider string, _ string, data map[string]any) bool {
	m.users = append(m.users, data)
	m.providers = append(m.providers, provider)
	return true
}
func (m *memStore) DeleteUser(string, string) bool                 { return true }
func (m *memStore) LoadUser(string, string) (map[string]any, bool) { return nil, false }
func (m *memStore) LoadUsers(string) ([]map[string]any, bool)      { return nil, false }
func (m *memStore) SaveCache(id string, data map[string]any) bool {
	if m.cache == nil {
		m.cache = map[string]map[string]any{}
	}
	m.cache[id] = data
	return true
}
func (m *memStore) DeleteCache(string) bool { return true }
func (m *memStore) LoadCache(id string) (map[string]any, bool) {
	v, ok := m.cache[id]
	return v, ok
}

type fakeDS struct {
	row    map[string]any
	ok     bool
	err    error
	calls  int
	last   db.Query
	typ    db.DBType
	arrays [][]map[string]any
}

func (f *fakeDS) GetType() db.DBType                    { return f.typ }
func (f *fakeDS) GetParam() *share.Config               { return nil }
func (f *fakeDS) GetSchema() *string                    { return nil }
func (f *fakeDS) GetConnection() (db.Connection, error) { return nil, errLookup("no conn") }
func (f *fakeDS) Ping() bool                            { return false }
func (f *fakeDS) HandleResultWithQuery(context.Context, db.Query, db.OptionHandler) (*db.ResultConnection, error) {
	return nil, errLookup("no stream")
}
func (f *fakeDS) HandleArrayWithQuery(context.Context, db.Query, db.OptionHandler) ([]map[string]any, error) {
	if len(f.arrays) == 0 {
		return nil, errLookup("no array")
	}
	rows := f.arrays[0]
	f.arrays = f.arrays[1:]
	return rows, nil
}
func (f *fakeDS) HandleSingleWithQuery(_ context.Context, query db.Query, _ db.OptionHandler) (map[string]any, bool, error) {
	f.calls++
	f.last = query
	if f.err != nil {
		return nil, false, f.err
	}
	return f.row, f.ok, nil
}
