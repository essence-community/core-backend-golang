package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"share"
	"share/error_gate"
	"share/plugin"
	"strconv"
	"strings"
	"time"
)

var Plugin = plugin.NewNullInitProviderPlugin("proxy_transparent", NewProviderPlugin)

type ProviderPlugin struct {
	plugin.ProviderPlugin
	gate    string
	timeout time.Duration
	http    *http.Client
}

func NewProviderPlugin(name string, param *share.Config) (plugin.ProviderPlugin, error) {
	gate, _ := param.GetString("gateUrl")
	seconds, ok := param.GetInt("timeout")
	if !ok || seconds == 0 {
		seconds = 660
	}
	client := &http.Client{Timeout: time.Duration(seconds) * time.Second}
	if err := share.ApplyHTTPSAgentParam(client, param); err != nil {
		return nil, err
	}
	return &ProviderPlugin{
		ProviderPlugin: plugin.NewNullProviderPlugin(name, param),
		gate:           gate,
		timeout:        time.Duration(seconds) * time.Second,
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
	p.http.Timeout = p.timeout
	method := ctx.Method
	if method == "" {
		method = http.MethodPost
	}
	u, err := url.Parse(p.gate)
	if err != nil {
		return nil, error_gate.AUTH_CALL_REMOTE
	}
	q := u.Query()
	for k, v := range ctx.QueryParams {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()
	var body io.Reader
	var ctype string
	if method != http.MethodGet && method != http.MethodHead {
		body, ctype = requestBody(ctx)
	}
	req, err := http.NewRequest(method, u.String(), body)
	if err != nil {
		return nil, error_gate.AUTH_CALL_REMOTE
	}
	for k, vals := range ctx.RequestHeaders {
		if hop(k) {
			continue
		}
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return nil, error_gate.AUTH_CALL_REMOTE
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		return jsonResult(raw)
	}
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
	return out, nil
}

func requestBody(ctx *plugin.Context) (io.Reader, string) {
	ct := ctx.RequestHeaders.Get("Content-Type")
	if strings.Contains(ct, "multipart") {
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		for _, key := range []string{"action", "session", "provider", "query", "plugin"} {
			if v, ok := ctx.Params[key]; ok {
				_ = w.WriteField(key, fmt.Sprint(v))
			}
		}
		if files, ok := ctx.Params["files"].(map[string][]byte); ok {
			for name, data := range files {
				part, err := w.CreateFormFile(name, name)
				if err == nil {
					_, _ = part.Write(data)
				}
			}
		}
		_ = w.Close()
		return &buf, w.FormDataContentType()
	}
	if strings.Contains(ct, "urlencoded") {
		v := url.Values{}
		for _, key := range []string{"action", "session", "provider", "query", "plugin"} {
			v.Set(key, fmt.Sprint(ctx.Params[key]))
		}
		return strings.NewReader(v.Encode()), ct
	}
	raw, _ := json.Marshal(ctx.Params)
	return bytes.NewReader(raw), ct
}

func jsonResult(raw []byte) (*share.Result, share.ProcessError) {
	var body map[string]any
	if json.Unmarshal(raw, &body) != nil {
		return nil, share.NewProcessError(400, "json")
	}
	if success, ok := body["success"].(bool); ok && !success && fmt.Sprint(body["err_code"]) != "" && body["err_code"] != nil {
		return nil, share.NewProcessError(asInt(body["err_code"]), fmt.Sprint(body["err_text"]))
	}
	rows := []any{body}
	if data, ok := body["data"]; ok {
		rows = rowsOf(data)
	} else if gateKeys(body) {
		rows = nil
	}
	res := share.NewArrayResultWithData(rows)
	if meta, ok := body["metaData"].(map[string]any); ok {
		res.Metadata = meta
	}
	return res, nil
}

func gateKeys(body map[string]any) bool {
	for k := range body {
		switch k {
		case "total", "data", "metaData", "success", "err_code", "err_text":
		default:
			return false
		}
	}
	return true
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

func hop(name string) bool {
	switch strings.ToLower(name) {
	case "content-encoding", "content-length", "transfer-encoding":
		return true
	default:
		return false
	}
}

func asInt(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case string:
		i, _ := strconv.Atoi(n)
		return i
	default:
		return 400
	}
}
