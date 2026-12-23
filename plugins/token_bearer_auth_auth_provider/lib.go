package main

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"share"
	"share/error_gate"
	"share/plugin"
	"share/utils"
	"strings"
	"time"
)

var Plugin = plugin.NewNullInitAuthProviderPlugin("token_bearer_auth", NewProviderPlugin)

type ProviderPlugin struct {
	plugin.AuthProviderPlugin
	name     string
	realm    string
	clientID string
	secret   string
	redirect string
	idKey    string
	grants   map[string][]string
	duration time.Duration
	http     *http.Client
}

func NewProviderPlugin(name string, param *share.Config) (plugin.AuthProviderPlugin, error) {
	realm, _ := param.GetString("realmUrl")
	clientID, _ := param.GetString("clientId")
	secret, _ := param.GetString("secret")
	redirect, _ := param.GetString("redirectUrl")
	idKey, _ := param.GetString("idKey")
	if idKey == "" {
		idKey = "sub"
	}
	raw, _ := param.GetString("sessionDuration")
	return &ProviderPlugin{
		AuthProviderPlugin: plugin.NewNullAuthProviderPlugin(name, param),
		name:               name,
		realm:              strings.TrimRight(realm, "/"),
		clientID:           clientID,
		secret:             secret,
		redirect:           redirect,
		idKey:              idKey,
		grants:             grantMap(param),
		duration:           utils.ParseDuration(raw, 60*time.Minute),
		http:               &http.Client{Timeout: 30 * time.Second},
	}, nil
}

func (p *ProviderPlugin) Init(reload bool) error {
	plugin.DebugInit(p.Name(), reload)
	if p.realm == "" || p.redirect == "" {
		return fmt.Errorf("realmUrl and redirectUrl are required")
	}
	return nil
}

func (p *ProviderPlugin) InitContext(ctx *plugin.Context) share.ProcessError {
	plugin.DebugRequest(ctx, p.Name(), "InitContext")
	if ctx.Action != plugin.AuthAction && ctx.Session == nil && ctx.Query.IsNeedSession() {
		return error_gate.REQUIRED_AUTH
	}
	if ctx.Action != plugin.AuthAction {
		return error_gate.UNSUPPORTED_METHOD
	}
	return nil
}

func (p *ProviderPlugin) ProcessAuth(ctx *plugin.Context) (*share.Session, share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessAuth")
	in := ctx.Query.GetInput()
	login, _ := (*in)["cv_login"].(string)
	pass, _ := (*in)["cv_password"].(string)
	if login == "" || pass == "" {
		return nil, p.redirectErr(ctx)
	}
	body, status, err := p.post(url.Values{
		"grant_type": {"password"}, "username": {login}, "password": {pass},
		"client_id": {p.clientID}, "client_secret": {p.secret},
	})
	if err != nil || status >= 400 {
		return nil, p.redirectErr(ctx)
	}
	access, _ := body["access_token"].(string)
	claims := claimsOf(access)
	if claims == nil {
		claims = body
	}
	return p.sessionFrom(ctx, claims, access)
}

func (p *ProviderPlugin) AfterSessionInit(ctx *plugin.Context) error {
	plugin.DebugRequest(ctx, p.Name(), "AfterSessionInit")
	if ctx.Action == plugin.AuthAction {
		return nil
	}
	token, ok := headerToken(ctx.RequestHeaders.Get("Authorization"))
	if !ok {
		return nil
	}
	if ctx.Session != nil && ctx.Session.Provider == p.name && ctx.Session.PrivateData["access_token_hash"] == tokenHash(token) {
		return nil
	}
	claims, status, err := p.userinfo(token)
	if err != nil || status >= 400 {
		if ctx.Session == nil {
			return error_gate.AUTH_UNAUTHORIZED
		}
		return nil
	}
	sess, err := p.sessionFrom(ctx, claims, token)
	if err != nil {
		return err
	}
	ctx.Session = sess
	return nil
}

func (p *ProviderPlugin) sessionFrom(ctx *plugin.Context, claims map[string]any, access string) (*share.Session, share.ProcessError) {
	id := strings.TrimSpace(fmt.Sprint(claims[p.idKey]))
	if id == "" || id == "<nil>" {
		return nil, error_gate.AUTH_UNAUTHORIZED
	}
	var actions []string
	for _, role := range rolesOf(claims) {
		actions = append(actions, p.grants[role]...)
	}
	sess, ok := ctx.SessionStore.CreateSession(id, p.name, p.duration, "", actions, map[string]any{"ck_id": id})
	if !ok || sess == nil {
		return nil, error_gate.AUTH_UNAUTHORIZED
	}
	sess.PrivateData["access_token_hash"] = tokenHash(access)
	return sess, nil
}

func (p *ProviderPlugin) redirectErr(ctx *plugin.Context) share.ProcessError {
	if flag(ctx, "jl_keycloak_use_redirect") == "1" {
		ctx.ResponseCode = http.StatusFound
		ctx.ResponseHeaders.Set("Location", p.redirect)
		return share.NewProcessError(http.StatusFound, "")
	}
	return error_gate.REDIRECT_MESSAGE(p.redirect)
}

func (p *ProviderPlugin) post(form url.Values) (map[string]any, int, error) {
	req, err := http.NewRequest(http.MethodPost, p.realm+"/protocol/openid-connect/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return p.do(req)
}

func (p *ProviderPlugin) userinfo(token string) (map[string]any, int, error) {
	req, err := http.NewRequest(http.MethodGet, p.realm+"/protocol/openid-connect/userinfo", nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return p.do(req)
}

func (p *ProviderPlugin) do(req *http.Request) (map[string]any, int, error) {
	resp, err := p.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	return body, resp.StatusCode, nil
}

func flag(ctx *plugin.Context, key string) string {
	if v, _ := ctx.Params[key].(string); v != "" {
		return v
	}
	if v := ctx.QueryParams[key]; v != "" {
		return v
	}
	if v, _ := (*ctx.Query.GetInput())[key].(string); v != "" {
		return v
	}
	return ""
}

func tokenHash(token string) string {
	sum := md5.Sum([]byte(token))
	return hex.EncodeToString(sum[:])
}

func rolesOf(claims map[string]any) []string {
	realm, _ := claims["realm_access"].(map[string]any)
	raw, _ := realm["roles"].([]any)
	out := make([]string, 0, len(raw))
	for _, role := range raw {
		out = append(out, fmt.Sprint(role))
	}
	return out
}

func claimsOf(token string) map[string]any {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil
	}
	var claims map[string]any
	if json.Unmarshal(raw, &claims) != nil {
		return nil
	}
	return claims
}

func headerToken(header string) (string, bool) {
	scheme, value, ok := strings.Cut(strings.TrimSpace(header), " ")
	if !ok {
		return "", false
	}
	switch strings.ToLower(scheme) {
	case "bearer":
		return value, value != ""
	case "basic":
		raw, err := base64.StdEncoding.DecodeString(value)
		if err != nil {
			return "", false
		}
		_, pass, found := strings.Cut(string(raw), ":")
		if !found {
			return string(raw), true
		}
		return pass, pass != ""
	default:
		return "", false
	}
}

func grantMap(param *share.Config) map[string][]string {
	out := map[string][]string{}
	arr, ok := param.GetConfigArray("mapKeyCloakGrant")
	if !ok {
		return out
	}
	for _, c := range arr {
		role, _ := c.GetString("role")
		action, _ := c.GetString("action")
		if role != "" {
			out[role] = append(out[role], action)
		}
	}
	return out
}
