package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"share"
	"share/error_gate"
	"share/plugin"
	"strings"
	"testing"
	"time"
)

func TestProxy(t *testing.T) {
	var gotMethod, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		raw, _ := io.ReadAll(r.Body)
		gotBody = string(raw)
		switch r.URL.Query().Get("mode") {
		case "err":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":false,"err_code":400,"err_text":"no"}`))
		case "file":
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Date", "yesterday")
			w.Header().Set("X-File", "1")
			_, _ = w.Write([]byte("xyz"))
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"data":[{"a":1},{"a":2}],"metaData":{"n":1}}`))
		}
	}))
	defer srv.Close()

	cfg := share.NewConfig()
	cfg.Set("gateUrl", srv.URL)
	pl, err := NewProviderPlugin("proxy_transparent", cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*ProviderPlugin)
	if p.timeout != 660*time.Second {
		t.Fatal(p.timeout)
	}
	ctx := plugin.NewContext()
	ctx.Method = http.MethodPost
	ctx.RequestHeaders.Set("Content-Type", "application/json")
	ctx.RequestHeaders.Set("Content-Length", "9")
	ctx.Params["q"] = "v"
	res, perr := p.ProcessSingle(&ctx)
	if perr != nil || gotMethod != http.MethodPost || !strings.Contains(gotBody, `"q":"v"`) || strings.Contains(gotBody, "content-length") {
		t.Fatalf("post %s %s %v", gotMethod, gotBody, perr)
	}
	if (<-res.Result).(map[string]any)["a"] != float64(1) || res.Metadata["n"] != float64(1) {
		t.Fatalf("rows meta %#v", res.Metadata)
	}

	ctx.QueryParams["mode"] = "err"
	if _, perr = p.ProcessSingle(&ctx); perr == nil || perr.GetCode() != 400 || perr.Error() != "no" {
		t.Fatalf("err %v", perr)
	}

	ctx.QueryParams["mode"] = "file"
	res, perr = p.ProcessSingle(&ctx)
	if perr != nil || res.Code != share.Break {
		t.Fatal(perr, res)
	}
	if string((<-res.Result).([]byte)) != "xyz" || ctx.ResponseHeaders.Get("X-File") != "1" || ctx.ResponseHeaders.Get("Date") != "" {
		t.Fatalf("file headers %#v", ctx.ResponseHeaders)
	}

	p.http.Transport = errTrip{}
	if _, perr = p.ProcessSingle(&ctx); perr != error_gate.AUTH_CALL_REMOTE {
		t.Fatalf("net %v", perr)
	}
}

type errTrip struct{}

func (errTrip) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errNo("down")
}

type errNo string

func (e errNo) Error() string { return string(e) }
