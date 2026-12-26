package main

import (
	"encoding/base64"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAdAuth(t *testing.T) {
	cfg := share.NewConfig()
	cfg.Set("adUrl", "ldap://dc")
	cfg.Set("adLogin", "svc")
	cfg.Set("adPassword", "svc-pass")
	cfg.Set("adMapGroups", []any{map[string]any{"group": "admins", "action": "10"}})
	cfg.Set("adMapUserAttr", []any{map[string]any{"inKey": "cn", "outKey": "cv_name"}})
	pl, err := NewProviderPlugin("ad_auth", cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*ProviderPlugin)
	p.auth = func(user, pass string) (bool, error) { return user == "ann" && pass == "pw", nil }
	p.members = func(group string) ([]ldapEntry, error) {
		return []ldapEntry{{SID: "S1", Login: "ann", Attrs: map[string]string{"cn": "Ann"}, Groups: []string{group}}}, nil
	}
	p.find = func(string) (*ldapEntry, error) { return nil, nil }
	store := &memStore{}
	if err = p.Init(false); err != nil {
		t.Fatal(err)
	}
	if err = p.InitSessionStore(store); err != nil {
		t.Fatal(err)
	}
	if len(store.users) != 1 || store.users[0]["cv_name"] != "Ann" {
		t.Fatalf("catalog %#v", store.users)
	}

	ctx := newCtx(store)
	ctx.Action = plugin.StreamAction
	if err := p.InitContext(&ctx); err != error_gate.UNSUPPORTED_METHOD {
		t.Fatalf("action %v", err)
	}
	ctx.Action = plugin.AuthAction
	ctx.Query = db.NewQuery("auth")
	(*ctx.Query.GetInput())["cv_login"] = "ann"
	(*ctx.Query.GetInput())["cv_password"] = "pw"
	sess, perr := p.ProcessAuth(&ctx)
	if perr != nil || sess.Id != "S1" || strings.Join(sess.Action, ",") != "10" {
		t.Fatalf("sess %+v err %v", sess, perr)
	}

	ctx = newCtx(store)
	ctx.Action = plugin.StreamAction
	ctx.RequestHeaders.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("ann:"+gssPassword)))
	if err = p.AfterSessionInit(&ctx); err != nil || ctx.Session == nil || ctx.Session.Id != "S1" {
		t.Fatalf("gss %v %v", ctx.Session, err)
	}

	bad, e := NewProviderPlugin("ad_auth", share.NewConfig())
	if e != nil {
		t.Fatal(e)
	}
	if err = bad.Init(false); err == nil {
		t.Fatal("expected missing ldap params")
	}
}

type memStore struct {
	users []map[string]any
}

func (m *memStore) CreateSession(id string, provider string, duration time.Duration, login string, action []string, data map[string]any) (*share.Session, bool) {
	s := share.NewSession()
	s.Id = id
	s.Provider = provider
	s.Login = login
	s.Action = action
	s.Data = data
	s.Duration = duration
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
