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
	"strconv"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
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
	"                        select jsonb_agg(distinct dra.ck_action::text) \n" +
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

// roleUserQuery — роли и действия для кэша role_user, как в CoreAuthPg.initTemp.
const roleUserQuery = "select\n" +
	"    tr.cv_name as role,\n" +
	"    jsonb_agg(tra.ck_action)::text as ca_action\n" +
	"from\n" +
	"    s_at.t_role tr\n" +
	"join s_at.t_role_action tra\n" +
	"on\n" +
	"    tr.ck_id = tra.ck_role\n" +
	"group by\n" +
	"    tr.cv_name\n"

// pgUsersQuery — каталог пользователей CoreAuthPg.initTemp.
const pgUsersQuery = "select jsonb_build_object('ck_id', case when tae.ck_id is null then u.ck_id::varchar else tae.ck_account_ext end,\n" +
	"                   'cv_login', u.cv_login,\n" +
	"                   'cv_name', u.cv_name,\n" +
	"                   'cv_surname', u.cv_surname,\n" +
	"                   'cv_patronymic', u.cv_patronymic,\n" +
	"                   'cv_email', u.cv_email,\n" +
	"                   'ck_provider_ext', tae.ck_provider,\n" +
	"                   'cv_timezone', u.cv_timezone) || coalesce(info.attr, '{}'::jsonb) as json\n" +
	"  from s_at.t_account u\n" +
	"  left join s_at.t_account_ext tae\n" +
	"    on tae.ck_account_int = u.ck_id\n" +
	"  left join (select a.ck_id,\n" +
	"                jsonb_object_agg(a.ck_d_info, pkg_json_account.f_decode_attr(ainf.cv_value, a.cr_type)) as attr\n" +
	"          from (select ac.ck_id, inf.ck_id as ck_d_info, inf.cr_type\n" +
	"                  from s_at.t_account ac, s_at.t_d_info inf) a\n" +
	"          left join s_at.t_account_info ainf\n" +
	"            on a.ck_d_info = ainf.ck_d_info and a.ck_id = ainf.ck_account\n" +
	"          where ainf.cv_value is not null\n" +
	"         group by a.ck_id) as info\n" +
	"    on u.ck_id = info.ck_id\n" +
	"    where u.cl_deleted = 0\n"

// pgActionsQuery — действия пользователей CoreAuthPg.initTemp.
const pgActionsQuery = "select distinct case when tae.ck_id is null then t.ck_account::varchar else tae.ck_account_ext end as ck_account, t.ck_action from (\n" +
	" select ur.ck_account, dra.ck_action\n" +
	"  from t_account_role ur\n" +
	"  join t_role_action dra on ur.ck_role = dra.ck_role\n" +
	" union all\n" +
	" select ta.ck_account, ta.ck_action from t_account_action ta \n" +
	") as t" +
	"  join s_at.t_account ta\n" +
	"    on ta.ck_id = t.ck_account\n" +
	"  left join s_at.t_account_ext tae\n" +
	"    on tae.ck_account_int = t.ck_account\n" +
	"    where ta.cl_deleted = 0\n"

var Plugin = plugin.NewNullInitAuthProviderPlugin("core_auth", NewProviderPlugin)

var listenEvents = db.Listen

const reloadWait = 5 * time.Second

type ProviderPlugin struct {
	plugin.AuthProviderPlugin
	name       string
	param      *share.Config
	dataSource db.DataSource
	guest      string
	duration   time.Duration
	store      plugin.SessionStore
	listen     db.Listener
	reload     *time.Timer
	mu         sync.Mutex
	closed     bool
}

