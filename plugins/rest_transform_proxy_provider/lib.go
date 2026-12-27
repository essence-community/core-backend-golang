package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"share"
	"share/error_gate"
	"share/plugin"
	"share/script"
	"strings"
	"time"
)

var Plugin = plugin.NewNullInitProviderPlugin("rest_transform_proxy", NewProviderPlugin)

type ProviderPlugin struct {
	plugin.ProviderPlugin
	gate    string
	timeout time.Duration
	extraQ  map[string]string
	extraH  map[string]string
	copyH   []string
	http    *http.Client
}

func NewProviderPlugin(name string, param *share.Config) (plugin.ProviderPlugin, error) {
	gate, _ := param.GetString("defaultGateUrl")
	seconds, ok := param.GetInt("timeout")
	if !ok || seconds == 0 {
		seconds = 660
	}
	copy, _ := param.GetString("defaultIncludeHeader")
	client := &http.Client{Timeout: time.Duration(seconds) * time.Second}
	if err := share.ApplyHTTPSAgentParam(client, param); err != nil {
		return nil, err
	}
	return &ProviderPlugin{
		ProviderPlugin: plugin.NewNullProviderPlugin(name, param),
		gate:           strings.TrimRight(gate, "/"),
		timeout:        time.Duration(seconds) * time.Second,
		extraQ:         strMap(param, "extraParam"),
		extraH:         strMap(param, "extraHeaderIn"),
		copyH:          split(copy),
		http:           client,
	}, nil
}

func (p *ProviderPlugin) ProcessSingle(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessSingle")
	return p.run(ctx)
}

func (p *ProviderPlugin) ProcessStream(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessStream")
	return p.run(ctx)
}

func (p *ProviderPlugin) run(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	body := strings.TrimSpace(ctx.Query.GetBody())
	modify, _ := ctx.Params["modifyMethod"].(string)
	if body == "" && strings.TrimSpace(modify) == "" {
		return nil, error_gate.REQUIRED_PARAM
	}
	if body == "" {
		body = modify
	}
	globals := map[string]any{}
	for k, v := range *ctx.Query.GetInput() {
		globals[k] = v
	}
	n := &nested{cache: map[string]any{}}
	globals["callRequest"] = func(cfg map[string]any, name string) (any, error) {
		return p.child(ctx, n, globals, cfg, name)
	}
	val, err := script.Eval(ctx.Ctx, body, globals)
	if n.stop != nil {
		return n.stop, nil
	}
	if n.err != nil {
		return nil, n.err
	}
	if err != nil {
		return nil, share.NewProcessError(101, err.Error())
	}
	cfg, _ := val.(map[string]any)
	res, _, errCall := p.exec(ctx, cfg, globals, n)
	if n.stop != nil {
		return n.stop, nil
	}
	if n.err != nil {
		return nil, n.err
	}
	return res, errCall
}

// nested хранит кэш имён и обрыв вложенного callRequest.
type nested struct {
	cache map[string]any
	err   share.ProcessError
	stop  *share.Result
}

// child выполняет вложенный вызов и при том же имени возвращает сохранённый ответ.
func (p *ProviderPlugin) child(ctx *plugin.Context, n *nested, globals map[string]any, cfg map[string]any, name string) (any, error) {
	if name != "" {
		if v, ok := n.cache[name]; ok {
			return v, nil
		}
	}
	saved := clone(globals)
	defer restore(globals, saved)
	res, stop, err := p.exec(ctx, cfg, globals, n)
	if err != nil {
		n.err = err
		return nil, err
	}
	if stop {
		if res != nil {
			n.stop = res
		}
		return nil, fmt.Errorf("break")
	}
	rows := collect(res)
	if name != "" {
		n.cache[name] = rows
	}
	return rows, nil
}

