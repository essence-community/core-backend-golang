package main

import (
	"context"
	"fmt"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const (
	loadSQL = `select q.* from t_interface q`
	findSQL = `select q.* from t_interface q where upper(q.ck_id) = upper(:ck_query)`
	pgWalk  = `with recursive ot_interface as (
select
    i.ck_id,
    i.ck_d_interface,
    i.ck_d_provider,
    i.cc_request,
    i.cc_response,
    i.cn_action,
    i.cv_url_request,
    i.cv_url_response,
    i.cv_description,
    1 as lvl,
    i.ck_parent
from
    s_it.t_interface i
where
    upper(i.ck_id) = upper(:ck_query)
union all
select
    i.ck_id,
    i.ck_d_interface,
    i.ck_d_provider,
    i.cc_request,
    i.cc_response,
    i.cn_action,
    i.cv_url_request,
    i.cv_url_response,
    i.cv_description,
    oi.lvl + 1 as lvl,
    i.ck_parent
from
    s_it.t_interface i
join ot_interface oi on
    oi.ck_id = i.ck_parent )
select
    ck_id,
    ck_d_interface,
    ck_d_provider,
    cc_request,
    cc_response,
    cn_action,
    cv_url_request,
    cv_url_response,
    cv_description,
    ck_parent
from
    ot_interface
order by
    lvl desc`
	oracleWalk = `select i.*
  from s_it.t_interface i
 start with upper(i.ck_id) = upper(:ck_query)
connect by i.ck_id = prior i.ck_parent
 order by level desc`
)

var Plugin = plugin.NewNullInitContextPlugin("integration_context", NewContextPlugin)

type contextPlugin struct {
	name    string
	param   *share.Config
	ds      db.DataSource
	dbType  db.DBType
	noCache bool
	mu      sync.RWMutex
	snap    map[string]map[string]any
}

func NewContextPlugin(name string, param *share.Config) (plugin.ContextPlugin, error) {
	if param == nil {
		return nil, fmt.Errorf("Not found db.dataSource provider %s", name)
	}
	dsName, ok := param.GetString("db.dataSource")
	if !ok || dsName == "" {
		return nil, fmt.Errorf("Not found db.dataSource provider %s", name)
	}
	ds, err := db.GetDataSourceManager().GetDataSource(dsName)
	if err != nil {
		return nil, err
	}
	return newContext(name, param, ds)
}

func newContext(name string, param *share.Config, ds db.DataSource) (plugin.ContextPlugin, error) {
	switch ds.GetType() {
	case db.PostgresType, db.OracleType:
	default:
		return nil, fmt.Errorf("unsupported data source type %s", ds.GetType())
	}
	noCache, _ := param.GetBool("disableCache")
	return &contextPlugin{
		name:    name,
		param:   param,
		ds:      ds,
		dbType:  ds.GetType(),
		noCache: noCache,
	}, nil
}

func (c *contextPlugin) Name() string { return c.name }

func (c *contextPlugin) Destroy() error { return nil }

func (c *contextPlugin) HandleResult(res *share.Result) (*share.Result, share.ProcessError) {
	plugin.DebugPlugin(c.Name(), "HandleResult")
	return nil, nil
}

func (c *contextPlugin) Init(reload bool) error {
	plugin.DebugInit(c.Name(), reload)
	if c.noCache {
		return nil
	}
	rows, err := c.ds.HandleArrayWithQuery(context.Background(), db.NewQuery(loadSQL), db.NewOptionHandler())
	if err != nil {
		return err
	}
	next := make(map[string]map[string]any, len(rows))
	for _, row := range rows {
		n := normRow(row)
		id, _ := n["ck_id"].(string)
		if id == "" {
			continue
		}
		if _, ok := next[id]; !ok {
			next[id] = n
		}
	}
	c.mu.Lock()
	c.snap = next
	c.mu.Unlock()
	return nil
}

func (c *contextPlugin) InitContext(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, c.Name(), "InitContext")
	key := strings.ToLower(ctx.QueryName)
	var row map[string]any
	fromSnap := false
	if !c.noCache {
		c.mu.RLock()
		if c.snap != nil {
			row, fromSnap = c.snap[key]
		}
		c.mu.RUnlock()
	}
	if !fromSnap {
		found, err := c.find(ctx.Ctx, ctx.QueryName)
		if err != nil {
			return nil, err
		}
		row = found
		if !c.noCache {
			c.mu.Lock()
			if c.snap == nil {
				c.snap = map[string]map[string]any{}
			}
			c.snap[key] = row
			c.mu.Unlock()
		}
	}
	if err := c.apply(ctx, row, fromSnap); err != nil {
		return nil, err
	}
	return nil, nil
}

