package main

import (
	"fmt"
	"share"
	"share/error_gate"
	"share/plugin"
	"share/utils"
	"strings"
	"time"
)

const gssPassword = "bogus_auth_gss_passwd"

var Plugin = plugin.NewNullInitAuthProviderPlugin("ad_auth", NewProviderPlugin)

type groupMap struct {
	group  string
	action string
}

type ProviderPlugin struct {
	plugin.AuthProviderPlugin
	name     string
	param    *share.Config
	url      string
	bindUser string
	bindPass string
	base     string
	groups   []groupMap
	attrs    [][2]string
	duration time.Duration
	auth     func(user, pass string) (bool, error)
	find     func(user string) (*ldapEntry, error)
	members  func(group string) ([]ldapEntry, error)
}

func NewProviderPlugin(name string, param *share.Config) (plugin.AuthProviderPlugin, error) {
	url, _ := param.GetString("adUrl")
	user, _ := param.GetString("adLogin")
	pass, _ := param.GetString("adPassword")
	base, _ := param.GetString("adBaseDN")
	raw, _ := param.GetString("sessionDuration")
	p := &ProviderPlugin{
		AuthProviderPlugin: plugin.NewNullAuthProviderPlugin(name, param),
		name:               name,
		param:              param,
		url:                url,
		bindUser:           user,
		bindPass:           pass,
		base:               base,
		duration:           utils.ParseDuration(raw, 60*time.Minute),
		groups:             readGroups(param),
		attrs:              readAttrs(param),
	}
	names := attrNames(p.attrs)
	p.auth = func(u, pw string) (bool, error) { return ldapAuth(url, user, pass, u, pw) }
	p.find = func(u string) (*ldapEntry, error) { return ldapFind(url, user, pass, base, u, names) }
	p.members = func(g string) ([]ldapEntry, error) { return ldapGroup(url, user, pass, base, g, names) }
	return p, nil
}

func (p *ProviderPlugin) Init(reload bool) error {
	plugin.DebugInit(p.Name(), reload)
	if p.url == "" || p.bindUser == "" || p.bindPass == "" {
		return fmt.Errorf("adUrl, adLogin and adPassword are required")
	}
	return nil
}

func (p *ProviderPlugin) InitSessionStore(store plugin.SessionStore) error {
	plugin.DebugPlugin(p.Name(), "InitSessionStore")
	seen := map[string]map[string]any{}
	loginOf := map[string]string{}
	for _, g := range p.groups {
		users, err := p.members(g.group)
		if err != nil {
			return err
		}
		for _, u := range users {
			data := seen[u.SID]
			if data == nil {
				data = p.publicData(u)
				data["ca_actions"] = []any{}
				seen[u.SID] = data
				loginOf[u.SID] = u.Login
			}
			data["ca_actions"] = append(data["ca_actions"].([]any), actionNum(g.action))
		}
	}
	for id, data := range seen {
		if !store.SaveUser(id, p.name, loginOf[id], data) {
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
	in := ctx.Query.GetInput()
	login := fmt.Sprint((*in)["cv_login"])
	pass := fmt.Sprint((*in)["cv_password"])
	ok, err := p.auth(login, pass)
	if err != nil || !ok {
		return nil, error_gate.AUTH_UNAUTHORIZED
	}
	return p.sessionFromCatalog(ctx, login)
}

func (p *ProviderPlugin) AfterSessionInit(ctx *plugin.Context) error {
	plugin.DebugRequest(ctx, p.Name(), "AfterSessionInit")
	if ctx.Session != nil || ctx.Action == plugin.AuthAction {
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
	if pass != gssPassword {
		bound, err := p.auth(login, pass)
		if err != nil || !bound {
			return nil
		}
	}
	sess, perr := p.sessionFromCatalog(ctx, login)
	if perr != nil {
		return nil
	}
	ctx.Session = sess
	return nil
}

func (p *ProviderPlugin) sessionFromCatalog(ctx *plugin.Context, login string) (*share.Session, share.ProcessError) {
	users, _ := ctx.SessionStore.LoadUsers(p.name)
	for _, u := range users {
		if fmt.Sprint(u["cv_login"]) != login {
			continue
		}
		id := fmt.Sprint(u["ck_id"])
		sess, ok := ctx.SessionStore.CreateSession(id, p.name, p.duration, login, actionList(u["ca_actions"]), u)
		if !ok || sess == nil {
			return nil, error_gate.AUTH_UNAUTHORIZED
		}
		return sess, nil
	}
	return nil, error_gate.AUTH_UNAUTHORIZED
}

func (p *ProviderPlugin) publicData(u ldapEntry) map[string]any {
	data := map[string]any{"ck_id": u.SID, "cv_login": u.Login}
	for _, pair := range p.attrs {
		if v, ok := u.Attrs[pair[0]]; ok {
			data[pair[1]] = v
		}
	}
	return data
}

func readGroups(param *share.Config) []groupMap {
	arr, ok := param.GetConfigArray("adMapGroups")
	if !ok {
		return nil
	}
	out := make([]groupMap, 0, len(arr))
	for _, c := range arr {
		g, _ := c.GetString("group")
		a, _ := c.GetString("action")
		out = append(out, groupMap{group: g, action: a})
	}
	return out
}

func readAttrs(param *share.Config) [][2]string {
	arr, ok := param.GetConfigArray("adMapUserAttr")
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

func attrNames(attrs [][2]string) []string {
	names := []string{"objectSid", "sAMAccountName", "cn", "mail"}
	for _, a := range attrs {
		names = append(names, a[0])
	}
	return names
}

func actionNum(action string) string {
	return strings.TrimPrefix(action, "new#")
}
