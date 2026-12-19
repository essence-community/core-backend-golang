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
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.URL.Path == "/raw" {
			_, _ = w.Write([]byte("xyz"))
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
	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q, method: "GET", proxyResult: true})`, srv.URL+"/raw"))
	res, perr = p.ProcessSingle(&ctx)
	if perr != nil || res.Code != share.Break || string((<-res.Result).([]byte)) != "xyz" {
		t.Fatalf("proxy %v", perr)
	}
	ctx.Query = db.NewQuery(fmt.Sprintf(`({url: %q})`, srv.URL+"/deny"))
	if _, perr = p.ProcessSingle(&ctx); perr != error_gate.REQUIRED_AUTH {
		t.Fatalf("deny %v", perr)
	}
	ctx.Query = db.NewQuery("{{{")
	if _, perr = p.ProcessSingle(&ctx); perr == nil || perr.GetCode() != 101 {
		t.Fatalf("syntax %v", perr)
	}
}