func (c *contextPlugin) find(ctx context.Context, name string) (map[string]any, share.ProcessError) {
	q := db.NewQuery(findSQL)
	(*q.GetInput())["ck_query"] = name
	rows, err := c.ds.HandleArrayWithQuery(ctx, q, db.NewOptionHandler())
	if err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	if len(rows) == 0 {
		return nil, error_gate.NOTFOUND_QUERY
	}
	return normRow(rows[0]), nil
}

func (c *contextPlugin) apply(ctx *plugin.Context, row map[string]any, fromSnap bool) share.ProcessError {
	kind := strings.ToLower(asString(row["ck_d_interface"]))
	reqAuth := ctx.Action == plugin.AuthAction || paramIsAuth(ctx)
	if kind != "auth" {
		ctx.Query.SetIsNeedSession(true)
		if !reqAuth {
			id := asString(row["cn_action"])
			if ctx.Session == nil || !slices.Contains(ctx.Session.Action, id) {
				return error_gate.AUTH_DENIED
			}
		}
	} else {
		ctx.Query.SetIsNeedSession(false)
	}
	if p, ok := row["ck_d_provider"].(string); ok {
		ctx.ProviderName = p
	}
	if _, ok := ctx.Params["action"]; !ok || reqAuth {
		ctx.Action = actionOf(kind)
	}
	if fromSnap && kind == "auth" {
		ctx.Query.SetBody(asString(row["cc_request"]))
	} else if c.dbType == db.OracleType {
		ctx.Query.SetBody(oracleWalk)
	} else {
		ctx.Query.SetBody(pgWalk)
	}
	if ctx.ResponseMetadata == nil {
		ctx.ResponseMetadata = map[string]any{}
	}
	ctx.ResponseMetadata["interface"] = row
	return nil
}

func paramIsAuth(ctx *plugin.Context) bool {
	raw, ok := ctx.Params["action"]
	return ok && strings.EqualFold(asString(raw), "auth")
}

func actionOf(kind string) plugin.ActionType {
	switch kind {
	case "select", "streamselect":
		return plugin.StreamAction
	case "dml", "streamdml":
		return plugin.SingleAction
	case "auth":
		return plugin.AuthAction
	case "file", "file_download":
		return plugin.DownloadAction
	case "upload", "file_upload":
		return plugin.UploadAction
	default:
		return plugin.StreamAction
	}
}

func normRow(row map[string]any) map[string]any {
	out := make(map[string]any, len(row))
	for k, v := range row {
		out[k] = v
	}
	if id, ok := out["ck_id"]; ok {
		out["ck_id"] = strings.ToLower(asString(id))
	}
	if v, ok := out["cn_action"]; ok {
		out["cn_action"] = actionID(v)
	}
	return out
}

func actionID(v any) string {
	switch n := v.(type) {
	case int:
		return strconv.FormatInt(int64(n), 10)
	case int32:
		return strconv.FormatInt(int64(n), 10)
	case int64:
		return strconv.FormatInt(n, 10)
	case float64:
		return strconv.FormatInt(int64(n), 10)
	case string:
		s := strings.TrimSpace(n)
		if i, err := strconv.ParseInt(s, 10, 64); err == nil {
			return strconv.FormatInt(i, 10)
		}
		return s
	default:
		s := strings.TrimSpace(fmt.Sprint(v))
		if i, err := strconv.ParseInt(s, 10, 64); err == nil {
			return strconv.FormatInt(i, 10)
		}
		return s
	}
}

func asString(v any) string {
	switch n := v.(type) {
	case string:
		return n
	case nil:
		return ""
	default:
		return fmt.Sprint(n)
	}
}
