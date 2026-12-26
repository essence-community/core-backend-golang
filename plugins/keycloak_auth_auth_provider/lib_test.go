package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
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
	cfg.Set("grantManagerConfig", map[string]any{"isIgnoreCheckSignature": true})
	cfg.Set("isSaveToken", true)
	cfg.Set("isEnableRecursiveAuth", true)
	cfg.Set("mapKeyCloakGrant", []any{map[string]any{"role": "admin", "action": "10"}})
	cfg.Set("mapKeyCloakGrantRole", []any{map[string]any{"grant": "realm:admin", "role": "Администратор"}})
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
	store.cache = map[string]map[string]any{"role_user": {"Администратор": []any{float64(514)}}}
	sess, perr := p.ProcessAuth(&ctx)
	if perr != nil || sess.Id != "user-1" || strings.Join(sess.Action, ",") != "10,514" || sess.PrivateData["access_token"] != token {
		t.Fatalf("password %+v %v", sess, perr)
	}
	roles, _ := sess.Data["ca_role"].([]string)
	if strings.Join(roles, ",") != "Администратор" {
		t.Fatalf("roles %#v", sess.Data["ca_role"])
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

type memStore struct {
	deleted int
	cache   map[string]map[string]any
}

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

func newCtx(store *memStore) plugin.Context {
	ctx := plugin.NewContext()
	ctx.SessionStore = store
	return ctx
}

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
	cfg.Set("isTokenBearer", true)
	cfg.Set("grantManagerConfig", map[string]any{"isIgnoreCheckSignature": true})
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

func TestNeedRefreshOff(t *testing.T) {
	old := jwt(map[string]any{"exp": time.Now().Add(-time.Hour).Unix()})
	fresh := jwt(map[string]any{"exp": time.Now().Add(time.Hour).Unix()})
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	cfg := share.NewConfig()
	cfg.Set("realmUrl", srv.URL)
	cfg.Set("needRefreshToken", false)
	cfg.Set("grantManagerConfig", map[string]any{"isIgnoreCheckSignature": true})
	pl, err := NewProviderPlugin("keycloak_auth", cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*ProviderPlugin)
	p.http = srv.Client()
	store := &memStore{}
	ctx := newCtx(store)
	mine := share.NewSession()
	mine.Provider = p.name
	mine.PrivateData["access_token"] = old
	mine.PrivateData["refresh_token"] = fresh
	ctx.Session = &mine
	if err = p.AfterSessionInit(&ctx); err != nil || hits != 0 || ctx.Session.PrivateData["refresh_token"] != fresh {
		t.Fatalf("refresh off hits %d err %v sess %#v", hits, err, ctx.Session)
	}
}

func TestJWKSAndAdmin(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	token := signJWT(key, map[string]any{"sub": "user-1", "realm_access": map[string]any{"roles": []any{"admin"}}, "iat": time.Now().Unix()})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/certs") {
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{jwkOf(key)}})
			return
		}
		if strings.HasSuffix(r.URL.Path, "/token") {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": token})
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	cfg := share.NewConfig()
	cfg.Set("realmUrl", srv.URL)
	cfg.Set("clientId", "app")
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
	if perr != nil || sess.Id != "user-1" {
		t.Fatalf("jwks login %+v %v", sess, perr)
	}

	sid := uuid.New()
	logout := signJWT(key, map[string]any{"action": "LOGOUT", "adapterSessionIds": []any{sid.String()}, "iat": time.Now().Unix()})
	ctx = newCtx(store)
	ctx.Params["jv_keycloak_path_callback"] = "k_logout"
	ctx.Params["json"] = logout
	err = p.AfterSessionInit(&ctx)
	if err == nil || err.(share.ProcessError).GetCode() != 200 || store.deleted != 1 {
		t.Fatalf("logout %v deleted %d", err, store.deleted)
	}

	nb := signJWT(key, map[string]any{"action": "PUSH_NOT_BEFORE", "notBefore": float64(time.Now().Unix()), "iat": time.Now().Unix()})
	ctx = newCtx(store)
	ctx.Params["jv_keycloak_path_callback"] = "k_push_not_before"
	ctx.Params["raw"] = []byte(nb)
	err = p.AfterSessionInit(&ctx)
	if err == nil || err.(share.ProcessError).GetCode() != 200 || p.notBefore == 0 {
		t.Fatalf("notBefore %v %d", err, p.notBefore)
	}

	bad := signJWT(key, map[string]any{"sub": "user-1", "iat": int64(1)})
	if _, err = p.verifyJWT(bad); err == nil {
		t.Fatal("expected stale token")
	}
}

