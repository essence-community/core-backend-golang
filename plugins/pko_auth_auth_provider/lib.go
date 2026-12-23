package main

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"share/utils"
	"strings"
	"time"
)

const gssPassword = "bogus_auth_gss_passwd"

const accountSQL = "select u.ck_id, u.cv_login, u.cv_name from s_at.t_account u"

const actionSQL = "select ur.ck_account, dra.ck_action from t_account_role ur join t_role_action dra on ur.ck_role = dra.ck_role"

var Plugin = plugin.NewNullInitAuthProviderPlugin("pko_auth", NewProviderPlugin)

type ProviderPlugin struct {
	plugin.AuthProviderPlugin
	name     string
	param    *share.Config
	ds       db.DataSource
	url      string
	bindUser string
	bindPass string
	base     string
	groups   map[string][]string
	defaults []string
	duration time.Duration
	auth     func(user, pass string) (bool, error)
	find     func(user string) (*ldapEntry, error)
}

func NewProviderPlugin(name string, param *share.Config) (plugin.AuthProviderPlugin, error) {
	url, _ := param.GetString("adUrl")
	user, _ := param.GetString("adLogin")
	pass, _ := param.GetString("adPassword")
	base, _ := param.GetString("adBaseDN")
	def, _ := param.GetString("adDefaultAction")
	rawGroups, _ := param.GetString("adMapGroups")
	raw, _ := param.GetString("sessionDuration")
	p := &ProviderPlugin{
		AuthProviderPlugin: plugin.NewNullAuthProviderPlugin(name, param),
		name:               name,
		param:              param,
		url:                url,
		bindUser:           user,
		bindPass:           pass,
		base:               base,
		groups:             parseGroups(rawGroups),
		defaults:           splitCSV(def),
		duration:           utils.ParseDuration(raw, 60*time.Minute),
	}
	p.auth = func(u, pw string) (bool, error) { return ldapAuth(url, u, pw) }
	p.find = func(u string) (*ldapEntry, error) { return ldapFind(url, user, pass, base, u) }
	return p, nil
}

func (p *ProviderPlugin) Init(reload bool) error {
	plugin.DebugInit(p.Name(), reload)
	dsName, ok := p.param.GetString("db.dataSource")
	if !ok || dsName == "" {
		return fmt.Errorf("Not found db.dataSource provider %s", p.name)
	}
	if p.ds == nil {
		ds, err := db.GetDataSourceManager().GetDataSource(dsName)
		if err != nil {
			return err
		}
		p.ds = ds
	}
	if p.ds.GetType() != db.PostgresType {
		return fmt.Errorf("postgres datasource required")
	}
	if p.url == "" {
		return fmt.Errorf("adUrl is required")
	}
	return nil
}

func (p *ProviderPlugin) InitSessionStore(store plugin.SessionStore) error {
	plugin.DebugPlugin(p.Name(), "InitSessionStore")
	users, err := p.ds.HandleArrayWithQuery(context.Background(), db.NewQuery(accountSQL), db.NewOptionHandler())
	if err != nil {
		return err
	}
	actions, err := p.ds.HandleArrayWithQuery(context.Background(), db.NewQuery(actionSQL), db.NewOptionHandler())
	if err != nil {
		return err
	}
	byUser := map[string][]any{}
	for _, row := range actions {
		id := fmt.Sprint(row["ck_account"])
		byUser[id] = append(byUser[id], row["ck_action"])
	}
	for _, row := range users {
		id := strings.TrimSpace(fmt.Sprint(row["ck_id"]))
		row["ca_actions"] = byUser[id]
		login, _ := row["cv_login"].(string)
		if !store.SaveUser(id, p.name, login, row) {
			return fmt.Errorf("save user %s", id)
		}
	}
	return nil
}

func (p *ProviderPlugin) InitContext(ctx *plugin.Context) share.ProcessError {
	plugin.DebugRequest(ctx, p.Name(), "InitContext")
	if ctx.Action != plugin.AuthAction {
		return error_gate.UNSUPPORTED_METHOD
	}
	if strings.TrimSpace(ctx.Query.GetBody()) == "" {
		return error_gate.NOTFOUND_QUERY
	}
	return nil
}

