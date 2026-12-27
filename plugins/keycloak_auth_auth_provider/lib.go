package main

import (
	"crypto"
	"crypto/md5"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"share"
	"share/error_gate"
	"share/plugin"
	"share/utils"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

var Plugin = plugin.NewNullInitAuthProviderPlugin("keycloak_auth", NewProviderPlugin)

// ProviderPlugin — сессия Keycloak: пароль, Bearer и, если не bearer-only, код авторизации.
type ProviderPlugin struct {
	plugin.AuthProviderPlugin
	name       string
	realm      string
	proxy      string
	clientID   string
	secret     string
	redirect   string
	idKey      string
	paramName  string
	saveToken  bool
	recursive  bool
	bearer     bool
	refresh    bool
	grants     map[string][]string
	grantRoles [][2]string
	attrs      [][2]string
	duration   time.Duration
	http       *http.Client
	now        func() time.Time
	adminParam string
	ignoreSig  bool
	pubKey     *rsa.PublicKey
	certsURL   string
	jwks       map[string]*rsa.PublicKey
	jwksMu     sync.Mutex
	notBefore  int64
	extra      map[string]*realmAuth
}

// realmAuth — отдельный realm из grantManagerConfigs: свой URL, клиент и ключи проверки.
type realmAuth struct {
	realm, proxy, clientID, secret string
	ignore                         bool
	pub                            *rsa.PublicKey
	certs                          string
	jwks                           map[string]*rsa.PublicKey
	mu                             sync.Mutex
}

// NewProviderPlugin читает параметры Keycloak и TokenBearer; isTokenBearer включает режим bearer-only.
func NewProviderPlugin(name string, param *share.Config) (plugin.AuthProviderPlugin, error) {
	realm, clientID, secret := grantCreds(param)
	redirect, _ := param.GetString("redirectUri")
	if redirect == "" {
		redirect, _ = param.GetString("redirectUrl")
	}
	idKey, _ := param.GetString("idKey")
	if idKey == "" {
		idKey = "sub"
	}
	paramName, _ := param.GetString("keyCloakParamName")
	if paramName == "" {
		paramName = "jt_keycloak"
	}
	save, _ := param.GetBool("isSaveToken")
	bearer, _ := param.GetBool("isTokenBearer")
	recursive := recursiveAuth(param)
	refresh := !bearer
	if v, ok := param.GetBool("needRefreshToken"); ok {
		refresh = v
	}
	raw, _ := param.GetString("sessionDuration")
	adminParam, _ := param.GetString("adminPathParam")
	if adminParam == "" {
		adminParam = "jv_keycloak_path_callback"
	}
	ignore, pub, certs := grantVerify(param, realm)
	proxy := grantProxy(param)
	client := &http.Client{Timeout: 30 * time.Second}
	if err := share.ApplyHTTPSAgentParam(client, param); err != nil {
		return nil, err
	}
	return &ProviderPlugin{
		AuthProviderPlugin: plugin.NewNullAuthProviderPlugin(name, param),
		name:               name,
		realm:              strings.TrimRight(realm, "/"),
		proxy:              strings.TrimRight(proxy, "/"),
		clientID:           clientID,
		secret:             secret,
		redirect:           redirect,
		idKey:              idKey,
		paramName:          paramName,
		saveToken:          save,
		recursive:          recursive,
		bearer:             bearer,
		refresh:            refresh,
		grants:             grantMap(param),
		grantRoles:         grantRolePairs(param),
		attrs:              attrPairs(param),
		duration:           utils.ParseDuration(raw, 60*time.Minute),
		http:               client,
		now:                time.Now,
		adminParam:         adminParam,
		ignoreSig:          ignore,
		pubKey:             pub,
		certsURL:           certs,
		jwks:               map[string]*rsa.PublicKey{},
		extra:              extraRealms(param),
	}, nil
}

// extraRealms читает grantManagerConfigs: ключ — realmUrl, значение — клиент этого realm.
func extraRealms(param *share.Config) map[string]*realmAuth {
	arr, ok := param.GetConfigArray("grantManagerConfigs")
	if !ok {
		return nil
	}
	out := map[string]*realmAuth{}
	for _, item := range arr {
		cfg := item
		if nested, ok := item.GetConfig("grantManagerConfig"); ok {
			cfg = nested
		}
		realm, _ := cfg.GetString("realmUrl")
		realm = strings.TrimRight(realm, "/")
		if realm == "" {
			continue
		}
		client, _ := cfg.GetString("clientId")
		secret, _ := cfg.GetString("secret")
		proxy, _ := cfg.GetString("proxyUrl")
		proxy = strings.TrimRight(proxy, "/")
		ignore, hasIgnore := cfg.GetBool("isIgnoreCheckSignature")
		if !hasIgnore {
			ignore = false
		}
		pubRaw, _ := cfg.GetString("publicKey")
		certs, _ := cfg.GetString("certsUrl")
		if certs == "" {
			base := realm
			if proxy != "" {
				base = proxy
			}
			certs = base + "/protocol/openid-connect/certs"
		}
		out[realm] = &realmAuth{
			realm: realm, proxy: proxy, clientID: client, secret: secret,
			ignore: ignore, pub: parsePublicKey(pubRaw), certs: certs,
			jwks: map[string]*rsa.PublicKey{},
		}
	}
	return out
}

// pick выбирает realm по claim realm или iss токена; иначе остаётся основной realm.
func (p *ProviderPlugin) pick(token string) *realmAuth {
	if len(p.extra) == 0 {
		return nil
	}
	claims := claimsOf(token)
	if claims == nil {
		return nil
	}
	for _, key := range []string{"realm", "iss"} {
		v, _ := claims[key].(string)
		if rc := p.extra[strings.TrimRight(v, "/")]; rc != nil {
			return rc
		}
	}
	return nil
}

func (r *realmAuth) base() string {
	if r.proxy != "" {
		return r.proxy
	}
	return r.realm
}

// grantProxy читает proxyUrl из grantManagerConfig или с верхнего уровня.
func grantProxy(param *share.Config) string {
	if g, ok := param.GetConfig("grantManagerConfig"); ok {
		if v, ok := g.GetString("proxyUrl"); ok && v != "" {
			return v
		}
	}
	v, _ := param.GetString("proxyUrl")
	return v
}

// grantVerify читает publicKey, certsUrl, proxyUrl и isIgnoreCheckSignature.
func grantVerify(param *share.Config, realm string) (ignore bool, pub *rsa.PublicKey, certs string) {
	src := param
	if g, ok := param.GetConfig("grantManagerConfig"); ok {
		src = g
	}
	if v, ok := src.GetBool("isIgnoreCheckSignature"); ok {
		ignore = v
	} else if realm == "" {
		ignore = true
	}
	if v, ok := src.GetString("publicKey"); ok {
		pub = parsePublicKey(v)
	}
	certs, _ = src.GetString("certsUrl")
	if certs == "" {
		if proxy := grantProxy(param); proxy != "" {
			certs = strings.TrimRight(proxy, "/") + "/protocol/openid-connect/certs"
		} else {
			certs = strings.TrimRight(realm, "/") + "/protocol/openid-connect/certs"
		}
	}
	return ignore, pub, certs
}

// parsePublicKey читает PEM или тело ключа без заголовков.
func parsePublicKey(raw string) *rsa.PublicKey {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	block, _ := pem.Decode([]byte(raw))
	var der []byte
	if block != nil {
		der = block.Bytes
	} else {
		cleaned := strings.ReplaceAll(raw, "-----BEGIN PUBLIC KEY-----", "")
		cleaned = strings.ReplaceAll(cleaned, "-----END PUBLIC KEY-----", "")
		cleaned = strings.ReplaceAll(cleaned, "\n", "")
		der, _ = base64.StdEncoding.DecodeString(strings.TrimSpace(cleaned))
	}
	if len(der) == 0 {
		return nil
	}
	if key, err := x509.ParsePKIXPublicKey(der); err == nil {
		if pub, ok := key.(*rsa.PublicKey); ok {
			return pub
		}
	}
	pub, _ := x509.ParsePKCS1PublicKey(der)
	return pub
}

// grantCreds берёт realm, client и secret с верхнего уровня или из grantManagerConfig.
func grantCreds(param *share.Config) (realm, clientID, secret string) {
	realm, _ = param.GetString("realmUrl")
	clientID, _ = param.GetString("clientId")
	secret, _ = param.GetString("secret")
	g, ok := param.GetConfig("grantManagerConfig")
	if !ok {
		return realm, clientID, secret
	}
	if v, ok := g.GetString("realmUrl"); ok && v != "" {
		realm = v
	}
	if clientID == "" {
		clientID, _ = g.GetString("clientId")
	}
	if secret == "" {
		secret, _ = g.GetString("secret")
	}
	return realm, clientID, secret
}

// recursiveAuth читает isEnableRecursiveAuth или инверсию disableRecursiveAuth.
func recursiveAuth(param *share.Config) bool {
	if v, ok := param.GetBool("isEnableRecursiveAuth"); ok {
		return v
	}
	if v, ok := param.GetBool("disableRecursiveAuth"); ok {
		return !v
	}
	return false
}

func (p *ProviderPlugin) Init(reload bool) error {
	plugin.DebugInit(p.Name(), reload)
	if p.realm == "" {
		return fmt.Errorf("realmUrl is required")
	}
	if p.bearer && p.redirect == "" {
		return fmt.Errorf("redirectUrl is required")
	}
	return nil
}

func (p *ProviderPlugin) InitContext(ctx *plugin.Context) share.ProcessError {
	plugin.DebugRequest(ctx, p.Name(), "InitContext")
	if p.bearer {
		if ctx.Action != plugin.AuthAction && ctx.Session == nil && ctx.Query.IsNeedSession() {
			return error_gate.REQUIRED_AUTH
		}
		if ctx.Action != plugin.AuthAction {
			return error_gate.UNSUPPORTED_METHOD
		}
		return nil
	}
	if ctx.Action != plugin.AuthAction && codeOf(ctx, p.paramName) == "" {
		return error_gate.UNSUPPORTED_METHOD
	}
	return nil
}

func (p *ProviderPlugin) ProcessAuth(ctx *plugin.Context) (*share.Session, share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessAuth")
	if !p.bearer {
		if code := codeOf(ctx, p.paramName); code != "" {
			return p.exchange(ctx, "authorization_code", url.Values{"code": {code}, "redirect_uri": {p.redirect}})
		}
	}
	in := ctx.Query.GetInput()
	login, _ := (*in)["cv_login"].(string)
	pass, _ := (*in)["cv_password"].(string)
	if login == "" || pass == "" {
		return nil, p.redirectErr(ctx)
	}
	return p.exchange(ctx, "password", url.Values{"username": {login}, "password": {pass}})
}

func (p *ProviderPlugin) ProcessSingle(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessSingle")
	if p.bearer {
		return nil, error_gate.UNSUPPORTED_METHOD
	}
	code := codeOf(ctx, p.paramName)
	if code == "" {
		return nil, p.redirectErr(ctx)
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
	if path := flag(ctx, p.adminParam); path != "" && !p.bearer {
		return p.admin(ctx, path)
	}
	if ctx.Action == plugin.AuthAction {
		return nil
	}
	if p.refresh {
		if p.bothExpired(ctx) {
			ctx.SessionStore.DeleteSession(ctx.Session.SessionId)
			ctx.Session = nil
			return p.redirectErr(ctx)
		}
		if err := p.refreshTokens(ctx); err != nil {
			return err
		}
	}
	token, ok := headerToken(ctx.RequestHeaders.Get("Authorization"))
	if ok {
		if ctx.Session != nil && ctx.Session.Provider == p.name && ctx.Session.PrivateData["access_token_hash"] == tokenHash(token) {
			return nil
		}
		if strings.Count(token, ".") >= 2 {
			if _, err := p.verifyJWT(token); err != nil {
				if p.bearer {
					if ctx.Session == nil {
						return error_gate.AUTH_UNAUTHORIZED
					}
					return nil
				}
				if ctx.Session != nil && ctx.Session.Provider == p.name {
					ctx.SessionStore.DeleteSession(ctx.Session.SessionId)
					ctx.Session = nil
				}
				return nil
			}
		}
		claims, status, err := p.userinfo(token)
		if err != nil || status >= 400 {
			if p.bearer {
				if ctx.Session == nil {
					return error_gate.AUTH_UNAUTHORIZED
				}
				return nil
			}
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
	if p.bearer {
		return nil
	}
	if ctx.Session == nil && (ctx.Query.IsNeedSession() || (p.recursive && strings.EqualFold(ctx.QueryName, "getsessiondata"))) {
		return p.redirectErr(ctx)
	}
	return nil
}

// exchange меняет grant на токены и создаёт сессию.
func (p *ProviderPlugin) exchange(ctx *plugin.Context, grant string, extra url.Values) (*share.Session, share.ProcessError) {
	form := url.Values{"grant_type": {grant}, "client_id": {p.clientID}, "client_secret": {p.secret}}
	for k, v := range extra {
		form[k] = v
	}
	body, status, err := p.post("/protocol/openid-connect/token", form)
	if err != nil || status >= 400 {
		return nil, p.redirectErr(ctx)
	}
	access, _ := body["access_token"].(string)
	refresh, _ := body["refresh_token"].(string)
	claims := claimsOf(access)
	if claims == nil {
		claims = body
	} else if verified, err := p.verifyJWT(access); err != nil {
		return nil, p.redirectErr(ctx)
	} else {
		claims = verified
	}
	return p.sessionFrom(ctx, claims, access, refresh)
}

// sessionFrom собирает сессию по claims токена, кладёт хеш access token и при isSaveToken сами токены, затем сохраняет сессию.
func (p *ProviderPlugin) sessionFrom(ctx *plugin.Context, claims map[string]any, access, refresh string) (*share.Session, share.ProcessError) {
	id := strings.TrimSpace(fmt.Sprint(claims[p.idKey]))
	if id == "" || id == "<nil>" {
		if p.bearer {
			return nil, error_gate.AUTH_UNAUTHORIZED
		}
		return nil, p.redirectErr(ctx)
	}
	realm, client := p.realm, p.clientID
	if rc := p.pick(access); rc != nil {
		realm, client = rc.realm, rc.clientID
	}
	data := map[string]any{"ck_id": id, "realm": realm, "client_id": client}
	for _, pair := range p.attrs {
		if v, ok := claims[pair[0]]; ok {
			data[pair[1]] = v
		}
	}
	login, _ := data["cv_login"].(string)
	actions, roles := p.actionsAndRoles(ctx, claims)
	if len(roles) > 0 {
		data["ca_role"] = roles
	}
	sess, ok := ctx.SessionStore.CreateSession(id, p.name, p.duration, login, actions, data)
	if !ok || sess == nil {
		return nil, error_gate.AUTH_UNAUTHORIZED
	}
	sess.PrivateData["access_token_hash"] = tokenHash(access)
	if p.saveToken {
		sess.PrivateData["access_token"] = access
		if refresh != "" {
			sess.PrivateData["refresh_token"] = refresh
		}
	}
	ctx.SessionStore.SaveSession(sess)
	return sess, nil
}

// actionsAndRoles собирает действия mapKeyCloakGrant и роли mapKeyCloakGrantRole с действиями из кэша role_user.
func (p *ProviderPlugin) actionsAndRoles(ctx *plugin.Context, claims map[string]any) ([]string, []string) {
	var actions, roles []string
	seenA, seenR := map[string]bool{}, map[string]bool{}
	addA := func(v string) {
		if v == "" || seenA[v] {
			return
		}
		seenA[v] = true
		actions = append(actions, v)
	}
	for _, role := range rolesOf(claims) {
		for _, action := range p.grants[role] {
			addA(action)
		}
	}
	if len(p.grantRoles) == 0 {
		return actions, nil
	}
	cache, _ := ctx.SessionStore.LoadCache("role_user")
	for _, pair := range p.grantRoles {
		if !hasGrant(claims, pair[0]) {
			continue
		}
		if pair[1] != "" && !seenR[pair[1]] {
			seenR[pair[1]] = true
			roles = append(roles, pair[1])
		}
		for _, action := range cacheActions(cache[pair[1]]) {
			addA(action)
		}
	}
	return actions, roles
}

// bothExpired истинно, если у сессии этого провайдера истекли и access, и refresh.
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

// refreshTokens обновляет access по refresh, если access уже истёк.
func (p *ProviderPlugin) refreshTokens(ctx *plugin.Context) error {
	if ctx.Session == nil || ctx.Session.Provider != p.name {
		return nil
	}
	access, _ := ctx.Session.PrivateData["access_token"].(string)
	refresh, _ := ctx.Session.PrivateData["refresh_token"].(string)
	if access == "" || refresh == "" || !expired(access, p.now()) || expired(refresh, p.now()) {
		return nil
	}
	base, client, secret := p.baseURL(), p.clientID, p.secret
	if rc := p.pick(access); rc != nil {
		base, client, secret = rc.base(), rc.clientID, rc.secret
	}
	body, status, err := p.postTo(base, "/protocol/openid-connect/token", url.Values{
		"grant_type": {"refresh_token"}, "refresh_token": {refresh},
		"client_id": {client}, "client_secret": {secret},
	})
	if err != nil || status >= 400 {
		ctx.SessionStore.DeleteSession(ctx.Session.SessionId)
		ctx.Session = nil
		return p.redirectErr(ctx)
	}
	if v, _ := body["access_token"].(string); v != "" {
		ctx.Session.PrivateData["access_token"] = v
		ctx.Session.PrivateData["access_token_hash"] = tokenHash(v)
	}
	if v, _ := body["refresh_token"].(string); v != "" {
		ctx.Session.PrivateData["refresh_token"] = v
	}
	ctx.SessionStore.SaveSession(ctx.Session)
	return nil
}

// baseURL — адрес token/userinfo: proxyUrl, иначе realmUrl.
func (p *ProviderPlugin) baseURL() string {
	if p.proxy != "" {
		return p.proxy
	}
	return p.realm
}

func (p *ProviderPlugin) post(path string, form url.Values) (map[string]any, int, error) {
	return p.postTo(p.baseURL(), path, form)
}

func (p *ProviderPlugin) postTo(base, path string, form url.Values) (map[string]any, int, error) {
	req, err := http.NewRequest(http.MethodPost, base+path, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return p.do(req)
}

func (p *ProviderPlugin) userinfo(token string) (map[string]any, int, error) {
	base := p.baseURL()
	if rc := p.pick(token); rc != nil {
		base = rc.base()
	}
	req, err := http.NewRequest(http.MethodGet, base+"/protocol/openid-connect/userinfo", nil)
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

// loginURL собирает URL входа Keycloak с client_id и redirect_uri.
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

// redirectErr в bearer-only отдаёт redirectUrl, иначе URL входа Keycloak.
func (p *ProviderPlugin) redirectErr(ctx *plugin.Context) share.ProcessError {
	if p.bearer {
		if flag(ctx, "jl_keycloak_use_redirect") == "1" {
			ctx.ResponseCode = http.StatusFound
			ctx.ResponseHeaders.Set("Location", p.redirect)
			return share.NewProcessError(http.StatusFound, "")
		}
		return error_gate.REDIRECT_MESSAGE(p.redirect)
	}
	return error_gate.REDIRECT_MESSAGE(p.loginURL())
}

// rolesOf достаёт realm_access.roles из claims.
func rolesOf(claims map[string]any) []string {
	realm, _ := claims["realm_access"].(map[string]any)
	raw, _ := realm["roles"].([]any)
	out := make([]string, 0, len(raw))
	for _, role := range raw {
		out = append(out, fmt.Sprint(role))
	}
	return out
}

// claimsOf разбирает payload JWT без проверки подписи.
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

// expired истинно, если в токене нет разбираемого exp или срок уже прошёл.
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

// headerToken достаёт токен из Authorization: Bearer или Basic.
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

// codeOf читает код авторизации из параметра запроса, значение 1 кодом не считается.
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

// flag читает флаг запроса из Params, QueryParams или входа query.
func flag(ctx *plugin.Context, key string) string {
	if v, _ := ctx.Params[key].(string); v != "" {
		return v
	}
	if v := ctx.QueryParams[key]; v != "" {
		return v
	}
	if ctx.Query.GetInput() != nil {
		if v, _ := (*ctx.Query.GetInput())[key].(string); v != "" {
			return v
		}
	}
	return ""
}

// tokenHash считает md5 access token, чтобы не пересоздавать ту же сессию.
func tokenHash(token string) string {
	sum := md5.Sum([]byte(token))
	return hex.EncodeToString(sum[:])
}

// grantRolePairs читает grant → локальная роль из mapKeyCloakGrantRole.
func grantRolePairs(param *share.Config) [][2]string {
	arr, ok := param.GetConfigArray("mapKeyCloakGrantRole")
	if !ok {
		return nil
	}
	out := make([][2]string, 0, len(arr))
	for _, c := range arr {
		grant, _ := c.GetString("grant")
		role, _ := c.GetString("role")
		if grant != "" && role != "" {
			out = append(out, [2]string{grant, role})
		}
	}
	return out
}

// hasGrant проверяет grant токена: realm:ROLE или роль realm/клиента.
func hasGrant(claims map[string]any, grant string) bool {
	name := grant
	realmOnly := strings.HasPrefix(grant, "realm:")
	if realmOnly {
		name = strings.TrimPrefix(grant, "realm:")
	}
	for _, role := range rolesOf(claims) {
		if role == name || role == grant {
			return true
		}
	}
	if realmOnly {
		return false
	}
	clients, _ := claims["resource_access"].(map[string]any)
	for _, raw := range clients {
		item, _ := raw.(map[string]any)
		list, _ := item["roles"].([]any)
		for _, role := range list {
			if fmt.Sprint(role) == grant {
				return true
			}
		}
	}
	return false
}

// cacheActions достаёт список действий роли из кэша role_user.
func cacheActions(v any) []string {
	switch t := v.(type) {
	case []string:
		return t
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			out = append(out, fmt.Sprint(item))
		}
		return out
	case string:
		var arr []any
		if json.Unmarshal([]byte(t), &arr) == nil {
			return cacheActions(arr)
		}
	}
	return nil
}

// grantMap строит роли → действия из mapKeyCloakGrant.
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

// attrPairs читает пары inKey/outKey из mapKeyCloakUserInfo.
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

// verifyJWT проверяет подпись RS256 и notBefore; при ignoreSig только разбирает claims.
func (p *ProviderPlugin) verifyJWT(token string) (map[string]any, error) {
	if rc := p.pick(token); rc != nil {
		return rc.verify(p.http, token)
	}
	return verifyWith(p.http, token, p.ignoreSig, p.pubKey, p.certsURL, p.jwks, &p.jwksMu, p.notBefore)
}

// verify проверяет токен ключами этого realm.
func (r *realmAuth) verify(client *http.Client, token string) (map[string]any, error) {
	return verifyWith(client, token, r.ignore, r.pub, r.certs, r.jwks, &r.mu, 0)
}

// verifyWith проверяет JWT: ignore пропускает подпись, иначе publicKey или JWKS.
func verifyWith(client *http.Client, token string, ignore bool, pub *rsa.PublicKey, certs string, jwks map[string]*rsa.PublicKey, mu *sync.Mutex, notBefore int64) (map[string]any, error) {
	claims := claimsOf(token)
	if claims == nil {
		return nil, fmt.Errorf("invalid token")
	}
	if notBefore > 0 {
		switch v := claims["iat"].(type) {
		case float64:
			if int64(v) < notBefore {
				return nil, fmt.Errorf("stale token")
			}
		}
	}
	if ignore {
		return claims, nil
	}
	parts := strings.Split(token, ".")
	if len(parts) < 3 {
		return nil, fmt.Errorf("invalid token")
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, err
	}
	key, err := tokenKey(client, parts[0], pub, certs, jwks, mu)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err = rsa.VerifyPKCS1v15(key, crypto.SHA256, sum[:], sig); err != nil {
		return nil, err
	}
	return claims, nil
}

// tokenKey берёт RSA-ключ из publicKey или JWKS по kid заголовка.
func tokenKey(client *http.Client, headerPart string, pub *rsa.PublicKey, certs string, jwks map[string]*rsa.PublicKey, mu *sync.Mutex) (*rsa.PublicKey, error) {
	if pub != nil {
		return pub, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(headerPart)
	if err != nil {
		return nil, err
	}
	var header map[string]any
	if json.Unmarshal(raw, &header) != nil {
		return nil, fmt.Errorf("invalid token")
	}
	kid, _ := header["kid"].(string)
	mu.Lock()
	key := jwks[kid]
	mu.Unlock()
	if key != nil {
		return key, nil
	}
	if err = loadJWKS(client, certs, jwks, mu); err != nil {
		return nil, err
	}
	mu.Lock()
	key = jwks[kid]
	mu.Unlock()
	if key == nil {
		return nil, fmt.Errorf("not found cert")
	}
	return key, nil
}

// loadJWKS скачивает ключи realm и кладёт RSA по kid.
func loadJWKS(client *http.Client, certs string, jwks map[string]*rsa.PublicKey, mu *sync.Mutex) error {
	resp, err := client.Get(certs)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("jwks status %d", resp.StatusCode)
	}
	var body struct {
		Keys []map[string]any `json:"keys"`
	}
	if json.Unmarshal(raw, &body) != nil {
		return fmt.Errorf("jwks json")
	}
	next := map[string]*rsa.PublicKey{}
	for _, item := range body.Keys {
		kid, _ := item["kid"].(string)
		pub := jwkRSA(item)
		if kid != "" && pub != nil {
			next[kid] = pub
		}
	}
	mu.Lock()
	for k := range jwks {
		delete(jwks, k)
	}
	for k, v := range next {
		jwks[k] = v
	}
	mu.Unlock()
	return nil
}

// jwkRSA собирает RSA public key из JWK n и e.
func jwkRSA(item map[string]any) *rsa.PublicKey {
	nEnc, _ := item["n"].(string)
	eEnc, _ := item["e"].(string)
	nb, err1 := base64.RawURLEncoding.DecodeString(nEnc)
	eb, err2 := base64.RawURLEncoding.DecodeString(eEnc)
	if err1 != nil || err2 != nil || len(nb) == 0 || len(eb) == 0 {
		return nil
	}
	return &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: int(new(big.Int).SetBytes(eb).Int64())}
}

// admin обрабатывает k_logout и k_push_not_before по подписанному токену Keycloak.
func (p *ProviderPlugin) admin(ctx *plugin.Context, path string) error {
	claims, err := p.verifyJWT(adminToken(ctx))
	if err != nil {
		ctx.ResponseCode = http.StatusUnauthorized
		return share.NewProcessError(http.StatusUnauthorized, err.Error())
	}
	action, _ := claims["action"].(string)
	switch path {
	case "k_logout":
		if action != "LOGOUT" {
			ctx.ResponseCode = http.StatusBadRequest
			return share.NewProcessError(http.StatusBadRequest, "")
		}
		ids := sessionIDs(claims["adapterSessionIds"])
		if len(ids) == 0 {
			p.setNotBefore(claims["notBefore"])
		}
		for _, id := range ids {
			ctx.SessionStore.DeleteSession(id)
		}
	case "k_push_not_before":
		if action != "PUSH_NOT_BEFORE" {
			ctx.ResponseCode = http.StatusBadRequest
			return share.NewProcessError(http.StatusBadRequest, "")
		}
		p.setNotBefore(claims["notBefore"])
	default:
		ctx.ResponseCode = http.StatusOK
		return share.NewProcessError(http.StatusOK, "ok")
	}
	ctx.ResponseCode = http.StatusOK
	return share.NewProcessError(http.StatusOK, "ok")
}

// adminToken достаёт JWT admin-запроса из text, json или raw.
func adminToken(ctx *plugin.Context) string {
	if v, _ := ctx.Params["text"].(string); v != "" {
		return v
	}
	if v, _ := ctx.Params["json"].(string); v != "" {
		return v
	}
	switch v := ctx.Params["raw"].(type) {
	case string:
		return v
	case []byte:
		return string(v)
	}
	return ""
}

// sessionIDs разбирает adapterSessionIds в UUID сессий шлюза.
func sessionIDs(v any) []uuid.UUID {
	raw, _ := v.([]any)
	out := make([]uuid.UUID, 0, len(raw))
	for _, item := range raw {
		id, err := uuid.Parse(fmt.Sprint(item))
		if err == nil {
			out = append(out, id)
		}
	}
	return out
}

// setNotBefore запоминает notBefore из admin-токена.
func (p *ProviderPlugin) setNotBefore(v any) {
	switch t := v.(type) {
	case float64:
		p.notBefore = int64(t)
	case int64:
		p.notBefore = t
	}
}
