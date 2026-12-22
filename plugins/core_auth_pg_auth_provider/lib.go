package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"share/utils"
	"strings"
	"time"
)

// userQuery — тот же текст, что QUERY в CoreAuthPg.ts.
const userQuery = "/*Login*/\n" +
	"select u.ck_id, jsonb_build_object('ck_id', u.ck_id,\n" +
	"                   'cv_login', u.cv_login,\n" +
	"                   'cv_name', u.cv_name,\n" +
	"                   'cv_surname', u.cv_surname,\n" +
	"                   'cv_patronymic', u.cv_patronymic,\n" +
	"                   'cv_email', u.cv_email,\n" +
	"                   'ca_actions', (\n" +
	"                        select jsonb_agg(distinct dra.ck_action) \n" +
	"                        from s_at.t_account_role ur\n" +
	"                        join s_at.t_role_action dra on ur.ck_role = dra.ck_role\n" +
	"                        where ur.ck_account = u.ck_id\n" +
	"                   ),\n" +
	"                   'cv_timezone', u.cv_timezone) || coalesce(info.attr, '{}'::jsonb) as json\n" +
	"  from (\n" +
	"        select pkg_json_account.f_get_user(:cv_login::varchar, :cv_password::varchar, :cv_token::varchar, 1::smallint) as ck_id\n" +
	"  ) as t\n" +
	"  join s_at.t_account u\n" +
	"    on u.ck_id = t.ck_id::uuid\n" +
	"  left join (select a.ck_id,\n" +
	"                jsonb_object_agg(a.ck_d_info, pkg_json_account.f_decode_attr(ainf.cv_value, a.cr_type)) as attr\n" +
	"          from (select ac.ck_id, inf.ck_id as ck_d_info, inf.cr_type\n" +
	"                  from s_at.t_account ac, s_at.t_d_info inf) a\n" +
	"          left join s_at.t_account_info ainf\n" +
	"            on a.ck_d_info = ainf.ck_d_info and a.ck_id = ainf.ck_account\n" +
	"          where ainf.cv_value is not null\n" +
	"         group by a.ck_id) as info\n" +
	"    on u.ck_id = info.ck_id\n"

const oracleUsers = "select u.ck_id, u.cv_login, u.cv_name, u.cv_surname, u.cv_patronymic\n" +
	"  from t_user u"

const oracleActions = "select ur.ck_user, dra.ck_d_action from t_user_role ur\n" +
	"  join t_d_role dr on dr.ck_id = ur.ck_d_role\n" +
	"  join t_d_role_action dra on dra.ck_d_role = dr.ck_id"

var Plugin = plugin.NewNullInitAuthProviderPlugin("core_auth_pg", NewProviderPlugin)

type ProviderPlugin struct {
	plugin.AuthProviderPlugin
	name       string
	param      *share.Config
	dataSource db.DataSource
	guest      string
	duration   time.Duration
}

func NewProviderPlugin(name string, param *share.Config) (plugin.AuthProviderPlugin, error) {
	raw, _ := param.GetString("sessionDuration")
	guest, _ := param.GetString("guestAccount")
	return &ProviderPlugin{
		AuthProviderPlugin: plugin.NewNullAuthProviderPlugin(name, param),
		name:               name,
		param:              param,
		guest:              guest,
		duration:           utils.ParseDuration(raw, 30*time.Minute),
	}, nil
}

func (p *ProviderPlugin) Init(reload bool) error {
	plugin.DebugInit(p.Name(), reload)
	dsName, ok := p.param.GetString("db.dataSource")
	if !ok || dsName == "" {
		return fmt.Errorf("Not found db.dataSource provider %s", p.name)
	}
	ds, err := db.GetDataSourceManager().GetDataSource(dsName)
	if err != nil {
		return err
	}
	p.dataSource = ds
	return nil
}

func (p *ProviderPlugin) oracle() bool {
	return p.dataSource != nil && p.dataSource.GetType() == db.OracleType
}