// exec выполняет один вызов. stop истинен, если breakExecute или breakResult оборвали цепочку.
func (p *ProviderPlugin) exec(ctx *plugin.Context, cfg map[string]any, globals map[string]any, n *nested) (*share.Result, bool, share.ProcessError) {
	for _, key := range []string{"breakExecute", "breakExecuteAsync"} {
		expr, _ := cfg[key].(string)
		if expr == "" {
			continue
		}
		stop, err := script.Eval(ctx.Ctx, expr, globals)
		if n.stop != nil || n.err != nil {
			return nil, true, n.err
		}
		if err != nil {
			return nil, false, share.NewProcessError(400, err.Error())
		}
		if truthy(stop) {
			return share.NewArrayResultWithData(rowsOf(stop)), true, nil
		}
	}
	rawURL, _ := cfg["url"].(string)
	if rawURL == "" {
		rawURL = p.gate + "/" + ctx.QueryName
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, false, share.NewProcessError(101, err.Error())
	}
	q := u.Query()
	for k, v := range p.extraQ {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()
	method, _ := cfg["method"].(string)
	if method == "" {
		method = ctx.Method
	}
	if method == "" {
		method = http.MethodGet
	}
	wait := p.timeout
	if ms, ok := num(cfg["timeout"]); ok {
		wait = time.Duration(ms) * time.Millisecond
	}
	client, err := p.clientFor(cfg, wait)
	if err != nil {
		return nil, false, error_gate.AUTH_CALL_REMOTE
	}
	var rbody io.Reader
	if method != http.MethodGet && method != http.MethodHead {
		if cfg["json"] != nil {
			raw, _ := json.Marshal(cfg["json"])
			rbody = bytes.NewReader(raw)
		} else if form, ok := cfg["form"].(map[string]any); ok {
			v := url.Values{}
			for k, val := range form {
				v.Set(k, fmt.Sprint(val))
			}
			rbody = strings.NewReader(v.Encode())
		}
	}
	req, err := http.NewRequest(method, u.String(), rbody)
	if err != nil {
		return nil, false, error_gate.AUTH_CALL_REMOTE
	}
	if headers, ok := cfg["headers"].(map[string]any); ok {
		for k, v := range headers {
			req.Header.Set(k, fmt.Sprint(v))
		}
	}
	for k, v := range p.extraH {
		req.Header.Set(k, v)
	}
	for _, name := range p.copyH {
		if v := ctx.RequestHeaders.Get(name); v != "" {
			req.Header.Set(name, v)
		}
	}
	if cfg["json"] != nil && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, false, error_gate.AUTH_CALL_REMOTE
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if truthy(cfg["proxyResult"]) {
		for k, vals := range resp.Header {
			if strings.EqualFold(k, "Date") || strings.EqualFold(k, "Host") {
				continue
			}
			ctx.ResponseHeaders[k] = vals
		}
		ctx.ResponseCode = resp.StatusCode
		out := share.NewResultWithCode(share.Break)
		go func() {
			out.Result <- raw
			close(out.Result)
		}()
		return out, true, nil
	}
	var parsed any
	if json.Unmarshal(raw, &parsed) != nil {
		parsed = string(raw)
	}
	if path, _ := cfg["resultPath"].(string); path != "" {
		parsed = walk(parsed, path)
	}
	result := parsed
	rows := rowsOf(result)
	globals["rows"] = rows
	globals["jt_result"] = result
	globals["jt_response_status"] = resp.StatusCode
	headers := make(map[string]string, len(resp.Header))
	for k := range resp.Header {
		headers[k] = resp.Header.Get(k)
	}
	globals["jt_response_headers"] = headers
	for _, key := range []string{"breakResultAsync", "breakResult"} {
		expr, _ := cfg[key].(string)
		if expr == "" {
			continue
		}
		stop, err := script.Eval(ctx.Ctx, expr, globals)
		if n.stop != nil || n.err != nil {
			return nil, true, n.err
		}
		if err != nil {
			return nil, false, share.NewProcessError(400, err.Error())
		}
		if truthy(stop) {
			return share.NewArrayResultWithData(rows), true, nil
		}
	}
	for _, key := range []string{"resultParseAsync", "resultParse"} {
		expr, _ := cfg[key].(string)
		if expr == "" {
			continue
		}
		next, err := script.Eval(ctx.Ctx, expr, globals)
		if n.stop != nil || n.err != nil {
			return nil, true, n.err
		}
		if err != nil {
			return nil, false, share.NewProcessError(400, err.Error())
		}
		result = next
		rows = rowsOf(next)
		globals["rows"] = rows
		globals["jt_result"] = result
	}
	for _, key := range []string{"resultRowParseAsync", "resultRowParse"} {
		expr, _ := cfg[key].(string)
		if expr == "" {
			continue
		}
		if arr, ok := result.([]any); ok {
			next := make([]any, len(arr))
			for i, row := range arr {
				globals["jt_result_row"] = row
				globals["jt_result_row_index"] = i
				parsedRow, err := script.Eval(ctx.Ctx, expr, globals)
				if n.stop != nil || n.err != nil {
					return nil, true, n.err
				}
				if err != nil {
					return nil, false, share.NewProcessError(400, err.Error())
				}
				next[i] = parsedRow
			}
			result = next
			rows = next
		}
	}

	return share.NewArrayResultWithData(rows), false, nil
}

// collect читает все строки результата.
func collect(res *share.Result) []any {
	var rows []any
	for v := range res.Result {
		rows = append(rows, v)
	}
	return rows
}

// clone копирует глобальные переменные выражения.
func clone(globals map[string]any) map[string]any {
	saved := make(map[string]any, len(globals))
	for k, v := range globals {
		saved[k] = v
	}
	return saved
}

// restore возвращает глобальные переменные после вложенного вызова.
func restore(globals, saved map[string]any) {
	for k := range globals {
		delete(globals, k)
	}
	for k, v := range saved {
		globals[k] = v
	}
}

func strMap(param *share.Config, key string) map[string]string {
	raw, ok := param.GetString(key)
	if !ok || raw == "" {
		return nil
	}
	var m map[string]string
	_ = json.Unmarshal([]byte(raw), &m)
	return m
}

func split(raw string) []string {
	if raw == "" {
		return nil
	}
	return strings.Split(raw, ",")
}

func num(v any) (float64, bool) {
	n, ok := v.(float64)
	return n, ok
}

// clientFor берёт httpsAgent из разобранного cfg, иначе оставляет настройки провайдера.
func (p *ProviderPlugin) clientFor(cfg map[string]any, wait time.Duration) (*http.Client, error) {
	raw := agentText(nil)
	if cfg != nil {
		raw = agentText(cfg["httpsAgent"])
	}
	if raw == "" {
		p.http.Timeout = wait
		return p.http, nil
	}
	client := &http.Client{Timeout: wait}
	if tr, ok := p.http.Transport.(*http.Transport); ok && tr != nil {
		client.Transport = tr.Clone()
	}
	if err := share.ApplyHTTPSAgent(client, raw); err != nil {
		return nil, err
	}
	return client, nil
}

// agentText приводит httpsAgent вызова к JSON-строке.
func agentText(v any) string {
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	case map[string]any:
		raw, err := json.Marshal(t)
		if err != nil {
			return ""
		}
		return string(raw)
	default:
		return ""
	}
}

func truthy(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t != "" && t != "false"
	default:
		return v != nil
	}
}

func rowsOf(v any) []any {
	if arr, ok := v.([]any); ok {
		return arr
	}
	if v == nil {
		return nil
	}
	return []any{v}
}

func walk(v any, path string) any {
	cur := v
	for _, part := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return cur
}
