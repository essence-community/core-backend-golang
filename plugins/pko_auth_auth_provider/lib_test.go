package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPKO(t *testing.T) {
	cfg := share.NewConfig()
	cfg.Set("db.dataSource", "pg")
	cfg.Set("adUrl", "ldap://dc")
	cfg.Set("adMapGroups", "devs=3")
	cfg.Set("adDefaultAction", "1")
	pl, err := NewProviderPlugin("pko_auth", cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*ProviderPlugin)
	ds := &fakeDS{typ: db.PostgresType, ok: true, row: map[string]any{
		"ck_id": "9", "cv_login": "ann", "ca_actions": []any{"2"},
	}}
	p.ds = ds
	if err = p.Init(false); err != nil {
		t.Fatal(err)
	}
	calls := 0
	p.auth = func(string, string) (bool, error) {
		calls++
		return true, nil
	}
	store := &memStore{}
	ctx := newCtx(store)
	ctx.Action = plugin.AuthAction
	ctx.Query = db.NewQuery("select 1")
	sess, perr := p.ProcessAuth(&ctx)
	if perr != nil || sess.Id != "9" || calls != 0 {
		t.Fatalf("query sess %+v err %v calls %d", sess, perr, calls)
	}

	ctx.Action = plugin.StreamAction
	if p.InitContext(&ctx) != error_gate.UNSUPPORTED_METHOD {
		t.Fatal("expected unsupported")
	}
	ctx.Action = plugin.AuthAction
	ctx.Query = db.NewQuery("  ")
	if p.InitContext(&ctx) != error_gate.NOTFOUND_QUERY {
		t.Fatal("expected not found")
	}

	pemCert, serial := certPEM(t)
	p.find = func(string) (*ldapEntry, error) {
		return &ldapEntry{Login: "ann", Groups: []string{"devs"}, Attrs: map[string]string{"userCertificate": pemCert}}, nil
	}
	ds.ok = false
	store.SaveUser("9", p.name, "ann", map[string]any{"ck_id": "9", "cv_login": "ann", "ca_actions": []any{"2"}})
	ctx = newCtx(store)
	ctx.Action = plugin.AuthAction
	ctx.Query = db.NewQuery("select 1")
	(*ctx.Query.GetInput())["cv_login"] = "ann"
	(*ctx.Query.GetInput())["cv_password"] = "pw"
	ctx.RequestHeaders.Set("forwarded-ssl-client-m-serial", serial)
	sess, perr = p.ProcessAuth(&ctx)
	if perr != nil || sess.Id != "9" || calls != 1 {
		t.Fatalf("ldap %+v %v calls %d", sess, perr, calls)
	}
	got := strings.Join(sess.Action, ",")
	for _, want := range []string{"2", "1", "3"} {
		if !strings.Contains(got, want) {
			t.Fatalf("actions %s missing %s", got, want)
		}
	}

	ctx.RequestHeaders.Set("forwarded-ssl-client-m-serial", "00")
	if _, perr = p.ProcessAuth(&ctx); perr != error_gate.AUTH_UNAUTHORIZED {
		t.Fatalf("mismatch %v", perr)
	}

	before := calls
	ctx = newCtx(store)
	ctx.Action = plugin.StreamAction
	ctx.RequestHeaders.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("ann:"+gssPassword)))
	ctx.RequestHeaders.Set("forwarded-ssl-client-m-serial", serial)
	if err = p.AfterSessionInit(&ctx); err != nil || ctx.Session == nil || ctx.Session.Id != "9" || calls != before {
		t.Fatalf("gss %v calls %d err %v", ctx.Session, calls, err)
	}

	ds.arrays = [][]map[string]any{
		{{"ck_id": "9", "cv_login": "ann", "cv_name": "Ann"}},
		{{"ck_account": "9", "ck_action": "2"}},
	}
	cat := &memStore{}
	if err = p.InitSessionStore(cat); err != nil {
		t.Fatal(err)
	}
	if len(cat.users) != 1 || fmtAction(cat.users[0]["ca_actions"]) != "2" {
		t.Fatalf("catalog %#v", cat.users)
	}

	ora, _ := NewProviderPlugin("pko_auth", cfg)
	ora.(*ProviderPlugin).ds = &fakeDS{typ: db.OracleType}
	if ora.Init(false) == nil {
		t.Fatal("oracle should fail")
	}
	bare := share.NewConfig()
	bare.Set("adUrl", "ldap://dc")
	missing, _ := NewProviderPlugin("pko_auth", bare)
	if missing.Init(false) == nil {
		t.Fatal("missing datasource")
	}
}

func certPEM(t *testing.T) (string, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	serial := big.NewInt(0xabc)
	tmpl := &x509.Certificate{SerialNumber: serial, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), serial.Text(16)
}

func fmtAction(v any) string {
	return strings.Join(actionList(v), ",")
}

type memStore struct{ users []map[string]any }

func (m *memStore) CreateSession(id, provider string, duration time.Duration, login string, action []string, data map[string]any) (*share.Session, bool) {
	s := share.NewSession()
	s.Id, s.Provider, s.Login, s.Action, s.Data, s.Duration = id, provider, login, action, data, duration
	return &s, true
}
func (m *memStore) LoadSession(uuid.UUID) (*share.Session, bool) { return nil, false }
func (m *memStore) SaveSession(*share.Session) bool              { return true }
func (m *memStore) DeleteSession(uuid.UUID) bool                 { return true }
func (m *memStore) IsExpire(uuid.UUID) bool                      { return false }
func (m *memStore) IsExpires([]uuid.UUID) uuid.UUIDs             { return nil }
func (m *memStore) SaveUser(id, _, login string, data map[string]any) bool {
	data["ck_id"] = id
	data["cv_login"] = login
	m.users = append(m.users, data)
	return true
}
func (m *memStore) DeleteUser(string, string) bool                 { return true }
func (m *memStore) LoadUser(string, string) (map[string]any, bool) { return nil, false }
func (m *memStore) LoadUsers(string) ([]map[string]any, bool)      { return m.users, true }
func (m *memStore) SaveCache(string, map[string]any) bool          { return true }
func (m *memStore) DeleteCache(string) bool                        { return true }
func (m *memStore) LoadCache(string) (map[string]any, bool)        { return nil, false }

func newCtx(store *memStore) plugin.Context {
	ctx := plugin.NewContext()
	ctx.SessionStore = store
	return ctx
}

type fakeDS struct {
	row    map[string]any
	ok     bool
	typ    db.DBType
	arrays [][]map[string]any
}

func (f *fakeDS) GetType() db.DBType                    { return f.typ }
func (f *fakeDS) GetParam() *share.Config               { return nil }
func (f *fakeDS) GetSchema() *string                    { return nil }
func (f *fakeDS) GetConnection() (db.Connection, error) { return nil, errNo("conn") }
func (f *fakeDS) Ping() bool                            { return false }
func (f *fakeDS) HandleResultWithQuery(context.Context, db.Query, db.OptionHandler) (*db.ResultConnection, error) {
	return nil, errNo("stream")
}
func (f *fakeDS) HandleArrayWithQuery(context.Context, db.Query, db.OptionHandler) ([]map[string]any, error) {
	if len(f.arrays) == 0 {
		return nil, errNo("array")
	}
	rows := f.arrays[0]
	f.arrays = f.arrays[1:]
	return rows, nil
}
func (f *fakeDS) HandleSingleWithQuery(context.Context, db.Query, db.OptionHandler) (map[string]any, bool, error) {
	return f.row, f.ok, nil
}

type errNo string

func (e errNo) Error() string { return string(e) }
