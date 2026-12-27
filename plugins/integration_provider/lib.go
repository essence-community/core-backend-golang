package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
)

const (
	defaultTimeout = 660000 * time.Millisecond
	pgWalk         = `with recursive ot_interface as (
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

var Plugin = plugin.NewNullInitProviderPlugin("integration", NewProviderPlugin)

// ProviderPlugin выполняет цепочку t_interface и внешние вызовы.
type ProviderPlugin struct {
	plugin.ProviderPlugin
	name       string
	dataSource db.DataSource
	timeout    time.Duration
	http       *http.Client
	chains     sync.Map
}

// stepResult — итог одного SQL-шага цепочки.
type stepResult struct {
	params map[string]any
	rows   []map[string]any
	stream *db.ResultConnection
	first  map[string]any
	done   bool
	row    map[string]any
}

func NewProviderPlugin(name string, param *share.Config) (plugin.ProviderPlugin, error) {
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
	return newProvider(name, param, ds)
}

// newProvider собирает провайдер на уже выбранном источнике.
func newProvider(name string, param *share.Config, ds db.DataSource) (plugin.ProviderPlugin, error) {
	switch ds.GetType() {
	case db.PostgresType, db.OracleType:
	default:
		return nil, fmt.Errorf("unsupported data source type %s", ds.GetType())
	}
	timeout := defaultTimeout
	if ms, ok := param.GetInt("timeout"); ok && ms > 0 {
		timeout = time.Duration(ms) * time.Millisecond
	} else if raw, ok := param.GetString("timeout"); ok && raw != "" {
		if d, err := time.ParseDuration(raw); err == nil && d > 0 {
			timeout = d
		}
	}
	client := &http.Client{Timeout: timeout, Transport: http.DefaultTransport.(*http.Transport).Clone()}
	if raw, ok := param.GetString("proxy"); ok && strings.TrimSpace(raw) != "" {
		if proxyURL, err := parseProxy(raw); err == nil && proxyURL != nil {
			client.Transport.(*http.Transport).Proxy = http.ProxyURL(proxyURL)
		}
	}
	if err := share.ApplyHTTPSAgentParam(client, param); err != nil {
		return nil, err
	}
	return &ProviderPlugin{
		ProviderPlugin: plugin.NewNullProviderPlugin(name, param),
		name:           name,
		dataSource:     ds,
		timeout:        timeout,
		http:           client,
	}, nil
}

func (p *ProviderPlugin) Name() string { return p.name }

func (p *ProviderPlugin) Init(reload bool) error {
	plugin.DebugInit(p.name, reload)
	return nil
}

func (p *ProviderPlugin) Destroy() error { return nil }

// InitContext открывает соединение, пишет обход родителей по типу источника и загружает цепочку.
func (p *ProviderPlugin) InitContext(ctx *plugin.Context) share.ProcessError {
	plugin.DebugRequest(ctx, p.name, "InitContext")
	conn, err := p.dataSource.GetConnection()
	if err != nil {
		return share.NewProcessError(500, err.Error())
	}
	ctx.Query.SetConnection(&conn)
	(*ctx.Query.GetOutput())["result"] = nil
	(*ctx.Query.GetOutput())["cur_result"] = nil
	(*ctx.Query.GetInput())["ck_query"] = ctx.QueryName
	if ctx.Session != nil {
		(*ctx.Query.GetInput())["sess_session"] = ctx.Session.SessionId.String()
	}
	chain, perr := p.loadChain(ctx, conn)
	if perr != nil {
		conn.Release()
		return perr
	}
	p.chains.Store(ctx.RequestID, chain)
	return nil
}

// loadChain пишет обход родителей в query и читает цепочку. Строку auth из метаданных контекста не обходит.
func (p *ProviderPlugin) loadChain(ctx *plugin.Context, conn db.Connection) ([]map[string]any, share.ProcessError) {
	body := strings.TrimSpace(ctx.Query.GetBody())
	if row, ok := interfaceRow(ctx); ok && body != "" && !isWalk(body) {
		return []map[string]any{row}, nil
	}
	sql := pgWalk
	if conn.GetType() == db.OracleType {
		sql = oracleWalk
	}
	ctx.Query.SetBody(sql)
	q := db.NewQuery(sql)
	q.SetInput(cloneMap(*ctx.Query.GetInput()))
	rows, err := conn.HandleArrayWithQuery(ctx.Ctx, q, db.OptionHandler{IsStream: false})
	if err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	if len(rows) == 0 {
		return nil, error_gate.NOTFOUND_QUERY
	}
	return rows, nil
}

func (p *ProviderPlugin) ProcessSingle(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, p.name, "ProcessSingle")
	return p.run(ctx)
}

func (p *ProviderPlugin) ProcessStream(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, p.name, "ProcessStream")
	return p.run(ctx)
}

// run выполняет шаги цепочки. Для stream транзакцию открывает провайдер: шлюз делает это только для single.
func (p *ProviderPlugin) run(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	raw, ok := p.chains.LoadAndDelete(ctx.RequestID)
	if !ok {
		return nil, error_gate.NOTFOUND_QUERY
	}
	chain, _ := raw.([]map[string]any)
	connPtr := ctx.Query.GetConnection()
	if connPtr == nil {
		return nil, share.NewProcessError(500, "connection not found")
	}
	conn := *connPtr
	if ctx.Action != plugin.SingleAction && ctx.Action != plugin.UploadAction {
		if err := conn.StartTx(); err != nil {
			return nil, share.NewProcessError(500, err.Error())
		}
	}
	params := cloneMap(*ctx.Query.GetInput())
	var lastRow map[string]any
	for _, step := range chain {
		res, err := p.processStep(ctx, conn, step, params)
		if err != nil {
			_ = conn.RollBack()
			return nil, err
		}
		params = res.params
		if res.done {
			if res.stream != nil {
				return streamResult(res.stream, res.first), nil
			}
			if res.row != nil {
				return share.NewArrayResultWithData([]any{res.row}), nil
			}
			return share.NewArrayResultWithData(nil), nil
		}
		if res.row != nil {
			lastRow = res.row
		}
	}
	if lastRow != nil {
		return share.NewArrayResultWithData([]any{lastRow}), nil
	}
	return share.NewArrayResultWithData(nil), nil
}

// processStep выполняет cc_request и при необходимости cc_response.
func (p *ProviderPlugin) processStep(ctx *plugin.Context, conn db.Connection, step, params map[string]any) (stepResult, share.ProcessError) {
	ctx.Logger.Log(share.TraceLevel, "integration request", zap.String("sql", asString(step["cc_request"])))
	got, err := p.execSQL(ctx, conn, asString(step["cc_request"]), params)
	if err != nil {
		return stepResult{}, err
	}
	checked, err := p.checkResult(ctx, got, params, asString(step["cv_url_request"]))
	if err != nil {
		return stepResult{}, err
	}
	if checked.done || asString(step["cc_response"]) == "" {
		return checked, nil
	}
	next := prepareParams(checked.params)
	ctx.Logger.Log(share.TraceLevel, "integration response", zap.String("sql", asString(step["cc_response"])))
	got, err = p.execSQL(ctx, conn, asString(step["cc_response"]), next)
	if err != nil {
		return stepResult{}, err
	}
	return p.checkResult(ctx, got, next, asString(step["cv_url_response"]))
}

// execSQL выполняет шаг и читает первую строку, чтобы отличить result от обычного потока.
func (p *ProviderPlugin) execSQL(ctx *plugin.Context, conn db.Connection, sql string, params map[string]any) (stepResult, share.ProcessError) {
	if strings.TrimSpace(sql) == "" {
		return stepResult{}, share.NewProcessError(500, "empty integration sql")
	}
	q := db.NewQuery(sql)
	q.SetInput(cloneMap(params))
	(*q.GetOutput())["result"] = nil
	(*q.GetOutput())["cur_result"] = nil
	stream, err := conn.HandleResultWithQuery(ctx.Ctx, q, db.OptionHandler{IsStream: true})
	if err != nil {
		return stepResult{}, share.NewProcessError(500, err.Error())
	}
	first, ok := <-stream.Result
	if !ok {
		return stepResult{stream: stream, done: true, params: params}, nil
	}
	return stepResult{stream: stream, first: first, params: params}, nil
}

// checkResult разбирает первую строку: поток SQL, ошибка cv_error или внешний вызов.
func (p *ProviderPlugin) checkResult(ctx *plugin.Context, got stepResult, params map[string]any, rawURL string) (stepResult, share.ProcessError) {
	if got.done {
		got.params = params
		return got, nil
	}
	raw, ok := resultText(got.first)
	if !ok {
		got.done = true
		got.params = params
		return got, nil
	}
	drain(got.stream)
	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		ctx.Logger.Error("integration result", zap.String("result", raw), zap.Error(err))
		return stepResult{}, share.NewProcessError(500, err.Error())
	}
	if parsed == nil {
		parsed = map[string]any{}
	}
	if parsed["cv_error"] != nil {
		return stepResult{done: true, row: parsed, params: params}, nil
	}
	if strings.TrimSpace(rawURL) == "" {
		return stepResult{row: got.first, params: merge(params, parsed)}, nil
	}
	called, err := p.callRemote(ctx, rawURL, parsed)
	if err != nil {
		return stepResult{}, err
	}
	return stepResult{params: merge(merge(params, parsed), called)}, nil
}

// callRemote вызывает внешний сервис. Статус ответа не проверяется.
func (p *ProviderPlugin) callRemote(ctx *plugin.Context, rawURL string, param map[string]any) (map[string]any, share.ProcessError) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	q := u.Query()
	if ctx.Session != nil {
		q.Set("session", ctx.Session.SessionId.String())
	} else {
		q.Set("session", "")
	}
	u.RawQuery = q.Encode()
	method := strings.ToUpper(asString(param["method"]))
	if method == "" {
		method = http.MethodPost
	}
	var body io.Reader
	payload := asString(param["body"])
	if method != http.MethodGet {
		body = bytes.NewBufferString(payload)
	}
	req, err := http.NewRequestWithContext(ctx.Ctx, method, u.String(), body)
	if err != nil {
		return nil, share.NewProcessError(-1, "Ошибка вызова внешнего сервиса")
	}
	if cookie := ctx.RequestHeaders.Get("Cookie"); cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/json")
	}
	if headers, ok := param["headers"].(map[string]any); ok {
		for k, v := range headers {
			req.Header.Set(k, asString(v))
		}
	}
	resp, err := p.http.Do(req)
	if err != nil {
		ctx.Logger.Error("integration remote", zap.String("query", ctx.QueryName), zap.Error(err))
		return nil, share.NewProcessError(-1, "Ошибка вызова внешнего сервиса")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, share.NewProcessError(-1, "Ошибка вызова внешнего сервиса")
	}
	text := string(raw)
	headers := map[string]any{}
	for k, vals := range resp.Header {
		if len(vals) == 1 {
			headers[k] = vals[0]
		} else {
			headers[k] = vals
		}
	}
	return map[string]any{
		"headers_response": headers,
		"json_response":    text,
	}, nil
}

// streamResult отдаёт первую строку и остаток потока.
func streamResult(stream *db.ResultConnection, first map[string]any) *share.Result {
	res := share.NewResult()
	if stream != nil {
		res.Metadata = stream.Metadata
	}
	go func() {
		if first != nil {
			res.Result <- first
		}
		if stream != nil {
			for row := range stream.Result {
				res.Result <- row
			}
		}
		close(res.Result)
	}()
	return res
}

func drain(stream *db.ResultConnection) {
	if stream == nil {
		return
	}
	for range stream.Result {
	}
}

func interfaceRow(ctx *plugin.Context) (map[string]any, bool) {
	if ctx.ResponseMetadata == nil {
		return nil, false
	}
	row, ok := ctx.ResponseMetadata["interface"].(map[string]any)
	return row, ok && row != nil
}

func isWalk(sql string) bool {
	return strings.Contains(strings.ToLower(sql), "t_interface")
}

func resultText(row map[string]any) (string, bool) {
	if row == nil {
		return "", false
	}
	for _, key := range []string{"result", "RESULT"} {
		if v, ok := row[key]; ok && v != nil && asString(v) != "" {
			return asString(v), true
		}
	}
	return "", false
}

func prepareParams(params map[string]any) map[string]any {
	out := make(map[string]any, len(params))
	for k, v := range params {
		switch v.(type) {
		case map[string]any, []any:
			raw, err := json.Marshal(v)
			if err != nil {
				out[k] = v
			} else {
				out[k] = string(raw)
			}
		default:
			out[k] = v
		}
	}
	return out
}

func merge(base, extra map[string]any) map[string]any {
	out := cloneMap(base)
	for k, v := range extra {
		out[k] = v
	}
	return out
}

func cloneMap(src map[string]any) map[string]any {
	out := make(map[string]any, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func asString(v any) string {
	switch n := v.(type) {
	case string:
		return n
	case nil:
		return ""
	case []byte:
		return string(n)
	default:
		return fmt.Sprint(n)
	}
}

// parseProxy принимает URL или JSON прокси Node.
func parseProxy(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "{") {
		var obj map[string]any
		if err := json.Unmarshal([]byte(raw), &obj); err != nil {
			return nil, err
		}
		if u, _ := obj["url"].(string); u != "" {
			return url.Parse(u)
		}
		host := asString(obj["host"])
		if host == "" {
			return nil, fmt.Errorf("proxy host")
		}
		protocol := asString(obj["protocol"])
		if protocol == "" {
			protocol = "http"
		}
		protocol = strings.TrimSuffix(protocol, ":")
		port := asString(obj["port"])
		u := &url.URL{Scheme: protocol, Host: host}
		if port != "" && !strings.Contains(host, ":") {
			u.Host = host + ":" + port
		}
		if auth, ok := obj["auth"].(map[string]any); ok {
			u.User = url.UserPassword(asString(auth["username"]), asString(auth["password"]))
		} else if auth, _ := obj["auth"].(string); auth != "" {
			user, pass, _ := strings.Cut(auth, ":")
			u.User = url.UserPassword(user, pass)
		}
		return u, nil
	}
	return url.Parse(raw)
}
