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

func TestTokenBearer(t *testing.T) {
	token := jwt(map[string]any{"sub": "user-1", "realm_access": map[string]any{"roles": []any{"admin"}}})
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if strings.HasSuffix(r.URL.Path, "/token") {
			_ = r.ParseForm()
			if r.Form.Get("username") == "ann" {
				_ = json.NewEncoder(w).Encode(map[string]any{"access_token": token})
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
	cfg.Set("redirectUrl", "https://app/login")
	cfg.Set("mapKeyCloakGrant", []any{map[string]any{"role": "admin", "action": "10"}})
	pl, err := NewProviderPlugin("token_bearer_auth", cfg)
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
	if perr != nil || sess.Id != "user-1" || strings.Join(sess.Action, ",") != "10" {
		t.Fatalf("password %+v %v", sess, perr)
	}

	hits = 0
	(*ctx.Query.GetInput())["cv_password"] = ""
	_, perr = p.ProcessAuth(&ctx)
	if perr == nil || perr.Error() != "https://app/login" || perr.GetCode() != 302 || hits != 0 || ctx.ResponseHeaders.Get("Location") != "" {
		t.Fatalf("redirect message %v hits %d", perr, hits)
	}
	(*ctx.Query.GetInput())["jl_keycloak_use_redirect"] = "1"
	_, perr = p.ProcessAuth(&ctx)
	if perr == nil || perr.Error() != "" || ctx.ResponseCode != 302 || ctx.ResponseHeaders.Get("Location") != "https://app/login" {
		t.Fatalf("http redirect %v code %d loc %s", perr, ctx.ResponseCode, ctx.ResponseHeaders.Get("Location"))
	}

	ctx = newCtx(store)
	hits = 0
	ctx.RequestHeaders.Set("Authorization", "Bearer good")
	if err = p.AfterSessionInit(&ctx); err != nil || ctx.Session == nil || ctx.Session.Id != "user-1" || hits != 1 {
		t.Fatalf("bearer %v hits %d err %v", ctx.Session, hits, err)
	}
	if err = p.AfterSessionInit(&ctx); err != nil || hits != 1 {
		t.Fatalf("same hash hits %d err %v", hits, err)
	}

	ctx = newCtx(store)
	other := share.NewSession()
	other.Provider = "other"
	other.Id = "keep"
	ctx.Session = &other
	ctx.RequestHeaders.Set("Authorization", "Bearer bad")
	if err = p.AfterSessionInit(&ctx); err != nil || ctx.Session.Id != "keep" {
		t.Fatalf("foreign %v %v", ctx.Session, err)
	}

	ctx = newCtx(store)
	ctx.RequestHeaders.Set("Authorization", "Bearer bad")
	if err = p.AfterSessionInit(&ctx); err != error_gate.AUTH_UNAUTHORIZED {
		t.Fatalf("deny %v", err)
	}

	ctx = newCtx(store)
	ctx.Query.SetIsNeedSession(true)
	if p.InitContext(&ctx) != error_gate.REQUIRED_AUTH {
		t.Fatal("expected required auth")
	}
	ctx.Session = sess
	ctx.Query.SetIsNeedSession(false)
	if p.InitContext(&ctx) != error_gate.UNSUPPORTED_METHOD {
		t.Fatal("expected unsupported")
	}
}

func jwt(claims map[string]any) string {
	b, _ := json.Marshal(claims)
	return base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`)) + "." + base64.RawURLEncoding.EncodeToString(b) + ".x"
}

type memStore struct{}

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