func (p *ProviderPlugin) ProcessAuth(ctx *plugin.Context) (*share.Session, share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessAuth")
	row, ok, err := p.ds.HandleSingleWithQuery(ctx.Ctx, ctx.Query, db.NewOptionHandler())
	if err != nil {
		return nil, error_gate.AUTH_UNAUTHORIZED
	}
	if ok {
		id := strings.TrimSpace(fmt.Sprint(row["ck_id"]))
		if id == "" || id == "<nil>" {
			return nil, error_gate.AUTH_UNAUTHORIZED
		}
		return p.open(ctx, id, row, actionList(row["ca_actions"]), fmt.Sprint(row["cv_login"]))
	}
	in := ctx.Query.GetInput()
	return p.ldapSession(ctx, fmt.Sprint((*in)["cv_login"]), fmt.Sprint((*in)["cv_password"]), true)
}

func (p *ProviderPlugin) AfterSessionInit(ctx *plugin.Context) error {
	plugin.DebugRequest(ctx, p.Name(), "AfterSessionInit")
	if ctx.Session != nil || ctx.Action == plugin.AuthAction {
		return nil
	}
	if ctx.RequestHeaders.Get("forwarded-ssl-client-m-serial") == "" {
		return nil
	}
	scheme, value := splitAuth(ctx.RequestHeaders.Get("Authorization"))
	if scheme != "basic" {
		return nil
	}
	login, pass, ok := basicCreds(value)
	if !ok {
		return nil
	}
	sess, err := p.ldapSession(ctx, login, pass, pass != gssPassword)
	if err != nil {
		return nil
	}
	ctx.Session = sess
	return nil
}

func (p *ProviderPlugin) ldapSession(ctx *plugin.Context, login, pass string, checkPass bool) (*share.Session, share.ProcessError) {
	if checkPass {
		ok, err := p.auth(login, pass)
		if err != nil || !ok {
			return nil, error_gate.AUTH_UNAUTHORIZED
		}
	}
	user, err := p.find(login)
	if err != nil || user == nil || !serialMatch(user.Attrs["userCertificate"], ctx.RequestHeaders.Get("forwarded-ssl-client-m-serial")) {
		return nil, error_gate.AUTH_UNAUTHORIZED
	}
	stored, ok := findUser(ctx, p.name, login)
	if !ok {
		return nil, error_gate.AUTH_UNAUTHORIZED
	}
	actions := append(actionList(stored["ca_actions"]), p.defaults...)
	for _, g := range user.Groups {
		actions = append(actions, p.groups[g]...)
	}
	id := fmt.Sprint(stored["ck_id"])
	return p.open(ctx, id, stored, actions, login)
}

func (p *ProviderPlugin) open(ctx *plugin.Context, id string, data map[string]any, actions []string, login string) (*share.Session, share.ProcessError) {
	sess, ok := ctx.SessionStore.CreateSession(id, p.name, p.duration, login, actions, data)
	if !ok || sess == nil {
		return nil, error_gate.AUTH_UNAUTHORIZED
	}
	return sess, nil
}

func serialMatch(certPEM, header string) bool {
	if certPEM == "" || header == "" {
		return false
	}
	der := []byte(certPEM)
	if block, _ := pem.Decode(der); block != nil {
		der = block.Bytes
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return false
	}
	return strings.EqualFold(cert.SerialNumber.Text(16), strings.TrimSpace(header))
}

func parseGroups(raw string) map[string][]string {
	out := map[string][]string{}
	if raw == "" {
		return out
	}
	for _, part := range strings.Split(raw, ";") {
		name, actions, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		out[name] = splitCSV(actions)
	}
	return out
}

func splitCSV(raw string) []string {
	if raw == "" {
		return nil
	}
	return strings.Split(raw, ",")
}

func findUser(ctx *plugin.Context, provider, login string) (map[string]any, bool) {
	users, _ := ctx.SessionStore.LoadUsers(provider)
	for _, u := range users {
		if fmt.Sprint(u["cv_login"]) == login {
			return u, true
		}
	}
	return nil, false
}

func splitAuth(header string) (string, string) {
	scheme, value, ok := strings.Cut(strings.TrimSpace(header), " ")
	if !ok {
		return strings.ToLower(scheme), ""
	}
	return strings.ToLower(scheme), strings.TrimSpace(value)
}

func basicCreds(payload string) (string, string, bool) {
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return "", "", false
	}
	login, password, ok := strings.Cut(string(raw), ":")
	return login, password, ok
}

func actionList(v any) []string {
	switch t := v.(type) {
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			out = append(out, fmt.Sprint(item))
		}
		return out
	case string:
		if t != "" {
			return []string{t}
		}
	}
	return nil
}
