package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"share"
	"share/error_gate"
	"share/plugin"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestKeycloak(t *testing.T) {
	token := jwt(map[string]any{"sub": "user-1", "realm_access": map[string]any{"roles": []any{"admin"}}})
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if strings.HasSuffix(r.URL.Path, "/token") {
			_ = r.ParseForm()
			switch r.Form.Get("grant_type") {
			case "password":
				if r.Form.Get("username") == "ann" && r.Form.Get("password") == "pw" {
					_ = json.NewEncoder(w).Encode(map[string]any{"access_token": token, "refresh_token": "r"})
					return
				}
			case "authorization_code":
				if r.Form.Get("code") == "ok" {
					_ = json.NewEncoder(w).Encode(map[string]any{"access_token": token})
					return
				}
			case "refresh_token":
				_ = json.NewEncoder(w).Encode(map[string]any{"access_token": token, "refresh_token": "new"})
				return
			}
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Header.Get("Authorization") == "Bearer good" {
			_ = json.NewEncoder(w).Encode(map[string]any{"sub": "user-1", "realm_access": map[string]any{"roles": []any{"admin"}}})
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	cfg := share.NewConfig()
	cfg.Set("realmUrl", srv.URL)
	cfg.Set("clientId", "app")
	cfg.Set("secret", "sec")
	cfg.Set("redirectUri", "https://app/cb")
	cfg.Set("isSaveToken", true)
	cfg.Set("isEnableRecursiveAuth", true)
	cfg.Set("mapKeyCloakGrant", []any{map[string]any{"role": "admin", "action": "10"}})
	pl, err := NewProviderPlugin("keycloak_auth", cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*ProviderPlugin)
	p.http = srv.Client()
	store := &memStore{}

	ctx := newCtx(store)
	ctx.Action = plugin.AuthAction
	(*ctx.Query.GetInput())["cv_login"] = "ann"
	(*ctx.Query.GetInput())["cv_password"] = "pw"
	sess, perr := p.ProcessAuth(&ctx)
	if perr != nil || sess.Id != "user-1" || strings.Join(sess.Action, ",") != "10" || sess.PrivateData["access_token"] != token {
		t.Fatalf("password %+v %v", sess, perr)
	}

	hits = 0
	(*ctx.Query.GetInput())["cv_password"] = ""
	if _, perr = p.ProcessAuth(&ctx); perr == nil || perr.GetCode() != 302 || hits != 0 || !strings.Contains(perr.Error(), "client_id=app") {
		t.Fatalf("empty %v hits %d", perr, hits)
	}

	ctx = newCtx(store)
	ctx.RequestHeaders.Set("Authorization", "Bearer good")
	if err = p.AfterSessionInit(&ctx); err != nil || ctx.Session == nil || ctx.Session.Id != "user-1" {
		t.Fatalf("bearer %v %v", ctx.Session, err)
	}

	ctx = newCtx(store)
	other := share.NewSession()
	other.Provider = "other"
	other.Id = "keep"
	ctx.Session = &other
	ctx.RequestHeaders.Set("Authorization", "Bearer bad")
	if err = p.AfterSessionInit(&ctx); err != nil || ctx.Session == nil || ctx.Session.Id != "keep" || store.deleted != 0 {
		t.Fatalf("foreign %v deleted %d err %v", ctx.Session, store.deleted, err)
	}

	ctx = newCtx(store)
	old := jwt(map[string]any{"exp": time.Now().Add(-time.Hour).Unix()})
	mine := share.NewSession()
	mine.Provider = p.name
	mine.PrivateData["access_token"] = old
	mine.PrivateData["refresh_token"] = old
	ctx.Session = &mine
	if err = p.AfterSessionInit(&ctx); err == nil || err.(share.ProcessError).GetCode() != 302 || ctx.Session != nil || store.deleted != 1 {
		t.Fatalf("expired %v sess %v deleted %d", err, ctx.Session, store.deleted)
	}

	ctx = newCtx(store)
	fresh := jwt(map[string]any{"exp": time.Now().Add(time.Hour).Unix()})
	mine = share.NewSession()
	mine.Provider = p.name
	mine.PrivateData["access_token"] = old
	mine.PrivateData["refresh_token"] = fresh
	ctx.Session = &mine
	if err = p.AfterSessionInit(&ctx); err != nil || ctx.Session.PrivateData["refresh_token"] != "new" {
		t.Fatalf("refresh %v %#v", err, ctx.Session)
	}

	ctx = newCtx(store)
	ctx.Params["jt_keycloak"] = "ok"
	res, perr := p.ProcessSingle(&ctx)
	if perr != nil {
		t.Fatal(perr)
	}
	row := (<-res.Result).(map[string]any)
	if row["ck_id"] != "user-1" {
		t.Fatalf("callback %#v", row)
	}

	ctx = newCtx(store)
	ctx.Query.SetIsNeedSession(true)
	if err = p.AfterSessionInit(&ctx); err == nil || err.(share.ProcessError).GetCode() != 302 {
		t.Fatalf("need session %v", err)
	}
	ctx.Action = plugin.StreamAction
	if p.InitContext(&ctx) != error_gate.UNSUPPORTED_METHOD {
		t.Fatal("expected unsupported")
	}
}

func jwt(claims map[string]any) string {
	b, _ := json.Marshal(claims)
	return base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`)) + "." + base64.RawURLEncoding.EncodeToString(b) + ".x"
}

type memStore struct{ deleted int }

func (m *memStore) CreateSession(id, provider string, duration time.Duration, login string, action []string, data map[string]any) (*share.Session, bool) {
	s := share.NewSession()
	s.Id, s.Provider, s.Login, s.Action, s.Data, s.Duration = id, provider, login, action, data, duration
	return &s, true
}
func (m *memStore) LoadSession(uuid.UUID) (*share.Session, bool) { return nil, false }
func (m *memStore) SaveSession(*share.Session) bool              { return true }
func (m *memStore) DeleteSession(uuid.UUID) bool                 { m.deleted++; return true }
func (m *memStore) IsExpire(uuid.UUID) bool                      { return false }
func (m *memStore) IsExpires([]uuid.UUID) uuid.UUIDs             { return nil }
func (m *memStore) SaveUser(string, string, string, map[string]any) bool {
	return true
}
func (m *memStore) DeleteUser(string, string) bool                 { return true }
func (m *memStore) LoadUser(string, string) (map[string]any, bool) { return nil, false }
func (m *memStore) LoadUsers(string) ([]map[string]any, bool)      { return nil, false }
func (m *memStore) SaveCache(string, map[string]any) bool          { return true }
func (m *memStore) DeleteCache(string) bool                        { return true }
func (m *memStore) LoadCache(string) (map[string]any, bool)        { return nil, false }

func newCtx(store *memStore) plugin.Context {
	ctx := plugin.NewContext()
	ctx.SessionStore = store
	return ctx
}
