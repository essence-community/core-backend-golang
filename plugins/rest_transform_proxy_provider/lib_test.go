package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"testing"
	"time"
)

func TestTransform(t *testing.T) {
	var method, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		if r.URL.Path == "/deny" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"no"}`))
			return
		}
		if r.URL.Path == "/raw" {
			w.Header().Set("X-Out", "yes")
			_, _ = w.Write([]byte("xyz"))
			return
		}
		if r.URL.Path == "/child" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":7}`))
			return
		}
		if r.URL.Path == "/other" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":9}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"a":1},{"a":2}]}`))
	}))
	defer srv.Close()

	cfg := share.NewConfig()
	cfg.Set("timeout", 660)
	pl, err := NewProviderPlugin("rest_transform_proxy", cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*ProviderPlugin)
	ctx := plugin.NewContext()
	ctx.Query = db.NewQuery(" ")
	if _, perr := p.ProcessSingle(&ctx); perr != error_gate.REQUIRED_PARAM {
		t.Fatalf("empty %v", perr)
	}
	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q, method: "POST", json: {a: 1}, resultPath: "data", timeout: 1000})`, srv.URL))
	res, perr := p.ProcessSingle(&ctx)
	if perr != nil || method != http.MethodPost || body != `{"a":1}` || p.http.Timeout != time.Second {
		t.Fatalf("call %s %s timeout %s err %v", method, body, p.http.Timeout, perr)
	}
	if (<-res.Result).(map[string]any)["a"] != float64(1) {
		t.Fatal("path")
	}
	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q, resultPath: "data", resultRowParse: "({a: jt_result_row.a, i: jt_result_row_index})"})`, srv.URL))
	res, perr = p.ProcessSingle(&ctx)
	row, _ := (<-res.Result).(map[string]any)
	if perr != nil || row["a"] != float64(1) || row["i"] != float64(0) {
		t.Fatalf("row %#v %v", row, perr)
	}
	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q, resultPath: "data", resultRowParseAsync: "({i: jt_result_row_index})"})`, srv.URL))
	res, perr = p.ProcessSingle(&ctx)
	row, _ = (<-res.Result).(map[string]any)
	if perr != nil || row["i"] != float64(0) {
		t.Fatalf("row async %#v %v", row, perr)
	}
	method = ""
	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q, breakExecuteAsync: "({ok: true})"})`, srv.URL))
	res, perr = p.ProcessSingle(&ctx)
	row, _ = (<-res.Result).(map[string]any)
	if perr != nil || method != "" || row["ok"] != true {
		t.Fatalf("break execute %#v %s %v", row, method, perr)
	}
	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q, method: "POST", json: {id: callRequest({url: %q}, "c")[0].id, again: callRequest({url: %q}, "c")[0].id}})`, srv.URL, srv.URL+"/child", srv.URL+"/other"))
	res, perr = p.ProcessSingle(&ctx)
	if perr != nil || body != `{"again":7,"id":7}` {
		t.Fatalf("callRequest %s %v", body, perr)
	}
	_ = res
	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q, method: "GET", proxyResult: true})`, srv.URL+"/raw"))
	res, perr = p.ProcessSingle(&ctx)
	if perr != nil || res.Code != share.Break || string((<-res.Result).([]byte)) != "xyz" || ctx.ResponseHeaders.Get("X-Out") != "yes" || ctx.ResponseHeaders.Get("Date") != "" {
		t.Fatalf("proxy %v %#v", perr, ctx.ResponseHeaders)
	}
	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q})`, srv.URL+"/deny"))
	res, perr = p.ProcessSingle(&ctx)
	if perr != nil || (<-res.Result).(map[string]any)["error"] != "no" {
		t.Fatalf("deny %v", perr)
	}
	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q, resultParseAsync: "({s: jt_response_status, ct: jt_response_headers['Content-Type']})"})`, srv.URL+"/deny"))
	res, perr = p.ProcessSingle(&ctx)
	row, _ = (<-res.Result).(map[string]any)
	if perr != nil || row["s"] != float64(403) || row["ct"] != "application/json" {
		t.Fatalf("status %#v %v", row, perr)
	}
	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q, breakResultAsync: "jt_response_status >= 400", resultParse: "({s: 1})"})`, srv.URL+"/deny"))
	res, perr = p.ProcessSingle(&ctx)
	if perr != nil || (<-res.Result).(map[string]any)["error"] != "no" {
		t.Fatalf("break async %v", perr)
	}
	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q, proxyResult: true})`, srv.URL+"/deny"))
	res, perr = p.ProcessSingle(&ctx)
	if perr != nil || ctx.ResponseCode != http.StatusForbidden || string((<-res.Result).([]byte)) != `{"error":"no"}` {
		t.Fatalf("proxy deny %v", perr)
	}
	ctx.Query = db.NewQuery("{{{")
	if _, perr = p.ProcessSingle(&ctx); perr == nil || perr.GetCode() != 101 {
		t.Fatalf("syntax %v", perr)
	}
}

func TestHTTPSAgentFromParsedCfg(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"ok":true}]`))
	}))
	defer srv.Close()

	pl, err := NewProviderPlugin("rest_transform_proxy", share.NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*ProviderPlugin)
	ctx := plugin.NewContext()
	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q})`, srv.URL))
	if _, perr := p.ProcessSingle(&ctx); perr == nil {
		t.Fatal("expected tls verify error")
	}

	for _, body := range []string{
		fmt.Sprintf(`({url: %q, httpsAgent: {rejectUnauthorized: false}})`, srv.URL),
		fmt.Sprintf(`({url: %q, httpsAgent: "{\"rejectUnauthorized\":false}"})`, srv.URL),
	} {
		ctx.Query = db.NewQuery(body)
		res, perr := p.ProcessSingle(&ctx)
		if perr != nil {
			t.Fatalf("cfg httpsAgent %s: %v", body, perr)
		}
		row, _ := (<-res.Result).(map[string]any)
		if row["ok"] != true {
			t.Fatalf("row %#v", row)
		}
	}

	providerCfg := share.NewConfig()
	providerCfg.Set("httpsAgent", `{"rejectUnauthorized":false}`)
	pl, err = NewProviderPlugin("rest_transform_proxy", providerCfg)
	if err != nil {
		t.Fatal(err)
	}
	p = pl.(*ProviderPlugin)
	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q})`, srv.URL))
	res, perr := p.ProcessSingle(&ctx)
	if perr != nil {
		t.Fatalf("provider httpsAgent %v", perr)
	}
	row, _ := (<-res.Result).(map[string]any)
	if row["ok"] != true {
		t.Fatalf("provider row %#v", row)
	}

	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q, httpsAgent: {rejectUnauthorized: true}})`, srv.URL))
	if _, perr = p.ProcessSingle(&ctx); perr == nil {
		t.Fatal("cfg httpsAgent must override provider")
	}
}
