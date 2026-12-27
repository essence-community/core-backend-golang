package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"share"
	"share/error_gate"
	"share/plugin"
	"strconv"
	"strings"
	"time"
)

var Plugin = plugin.NewNullInitAuthProviderPlugin("crm_ws_auth", NewProviderPlugin)

type ProviderPlugin struct {
	plugin.AuthProviderPlugin
	name     string
	wsdl     string
	nsi      string
	template string
	authQ    string
	usersQ   string
	actionsQ string
	depsQ    string
	crmName  string
	tokenQ   string
	audit    string
	system   string
	duration time.Duration
	http     *http.Client
	call     func(query string, params map[string]any) ([]map[string]any, error)
	get      func(rawURL string) (map[string]any, int, error)
}

func NewProviderPlugin(name string, param *share.Config) (plugin.AuthProviderPlugin, error) {
	wsdl, _ := param.GetString("urlWSDL")
	nsi, _ := param.GetString("nsiGateUrl")
	tpl, _ := param.GetString("urlCrmTemplate")
	minutes, ok := param.GetInt("sessionDuration")
	if !ok || minutes == 0 {
		minutes = 60
	}
	audit, _ := param.GetString("audit")
	system, _ := param.GetString("system")
	client := &http.Client{Timeout: 30 * time.Second}
	if err := share.ApplyHTTPSAgentParam(client, param); err != nil {
		return nil, err
	}
	p := &ProviderPlugin{
		AuthProviderPlugin: plugin.NewNullAuthProviderPlugin(name, param),
		name:               name,
		wsdl:               wsdl,
		nsi:                strings.TrimRight(nsi, "/"),
		template:           tpl,
		authQ:              str(param, "queryAuth"),
		usersQ:             str(param, "queryMetaUsers"),
		actionsQ:           str(param, "queryUsersActions"),
		depsQ:              str(param, "queryUsersDepartments"),
		crmName:            str(param, "queryGetCrmUrl"),
		tokenQ:             str(param, "queryToken"),
		audit:              audit,
		system:             system,
		duration:           time.Duration(minutes) * time.Minute,
		http:               client,
	}
	p.call = func(query string, params map[string]any) ([]map[string]any, error) {
		return soapCall(p.http, p.wsdl, query, params)
	}
	p.get = func(rawURL string) (map[string]any, int, error) {
		return httpGet(p.http, rawURL)
	}
	return p, nil
}

func (p *ProviderPlugin) InitSessionStore(store plugin.SessionStore) error {
	plugin.DebugPlugin(p.Name(), "InitSessionStore")
	users, err := p.call(p.usersQ, nil)
	if err != nil {
		return err
	}
	actions, err := p.call(p.actionsQ, nil)
	if err != nil {
		return err
	}
	if len(users) == 0 || len(actions) == 0 {
		return fmt.Errorf("empty user catalog")
	}
	deps, err := p.call(p.depsQ, nil)
	if err != nil {
		return err
	}
	byAction := map[string][]any{}
	for _, row := range actions {
		id := fmt.Sprint(row["ck_user"])
		byAction[id] = append(byAction[id], splitList(fmt.Sprint(row["cv_actions"]))...)
	}
	byDep := map[string][]any{}
	for _, row := range deps {
		id := fmt.Sprint(row["ck_user"])
		byDep[id] = append(byDep[id], splitList(fmt.Sprint(row["cv_departments"]))...)
	}
	for _, row := range users {
		id := first(row, "ck_id", "ck_user")
		row["ca_actions"] = byAction[id]
		row["ca_departments"] = byDep[id]
		login := fmt.Sprint(row["cv_login"])
		if !store.SaveUser(id, p.name, login, row) {
			return fmt.Errorf("save user %s", id)
		}
	}
	return nil
}

func (p *ProviderPlugin) InitContext(ctx *plugin.Context) share.ProcessError {
	plugin.DebugRequest(ctx, p.Name(), "InitContext")
	if ctx.Action == plugin.AuthAction || p.known(ctx.QueryName) {
		return nil
	}
	return error_gate.NOTFOUND_QUERY
}

func (p *ProviderPlugin) ProcessAuth(ctx *plugin.Context) (*share.Session, share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessAuth")
	in := ctx.Query.GetInput()
	rows, err := p.call(p.authQ, map[string]any{
		"cv_login": (*in)["cv_login"], "cv_password": (*in)["cv_password"],
		"cl_audit": p.audit, "cn_system": p.system,
	})
	if err != nil {
		return nil, error_gate.AUTH_CALL_REMOTE
	}
	if len(rows) == 0 || first(rows[0], "cn_user") == "" {
		return nil, error_gate.AUTH_UNAUTHORIZED
	}
	id := first(rows[0], "cn_user")
	login, _ := (*in)["cv_login"].(string)
	sess, ok := ctx.SessionStore.CreateSession(id, p.name, p.duration, login, nil, rows[0])
	if !ok || sess == nil {
		return nil, error_gate.AUTH_UNAUTHORIZED
	}
	sess.Id = id
	return sess, nil
}