func signJWT(key *rsa.PrivateKey, claims map[string]any) string {
	h, _ := json.Marshal(map[string]any{"alg": "RS256", "kid": "k1"})
	b, _ := json.Marshal(claims)
	head := base64.RawURLEncoding.EncodeToString(h)
	body := base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(head + "." + body))
	sig, _ := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	return head + "." + body + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestProxyURL(t *testing.T) {
	token := jwt(map[string]any{"sub": "user-1"})
	var realmHits, proxyHits int
	realm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		realmHits++
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer realm.Close()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyHits++
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": token})
	}))
	defer proxy.Close()

	cfg := share.NewConfig()
	cfg.Set("realmUrl", realm.URL)
	cfg.Set("grantManagerConfig", map[string]any{"proxyUrl": proxy.URL, "isIgnoreCheckSignature": true})
	pl, err := NewProviderPlugin("keycloak_auth", cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*ProviderPlugin)
	p.http = proxy.Client()
	store := &memStore{}
	ctx := newCtx(store)
	ctx.Action = plugin.AuthAction
	(*ctx.Query.GetInput())["cv_login"] = "ann"
	(*ctx.Query.GetInput())["cv_password"] = "pw"
	sess, perr := p.ProcessAuth(&ctx)
	if perr != nil || sess.Id != "user-1" || proxyHits != 1 || realmHits != 0 {
		t.Fatalf("proxy sess %+v err %v proxy %d realm %d", sess, perr, proxyHits, realmHits)
	}
	if !strings.Contains(p.loginURL(), realm.URL) {
		t.Fatalf("login %s", p.loginURL())
	}
}

func TestSaveToken(t *testing.T) {
	token := jwt(map[string]any{"sub": "user-1"})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": token, "refresh_token": "r"})
	}))
	defer srv.Close()

	auth := func(save bool) (*share.Session, *snapStore) {
		cfg := share.NewConfig()
		cfg.Set("realmUrl", srv.URL)
		cfg.Set("clientId", "app")
		cfg.Set("secret", "sec")
		cfg.Set("grantManagerConfig", map[string]any{"isIgnoreCheckSignature": true})
		cfg.Set("isSaveToken", save)
		pl, err := NewProviderPlugin("keycloak_auth", cfg)
		if err != nil {
			t.Fatal(err)
		}
		p := pl.(*ProviderPlugin)
		p.http = srv.Client()
		store := &snapStore{}
		ctx := newCtx(&store.memStore)
		ctx.SessionStore = store
		ctx.Action = plugin.AuthAction
		(*ctx.Query.GetInput())["cv_login"] = "ann"
		(*ctx.Query.GetInput())["cv_password"] = "pw"
		sess, perr := p.ProcessAuth(&ctx)
		if perr != nil {
			t.Fatal(perr)
		}
		return sess, store
	}

	sess, store := auth(true)
	got, ok := store.LoadSession(sess.SessionId)
	if !ok || got.PrivateData["access_token"] != token || got.PrivateData["refresh_token"] != "r" {
		t.Fatalf("saved %#v", got)
	}
	sess, store = auth(false)
	got, ok = store.LoadSession(sess.SessionId)
	if !ok || got.PrivateData["access_token"] != nil || got.PrivateData["refresh_token"] != nil {
		t.Fatalf("not saved %#v", got)
	}
}

// snapStore пишет сессию в JSON, как БД-хранилище: CreateSession без повторного Save теряет PrivateData.
type snapStore struct {
	memStore
	raw []byte
}

func (s *snapStore) CreateSession(id, provider string, duration time.Duration, login string, action []string, data map[string]any) (*share.Session, bool) {
	sess, ok := s.memStore.CreateSession(id, provider, duration, login, action, data)
	s.SaveSession(sess)
	return sess, ok
}

func (s *snapStore) SaveSession(sess *share.Session) bool {
	s.raw, _ = json.Marshal(sess)
	return true
}

func (s *snapStore) LoadSession(id uuid.UUID) (*share.Session, bool) {
	var sess share.Session
	if json.Unmarshal(s.raw, &sess) != nil || sess.SessionId != id {
		return nil, false
	}
	return &sess, true
}

func TestMultitenant(t *testing.T) {
	var mainHits, otherHits int
	main := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mainHits++
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer main.Close()
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		otherHits++
		_ = json.NewEncoder(w).Encode(map[string]any{"sub": "user-2"})
	}))
	defer other.Close()
	token := jwt(map[string]any{"sub": "user-2", "iss": other.URL})

	cfg := share.NewConfig()
	cfg.Set("realmUrl", main.URL)
	cfg.Set("clientId", "app")
	cfg.Set("grantManagerConfig", map[string]any{"isIgnoreCheckSignature": true})
	cfg.Set("grantManagerConfigs", []any{map[string]any{"grantManagerConfig": map[string]any{
		"realmUrl": other.URL, "clientId": "other", "isIgnoreCheckSignature": true,
	}}})
	pl, err := NewProviderPlugin("keycloak_auth", cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*ProviderPlugin)
	p.http = other.Client()
	store := &memStore{}
	ctx := newCtx(store)
	ctx.RequestHeaders.Set("Authorization", "Bearer "+token)
	if err = p.AfterSessionInit(&ctx); err != nil || ctx.Session == nil || ctx.Session.Id != "user-2" {
		t.Fatalf("tenant %v %v", ctx.Session, err)
	}
	if ctx.Session.Data["realm"] != other.URL || ctx.Session.Data["client_id"] != "other" || otherHits != 1 || mainHits != 0 {
		t.Fatalf("route %#v other %d main %d", ctx.Session.Data, otherHits, mainHits)
	}
}

func jwkOf(key *rsa.PrivateKey) map[string]any {
	return map[string]any{
		"kid": "k1",
		"kty": "RSA",
		"n":   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
		"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
	}
}
