package main

import (
	"bytes"
	"crypto/tls"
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

var Plugin = plugin.NewNullInitProviderPlugin("rest_essence_proxy", NewProviderPlugin)

type ProviderPlugin struct {
	plugin.ProviderPlugin
	gate     string
	timeout  time.Duration
	inHeads  []string
	outHeads []string
	skipOut  []string
	http     *http.Client
}

func NewProviderPlugin(name string, param *share.Config) (plugin.ProviderPlugin, error) {
	gate, _ := param.GetString("defaultGateUrl")
	seconds, ok := param.GetInt("timeout")
	if !ok || seconds == 0 {
		seconds = 660
	}
	in, _ := param.GetString("includeHeaderIn")
	out, _ := param.GetString("includeHeaderOut")
	skip, _ := param.GetString("excludeHeaderOut")
	client := &http.Client{Timeout: time.Duration(seconds) * time.Second, Transport: http.DefaultTransport.(*http.Transport).Clone()}
	if raw, ok := param.GetString("proxy"); ok && raw != "" {
		if strings.HasPrefix(raw, "{") {
			var m map[string]any
			_ = json.Unmarshal([]byte(raw), &m)
			if u, _ := m["url"].(string); u != "" {
				raw = u
			}
		}
		if pu, err := url.Parse(raw); err == nil {
			client.Transport.(*http.Transport).Proxy = http.ProxyURL(pu)
		}
	}
	if raw, ok := param.GetString("httpsAgent"); ok && strings.Contains(raw, `"rejectUnauthorized":false`) {
		client.Transport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}
	return &ProviderPlugin{
		ProviderPlugin: plugin.NewNullProviderPlugin(name, param),
		gate:           strings.TrimRight(gate, "/"),
		timeout:        time.Duration(seconds) * time.Second,
		inHeads:        split(in),
		outHeads:       split(out),
		skipOut:        split(skip),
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
	path := strings.TrimSpace(ctx.Query.GetBody())
	if path == "" {
		path, _ = ctx.Params["modifyMethod"].(string)
	}
	if strings.TrimSpace(path) == "" {
		return nil, error_gate.REQUIRED_PARAM
	}
	u, err := url.Parse(p.gate + "/" + strings.TrimLeft(path, "/"))
	if err != nil {
		return nil, error_gate.AUTH_CALL_REMOTE
	}
	q := u.Query()
	if ctx.Session != nil {
		q.Set("session", ctx.Session.SessionId.String())
	}
	u.RawQuery = q.Encode()
	method := ctx.Method
	if method == "" {
		method = http.MethodGet
	}
	var body io.Reader
	var ctype string
	if method != http.MethodGet && method != http.MethodHead {
		body, ctype = requestBody(ctx)
	}
	req, err := http.NewRequest(method, u.String(), body)
	if err != nil {
		return nil, error_gate.AUTH_CALL_REMOTE
	}
	copyHeader(req.Header, ctx.RequestHeaders, "Content-Type")
	copyHeader(req.Header, ctx.RequestHeaders, "Cookie")
	for _, name := range p.inHeads {
		copyHeader(req.Header, ctx.RequestHeaders, name)
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return nil, error_gate.AUTH_CALL_REMOTE
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusForbidden {
		return nil, error_gate.REQUIRED_AUTH
	}
	raw, _ := io.ReadAll(resp.Body)
	ct := resp.Header.Get("Content-Type")
	for _, name := range p.outHeads {
		if v := resp.Header.Get(name); v != "" {
			ctx.ResponseHeaders.Set(name, v)
		}
	}
	if strings.HasPrefix(ct, "application/json") {
		return jsonRows(raw)
	}
	if strings.HasPrefix(ct, "application/xml") || strings.HasPrefix(ct, "text/") {
		return share.NewArrayResultWithData([]any{map[string]any{"response_data": string(raw)}}), nil
	}
	for k, vals := range resp.Header {
		if listed(p.skipOut, k) || strings.EqualFold(k, "Date") || strings.EqualFold(k, "Host") {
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

func jsonRows(raw []byte) (*share.Result, share.ProcessError) {
	var arr []any
	if json.Unmarshal(raw, &arr) == nil {
		return share.NewArrayResultWithData(arr), nil
	}
	var body map[string]any
	if json.Unmarshal(raw, &body) != nil {
		return nil, share.NewProcessError(400, "json")
	}
	if _, ok := body["statusCode"]; ok {
		if msg, ok := body["error"]; ok {
			return nil, share.NewProcessError(asInt(body["statusCode"]), fmt.Sprint(msg))
		}
	}
	return share.NewArrayResultWithData([]any{body}), nil
}

func requestBody(ctx *plugin.Context) (io.Reader, string) {
	ct := ctx.RequestHeaders.Get("Content-Type")
	if !strings.Contains(ct, "multipart") {
		return nil, ""
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if files, ok := ctx.Params["files"].(map[string][]byte); ok {
		for name, data := range files {
			part, err := w.CreateFormFile(name, name)
			if err == nil {
				_, _ = part.Write(data)
			}
		}
	}
	for k, v := range ctx.Params {
		if k == "files" {
			continue
		}
		_ = w.WriteField(k, fmt.Sprint(v))
	}
	_ = w.Close()
	return &buf, w.FormDataContentType()
}

func copyHeader(dst, src http.Header, name string) {
	if v := src.Values(name); len(v) > 0 {
		dst[http.CanonicalHeaderKey(name)] = v
	}
}

func split(raw string) []string {
	if raw == "" {
		return nil
	}
	return strings.Split(raw, ",")
}

func listed(names []string, name string) bool {
	for _, n := range names {
		if strings.EqualFold(strings.TrimSpace(n), name) {
			return true
		}
	}
	return false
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