func (p *ProviderPlugin) ProcessSingle(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessSingle")
	switch strings.ToLower(ctx.QueryName) {
	case strings.ToLower(p.crmName):
		return p.crm(ctx)
	case "geturlfornsi":
		return p.nsiLink(ctx, "GetUrlDocReqList", "")
	case "geturlfornsibytable":
		return p.nsiLink(ctx, "GetUrlDocReqCreate", tableOf(ctx))
	default:
		return nil, error_gate.NOTFOUND_QUERY
	}
}

func (p *ProviderPlugin) ProcessStream(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessStream")
	return p.ProcessSingle(ctx)
}

func (p *ProviderPlugin) crm(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	rows, err := p.token(ctx)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		return rowResult(map[string]any{"ck_id": "", "cv_url": "", "cv_error": "513"})
	}
	link := p.template
	for k, v := range rows[0] {
		link = strings.ReplaceAll(link, "{"+k+"}", fmt.Sprint(v))
	}
	return rowResult(map[string]any{"cv_url": link, "cv_error": ""})
}

func (p *ProviderPlugin) nsiLink(ctx *plugin.Context, method, table string) (*share.Result, share.ProcessError) {
	tok, err := p.token(ctx)
	if err != nil {
		return nil, err
	}
	token := ""
	if tok != nil {
		token = fmt.Sprint(tok[0]["cv_token"])
	}
	if p.nsi == "" || token == "" || token == "<nil>" {
		return rowResult(map[string]any{"ck_id": "", "cv_url": "", "cv_error": "513"})
	}
	q := url.Values{}
	if table != "" {
		q.Set("nm_table", table)
	}
	body, _, getErr := p.get(p.nsi + "/" + method + "?" + q.Encode())
	if getErr != nil || body == nil || fmt.Sprint(body["nm_url"]) == "" {
		return rowResult(map[string]any{"ck_id": "", "cv_url": "", "cv_error": "513"})
	}
	link := strings.ReplaceAll(fmt.Sprint(body["nm_url"]), "[token]", token)
	return rowResult(map[string]any{"cv_url": link, "cv_error": ""})
}

func (p *ProviderPlugin) token(ctx *plugin.Context) ([]map[string]any, share.ProcessError) {
	id := ""
	if ctx.Session != nil {
		id = ctx.Session.Id
	}
	rows, err := p.call(p.tokenQ, map[string]any{"cn_user": id})
	if err != nil {
		return nil, error_gate.AUTH_CALL_REMOTE
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return rows, nil
}

func (p *ProviderPlugin) known(name string) bool {
	switch strings.ToLower(name) {
	case strings.ToLower(p.crmName), "geturlfornsi", "geturlfornsibytable":
		return p.crmName != "" || strings.ToLower(name) != strings.ToLower(p.crmName)
	default:
		return false
	}
}

func rowResult(row map[string]any) (*share.Result, share.ProcessError) {
	return share.NewSingleResultWithData(row), nil
}

func str(param *share.Config, key string) string {
	v, _ := param.GetString(key)
	return v
}

func first(row map[string]any, keys ...string) string {
	for _, key := range keys {
		v := strings.TrimSpace(fmt.Sprint(row[key]))
		if v != "" && v != "<nil>" {
			return v
		}
	}
	return ""
}

func splitList(raw string) []any {
	if raw == "" || raw == "<nil>" {
		return nil
	}
	var out []any
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if n, err := strconv.Atoi(part); err == nil {
			out = append(out, n)
		} else {
			out = append(out, part)
		}
	}
	return out
}

func tableOf(ctx *plugin.Context) string {
	raw := (*ctx.Query.GetInput())["json"]
	var m map[string]any
	switch v := raw.(type) {
	case map[string]any:
		m = v
	case string:
		_ = json.Unmarshal([]byte(v), &m)
	}
	filter, _ := m["filter"].(map[string]any)
	return fmt.Sprint(filter["cv_table"])
}

func httpGet(client *http.Client, rawURL string) (map[string]any, int, error) {
	resp, err := client.Get(rawURL)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var body map[string]any
	if json.Unmarshal(raw, &body) != nil {
		return nil, resp.StatusCode, fmt.Errorf("nsi json")
	}
	return body, resp.StatusCode, nil
}