func NewProviderPlugin(name string, param *share.Config) (plugin.AuthProviderPlugin, error) {
	raw, _ := param.GetString("sessionDuration")
	guest, _ := param.GetString("guestAccount")
	return &ProviderPlugin{
		AuthProviderPlugin: plugin.NewNullAuthProviderPlugin(name, param),
		name:               name,
		param:              param,
		guest:              guest,
		duration:           utils.ParseDuration(raw, 60*time.Minute),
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
	p.mu.Lock()
	p.store = store
	p.closed = false
	p.mu.Unlock()
	if !p.oracle() {
		if err := p.reloadCache(); err != nil {
			return err
		}
		p.startListen()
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

// reloadCache перечитывает role_user и каталог пользователей Postgres.
func (p *ProviderPlugin) reloadCache() error {
	p.mu.Lock()
	store := p.store
	p.mu.Unlock()
	if store == nil {
		return fmt.Errorf("auth lookup failed")
	}
	if err := p.saveRoleUser(store); err != nil {
		return err
	}
	return p.cacheUsers(store)
}

// startListen подписывает Postgres на events и перечитывает кэш по таблицам учёток.
func (p *ProviderPlugin) startListen() {
	if p.dataSource == nil || p.dataSource.GetType() != db.PostgresType {
		return
	}
	if _, ok := p.dataSource.(*db.Postgres); !ok {
		return
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	if p.listen != nil {
		_ = p.listen.Close()
		p.listen = nil
	}
	p.mu.Unlock()
	l, err := listenEvents(p.dataSource, "events", p.onNotify, p.onListenError)
	if err != nil {
		zap.L().Error("core auth listen", zap.String("name", p.name), zap.Error(err))
		time.AfterFunc(reloadWait, p.startListen)
		return
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		_ = l.Close()
		return
	}
	p.listen = l
	p.mu.Unlock()
}

// onNotify ставит отложенную перезагрузку кэша, если изменилась таблица учёток.
func (p *ProviderPlugin) onNotify(payload string) {
	if !watchTable(payload) {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	if p.reload != nil {
		p.reload.Stop()
	}
	p.reload = time.AfterFunc(reloadWait, func() {
		if err := p.reloadCache(); err != nil {
			zap.L().Error("core auth reload", zap.String("name", p.name), zap.Error(err))
		}
	})
}

// onListenError переподключает LISTEN после обрыва.
func (p *ProviderPlugin) onListenError(err error) {
	zap.L().Error("core auth listen", zap.String("name", p.name), zap.Error(err))
	time.AfterFunc(reloadWait, p.startListen)
}

// Destroy закрывает LISTEN и отложенную перезагрузку.
func (p *ProviderPlugin) Destroy() error {
	p.mu.Lock()
	p.closed = true
	if p.reload != nil {
		p.reload.Stop()
		p.reload = nil
	}
	l := p.listen
	p.listen = nil
	p.mu.Unlock()
	if l != nil {
		return l.Close()
	}
	return nil
}

// watchTable истинно, если payload events меняет учётки, роли или действия.
func watchTable(payload string) bool {
	var msg struct {
		Table string `json:"table"`
	}
	if json.Unmarshal([]byte(payload), &msg) != nil {
		return false
	}
	table := strings.ToLower(msg.Table)
	return strings.HasSuffix(table, "t_account") ||
		strings.HasSuffix(table, "t_account_role") ||
		strings.HasSuffix(table, "t_account_info") ||
		strings.HasSuffix(table, "t_role_action")
}

// saveRoleUser пишет в кэш role_user карту имя роли → список действий.
func (p *ProviderPlugin) saveRoleUser(store plugin.SessionStore) error {
	if p.dataSource == nil {
		return fmt.Errorf("auth lookup failed")
	}
	rows, err := p.dataSource.HandleArrayWithQuery(context.Background(), db.NewQuery(roleUserQuery), db.NewOptionHandler())
	if err != nil {
		return err
	}
	data := map[string]any{}
	for _, row := range rows {
		role := strings.TrimSpace(fmt.Sprint(row["role"]))
		if role == "" || role == "<nil>" {
			continue
		}
		data[role] = parseRoleActions(row["ca_action"])
	}
	if !store.SaveCache("role_user", data) {
		return fmt.Errorf("save role_user")
	}
	return nil
}

// cacheUsers кладёт в хранилище пользователей Postgres, как CoreAuthPg.initTemp.
func (p *ProviderPlugin) cacheUsers(store plugin.SessionStore) error {
	rows, err := p.dataSource.HandleArrayWithQuery(context.Background(), db.NewQuery(pgUsersQuery), db.NewOptionHandler())
	if err != nil {
		return err
	}
	users := map[string]map[string]any{}
	for _, row := range rows {
		user := jsonObject(row["json"])
		id := strings.TrimSpace(fmt.Sprint(user["ck_id"]))
		if id == "" || id == "<nil>" {
			continue
		}
		user["ca_actions"] = []any{}
		user["type_auth_provider"] = "COREAUTHPG"
		users[id] = user
	}
	actions, err := p.dataSource.HandleArrayWithQuery(context.Background(), db.NewQuery(pgActionsQuery), db.NewOptionHandler())
	if err != nil {
		return err
	}
	for _, row := range actions {
		id := strings.TrimSpace(fmt.Sprint(row["ck_account"]))
		user := users[id]
		if user == nil {
			continue
		}
		user["ca_actions"] = append(user["ca_actions"].([]any), actionInt(row["ck_action"]))
	}
	for id, user := range users {
		provider := p.name
		if ext := strings.TrimSpace(fmt.Sprint(user["ck_provider_ext"])); ext != "" && ext != "<nil>" {
			provider = ext
		}
		delete(user, "ck_provider_ext")
		login, _ := user["cv_login"].(string)
		if !store.SaveUser(id, provider, login, user) {
			return fmt.Errorf("save user %s", id)
		}
	}
	return nil
}

// actionInt приводит действие к числу, как parseInt в CoreAuthPg.
func actionInt(v any) any {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case string:
		if n, err := strconv.Atoi(t); err == nil {
			return n
		}
	}
	return v
}

// parseRoleActions разбирает jsonb_agg действий роли.
func parseRoleActions(v any) []any {
	switch t := v.(type) {
	case []any:
		return t
	case string:
		var arr []any
		if json.Unmarshal([]byte(t), &arr) == nil {
			return arr
		}
	case []byte:
		var arr []any
		if json.Unmarshal(t, &arr) == nil {
			return arr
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

// ProcessSingle implements plugin.ProviderPlugin.
func (p *ProviderPlugin) ProcessSingle(ctx *plugin.Context) (res *share.Result, e share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessSingle")
	var (
		r   *db.ResultConnection
		err error
	)
	ctx.Logger.Log(share.TraceLevel, "Run ProcessSingle Query", zap.Any("query", ctx.Query))
	if conn := ctx.Query.GetConnection(); conn != nil {
		r, err = (*conn).HandleResultWithQuery(ctx.Ctx, ctx.Query, db.OptionHandler{IsStream: false})
	} else {
		r, err = p.dataSource.HandleResultWithQuery(ctx.Ctx, ctx.Query, db.OptionHandler{IsStream: false})
	}

	if err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	res = share.NewResult()
	go func() {
		for val := range r.Result {
			res.Result <- val
		}
		close(res.Result)
	}()
	res.Metadata = r.Metadata
	return res, nil
}

// ProcessStream implements plugin.ProviderPlugin.
func (p *ProviderPlugin) ProcessStream(context *plugin.Context) (res *share.Result, e share.ProcessError) {
	plugin.DebugRequest(context, p.Name(), "ProcessStream")
	var (
		r   *db.ResultConnection
		err error
	)
	context.Logger.Log(share.TraceLevel, "Run ProcessStream Query", zap.Any("query", context.Query))
	if conn := context.Query.GetConnection(); conn != nil {
		r, err = (*conn).HandleResultWithQuery(context.Ctx, context.Query, db.OptionHandler{IsStream: true})
	} else {
		r, err = p.dataSource.HandleResultWithQuery(context.Ctx, context.Query, db.OptionHandler{IsStream: true})
	}

	if err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	res = share.NewResult()
	go func() {
		for val := range r.Result {
			res.Result <- val
		}
		close(res.Result)
	}()
	res.Metadata = r.Metadata
	return res, nil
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
		sess, ok := context.SessionStore.CreateSession(p.guest, p.name, p.duration, "", nil, map[string]any{})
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
	login, _ := data["cv_login"].(string)
	sess, ok := context.SessionStore.CreateSession(id, p.name, p.duration, login, actionList(actions), data)
	if !ok || sess == nil {
		return nil, error_gate.AUTH_UNAUTHORIZED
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