func (p *ProviderPlugin) InitSessionStore(store plugin.SessionStore) error {
	plugin.DebugPlugin(p.Name(), "InitSessionStore")
	if !p.oracle() {
		return nil
	}
	users, err := p.dataSource.HandleArrayWithQuery(context.Background(), db.NewQuery(oracleUsers), db.NewOptionHandler())
	if err != nil {
		return err
	}
	actions, err := p.dataSource.HandleArrayWithQuery(context.Background(), db.NewQuery(oracleActions), db.NewOptionHandler())
	if err != nil {
		return err
	}
	byUser := map[string][]any{}
	for _, row := range actions {
		id := fmt.Sprint(row["ck_user"])
		byUser[id] = append(byUser[id], row["ck_d_action"])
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
	if !p.oracle() {
		return nil
	}
	if ctx.Action != plugin.AuthAction {
		return error_gate.UNSUPPORTED_METHOD
	}
	if strings.TrimSpace(ctx.Query.GetBody()) == "" {
		return error_gate.NOTFOUND_QUERY
	}
	return nil
}

func (p *ProviderPlugin) ProcessAuth(context *plugin.Context) (*share.Session, share.ProcessError) {
	plugin.DebugRequest(context, p.Name(), "ProcessAuth")
	row, ok, err := p.oneRow(context, context.Query)
	if err != nil || !ok {
		return nil, error_gate.AUTH_UNAUTHORIZED
	}
	return p.openSession(context, row)
}

func (p *ProviderPlugin) AfterSessionInit(context *plugin.Context) error {
	plugin.DebugRequest(context, p.Name(), "AfterSessionInit")
	if context.Session != nil || p.oracle() {
		return nil
	}
	scheme, value := authHeader(context.RequestHeaders.Get("Authorization"))
	switch scheme {
	case "basic":
		login, password, ok := basicCreds(value)
		if !ok {
			return nil
		}
		q := db.NewQuery(userQuery)
		(*q.GetInput())["cv_login"] = login
		(*q.GetInput())["cv_password"] = password
		return p.attach(context, q)
	case "token":
		q := db.NewQuery(userQuery)
		(*q.GetInput())["cv_token"] = value
		return p.attach(context, q)
	}
	if p.guest != "" && guestOn(context.Params["connect_guest"]) {
		sess, ok := context.SessionStore.CreateSession(p.guest, p.name, p.duration, map[string]any{})
		if ok {
			context.Session = sess
		}
	}
	return nil
}

func (p *ProviderPlugin) oneRow(context *plugin.Context, query db.Query) (map[string]any, bool, error) {
	if conn := context.Query.GetConnection(); conn != nil && *conn != nil {
		return (*conn).HandleSingleWithQuery(context.Ctx, query, db.NewOptionHandler())
	}
	if p.dataSource == nil {
		return nil, false, fmt.Errorf("auth lookup failed")
	}
	return p.dataSource.HandleSingleWithQuery(context.Ctx, query, db.NewOptionHandler())
}

func (p *ProviderPlugin) attach(context *plugin.Context, query db.Query) error {
	if p.dataSource == nil {
		return fmt.Errorf("auth lookup failed")
	}
	row, ok, err := p.dataSource.HandleSingleWithQuery(context.Ctx, query, db.NewOptionHandler())
	if err != nil {
		return fmt.Errorf("auth lookup failed")
	}
	if !ok {
		return nil
	}
	sess, perr := p.openSession(context, row)
	if perr != nil {
		return nil
	}
	context.Session = sess
	return nil
}

func (p *ProviderPlugin) openSession(context *plugin.Context, row map[string]any) (*share.Session, share.ProcessError) {
	id := strings.TrimSpace(fmt.Sprint(row["ck_id"]))
	if id == "" || id == "<nil>" {
		return nil, error_gate.AUTH_UNAUTHORIZED
	}
	data := jsonObject(row["json"])
	actions := data["ca_actions"]
	if p.oracle() {
		data = row
		actions = row["ca_actions"]
	}
	sess, ok := context.SessionStore.CreateSession(id, p.name, p.duration, data)
	if !ok || sess == nil {
		return nil, error_gate.AUTH_UNAUTHORIZED
	}
	sess.Action = actionList(actions)
	if login, ok := data["cv_login"].(string); ok {
		sess.Login = login
	}
	return sess, nil
}

func authHeader(header string) (string, string) {
	header = strings.TrimSpace(header)
	scheme, value, ok := strings.Cut(header, " ")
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
	if !ok {
		return "", "", false
	}
	return login, password, true
}

func guestOn(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return strings.EqualFold(t, "true")
	default:
		return false
	}
}

func jsonObject(v any) map[string]any {
	switch t := v.(type) {
	case map[string]any:
		return t
	case string:
		var m map[string]any
		if json.Unmarshal([]byte(t), &m) == nil {
			return m
		}
	case []byte:
		var m map[string]any
		if json.Unmarshal(t, &m) == nil {
			return m
		}
	}
	return map[string]any{}
}

func actionList(v any) []string {
	switch t := v.(type) {
	case []string:
		return append([]string{}, t...)
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			out = append(out, fmt.Sprint(item))
		}
		return out
	case string:
		var arr []any
		if json.Unmarshal([]byte(t), &arr) == nil {
			return actionList(arr)
		}
		if t != "" {
			return []string{t}
		}
	}
	return nil
}
