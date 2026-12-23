package main

import (
	"encoding/base64"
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

var Plugin = plugin.NewNullInitAuthProviderPlugin("keycloak_auth", NewProviderPlugin)

type ProviderPlugin struct {
	plugin.AuthProviderPlugin
	name      string
	realm     string
	clientID  string
	secret    string
	redirect  string
	idKey     string
	paramName string
	saveToken bool
	recursive bool
	grants    map[string][]string
	attrs     [][2]string
	duration  time.Duration
	http      *http.Client
	now       func() time.Time
}

func NewProviderPlugin(name string, param *share.Config) (plugin.AuthProviderPlugin, error) {
	realm, _ := param.GetString("realmUrl")
	if g, ok := param.GetConfig("grantManagerConfig"); ok {
		if v, ok := g.GetString("realmUrl"); ok && v != "" {
			realm = v
		}
	}
	clientID, _ := param.GetString("clientId")
	secret, _ := param.GetString("secret")
	redirect, _ := param.GetString("redirectUri")
	idKey, _ := param.GetString("idKey")
	if idKey == "" {
		idKey = "sub"
	}
	paramName, _ := param.GetString("keyCloakParamName")
	if paramName == "" {
		paramName = "jt_keycloak"
	}
	save, _ := param.GetBool("isSaveToken")
	recursive, _ := param.GetBool("isEnableRecursiveAuth")
	raw, _ := param.GetString("sessionDuration")
	return &ProviderPlugin{
		AuthProviderPlugin: plugin.NewNullAuthProviderPlugin(name, param),
		name:               name,
		realm:              strings.TrimRight(realm, "/"),
		clientID:           clientID,
		secret:             secret,
		redirect:           redirect,
		idKey:              idKey,
		paramName:          paramName,
		saveToken:          save,
		recursive:          recursive,
		grants:             grantMap(param),
		attrs:              attrPairs(param),
		duration:           utils.ParseDuration(raw, 60*time.Minute),
		http:               &http.Client{Timeout: 30 * time.Second},
		now:                time.Now,
	}, nil
}

func (p *ProviderPlugin) Init(reload bool) error {
	plugin.DebugInit(p.Name(), reload)
	if p.realm == "" {
		return fmt.Errorf("realmUrl is required")
	}
	return nil
}

func (p *ProviderPlugin) InitContext(ctx *plugin.Context) share.ProcessError {
	plugin.DebugRequest(ctx, p.Name(), "InitContext")
	if ctx.Action != plugin.AuthAction && codeOf(ctx, p.paramName) == "" {
		return error_gate.UNSUPPORTED_METHOD
	}
	return nil
}

func (p *ProviderPlugin) ProcessAuth(ctx *plugin.Context) (*share.Session, share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessAuth")
	if code := codeOf(ctx, p.paramName); code != "" {
		sess, err := p.exchange(ctx, "authorization_code", url.Values{"code": {code}, "redirect_uri": {p.redirect}})
		return sess, err
	}
	in := ctx.Query.GetInput()
	login, _ := (*in)["cv_login"].(string)
	pass, _ := (*in)["cv_password"].(string)
	if login == "" || pass == "" {
		return nil, p.redirectErr()
	}
	return p.exchange(ctx, "password", url.Values{"username": {login}, "password": {pass}})
}

func (p *ProviderPlugin) ProcessSingle(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessSingle")
	code := codeOf(ctx, p.paramName)
	if code == "" {
		return nil, p.redirectErr()
	}
	sess, err := p.exchange(ctx, "authorization_code", url.Values{"code": {code}, "redirect_uri": {p.redirect}})
	if err != nil {
		return nil, err
	}
	ctx.Session = sess
	return share.NewSingleResultWithData(sess.Data), nil
}

func (p *ProviderPlugin) ProcessStream(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessStream")
	return p.ProcessSingle(ctx)
}

func (p *ProviderPlugin) AfterSessionInit(ctx *plugin.Context) error {
	plugin.DebugRequest(ctx, p.Name(), "AfterSessionInit")
	if ctx.Action == plugin.AuthAction {
		return nil
	}
	if p.bothExpired(ctx) {
		ctx.SessionStore.DeleteSession(ctx.Session.SessionId)
		ctx.Session = nil
		return p.redirectErr()
	}
	if err := p.refresh(ctx); err != nil {
		return err
	}
	token, ok := headerToken(ctx.RequestHeaders.Get("Authorization"))
	if ok {
		claims, status, err := p.userinfo(token)
		if err != nil || status >= 400 {
			if ctx.Session != nil && ctx.Session.Provider == p.name {
				ctx.SessionStore.DeleteSession(ctx.Session.SessionId)
				ctx.Session = nil
			}
			return nil
		}
		sess, err := p.sessionFrom(ctx, claims, token, "")
		if err != nil {
			return err
		}
		ctx.Session = sess
		return nil
	}
	if ctx.Session == nil && (ctx.Query.IsNeedSession() || (p.recursive && strings.EqualFold(ctx.QueryName, "getsessiondata"))) {
		return p.redirectErr()
	}
	return nil
}

func (p *ProviderPlugin) exchange(ctx *plugin.Context, grant string, extra url.Values) (*share.Session, share.ProcessError) {
	form := url.Values{"grant_type": {grant}, "client_id": {p.clientID}, "client_secret": {p.secret}}
	for k, v := range extra {
		form[k] = v
	}
	body, status, err := p.post("/protocol/openid-connect/token", form)
	if err != nil || status >= 400 {
		return nil, p.redirectErr()
	}
	access, _ := body["access_token"].(string)
	refresh, _ := body["refresh_token"].(string)
	claims := claimsOf(access)
	if claims == nil {
		claims = body
	}
	return p.sessionFrom(ctx, claims, access, refresh)
}

func (p *ProviderPlugin) sessionFrom(ctx *plugin.Context, claims map[string]any, access, refresh string) (*share.Session, share.ProcessError) {
	id := strings.TrimSpace(fmt.Sprint(claims[p.idKey]))
	if id == "" || id == "<nil>" {
		return nil, p.redirectErr()
	}
	data := map[string]any{"ck_id": id}
	for _, pair := range p.attrs {
		if v, ok := claims[pair[0]]; ok {
			data[pair[1]] = v
		}
	}
	login, _ := data["cv_login"].(string)
	sess, ok := ctx.SessionStore.CreateSession(id, p.name, p.duration, login, p.actions(claims), data)
	if !ok || sess == nil {
		return nil, error_gate.AUTH_UNAUTHORIZED
	}
	if p.saveToken {
		sess.PrivateData["access_token"] = access
		if refresh != "" {
			sess.PrivateData["refresh_token"] = refresh
		}
	}
	return sess, nil
}

func (p *ProviderPlugin) actions(claims map[string]any) []string {
	var out []string
	for _, role := range rolesOf(claims) {
		out = append(out, p.grants[role]...)
	}
	return out
}

func (p *ProviderPlugin) bothExpired(ctx *plugin.Context) bool {
	if ctx.Session == nil || ctx.Session.Provider != p.name {
		return false
	}
	access, _ := ctx.Session.PrivateData["access_token"].(string)
	refresh, _ := ctx.Session.PrivateData["refresh_token"].(string)
	if access == "" || refresh == "" {
		return false
	}
	return expired(access, p.now()) && expired(refresh, p.now())
}

func (p *ProviderPlugin) refresh(ctx *plugin.Context) error {
	if ctx.Session == nil || ctx.Session.Provider != p.name {
		return nil
	}
	access, _ := ctx.Session.PrivateData["access_token"].(string)
	refresh, _ := ctx.Session.PrivateData["refresh_token"].(string)
	if access == "" || refresh == "" || !expired(access, p.now()) || expired(refresh, p.now()) {
		return nil
	}
	body, status, err := p.post("/protocol/openid-connect/token", url.Values{
		"grant_type": {"refresh_token"}, "refresh_token": {refresh},
		"client_id": {p.clientID}, "client_secret": {p.secret},
	})
	if err != nil || status >= 400 {
		ctx.SessionStore.DeleteSession(ctx.Session.SessionId)
		ctx.Session = nil
		return p.redirectErr()
	}
	if v, _ := body["access_token"].(string); v != "" {
		ctx.Session.PrivateData["access_token"] = v
	}
	if v, _ := body["refresh_token"].(string); v != "" {
		ctx.Session.PrivateData["refresh_token"] = v
	}
	return nil
}

func (p *ProviderPlugin) post(path string, form url.Values) (map[string]any, int, error) {
	req, err := http.NewRequest(http.MethodPost, p.realm+path, strings.NewReader(form.Encode()))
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

func (p *ProviderPlugin) loginURL() string {
	u, err := url.Parse(p.realm + "/protocol/openid-connect/auth")
	if err != nil {
		return p.realm
	}
	q := u.Query()
	q.Set("client_id", p.clientID)
	q.Set("redirect_uri", p.redirect)
	u.RawQuery = q.Encode()
	return u.String()
}

func (p *ProviderPlugin) redirectErr() share.ProcessError {
	return error_gate.REDIRECT_MESSAGE(p.loginURL())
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

func expired(token string, now time.Time) bool {
	claims := claimsOf(token)
	if claims == nil {
		return true
	}
	switch v := claims["exp"].(type) {
	case float64:
		return now.Unix() >= int64(v)
	case int64:
		return now.Unix() >= v
	default:
		return false
	}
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
			return string(raw), string(raw) != ""
		}
		return pass, pass != ""
	default:
		return "", false
	}
}

func codeOf(ctx *plugin.Context, name string) string {
	if v, _ := ctx.Params[name].(string); v != "" && v != "1" {
		return v
	}
	if v := ctx.QueryParams[name]; v != "" && v != "1" {
		return v
	}
	if ctx.Query.GetInput() != nil {
		if v, _ := (*ctx.Query.GetInput())[name].(string); v != "" && v != "1" {
			return v
		}
	}
	return ""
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

func attrPairs(param *share.Config) [][2]string {
	arr, ok := param.GetConfigArray("mapKeyCloakUserInfo")
	if !ok {
		return nil
	}
	out := make([][2]string, 0, len(arr))
	for _, c := range arr {
		in, _ := c.GetString("inKey")
		outK, _ := c.GetString("outKey")
		out = append(out, [2]string{in, outK})
	}
	return out
}
