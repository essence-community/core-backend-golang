package main

import (
	"net/http"
	"net/http/httptest"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestEssence(t *testing.T) {
	var hits int
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		got = r.URL.String()
		switch r.URL.Query().Get("mode") {
		case "deny":
			w.WriteHeader(http.StatusForbidden)
		case "file":
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("X-Skip", "1")
			_, _ = w.Write([]byte("bin"))
		default:
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Out", "yes")
			_, _ = w.Write([]byte(`[{"a":1},{"a":2}]`))
		}
	}))
	defer srv.Close()

	cfg := share.NewConfig()
	cfg.Set("defaultGateUrl", srv.URL)
	cfg.Set("timeout", 10)
	cfg.Set("includeHeaderOut", "X-Out")
	cfg.Set("excludeHeaderOut", "X-Skip")
	pl, err := NewProviderPlugin("rest_essence_proxy", cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*ProviderPlugin)
	if p.timeout != 10*time.Second {
		t.Fatal(p.timeout)
	}
	ctx := plugin.NewContext()
	ctx.Method = http.MethodGet
	ctx.Query = db.NewQuery("  ")
	if _, perr := p.ProcessSingle(&ctx); perr != error_gate.REQUIRED_PARAM || hits != 0 {
		t.Fatalf("empty %v hits %d", perr, hits)
	}
	sid := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	sess := share.NewSession()
	sess.SessionId = sid
	ctx.Session = &sess
	ctx.Query = db.NewQuery("iface/list")
	res, perr := p.ProcessSingle(&ctx)
	if perr != nil || !strings.HasSuffix(strings.Split(got, "?")[0], "iface/list") || !strings.Contains(got, sid.String()) {
		t.Fatalf("url %s %v", got, perr)
	}
	if (<-res.Result).(map[string]any)["a"] != float64(1) || ctx.ResponseHeaders.Get("X-Out") != "yes" {
		t.Fatalf("header %s", ctx.ResponseHeaders.Get("X-Out"))
	}
	ctx.Query = db.NewQuery("iface/list?mode=deny")
	if _, perr = p.ProcessSingle(&ctx); perr != error_gate.REQUIRED_AUTH {
		t.Fatalf("deny %v", perr)
	}
	ctx.Query = db.NewQuery("iface/list?mode=file")
	res, perr = p.ProcessSingle(&ctx)
	if perr != nil || res.Code != share.Break || ctx.ResponseHeaders.Get("X-Skip") != "" {
		t.Fatalf("file %v %s", perr, ctx.ResponseHeaders.Get("X-Skip"))
	}

	p.http.Transport = errTrip{}
	ctx.Query = db.NewQuery("iface/list")
	if _, perr = p.ProcessSingle(&ctx); perr != error_gate.AUTH_CALL_REMOTE {
		t.Fatalf("net %v", perr)
	}
}

type errTrip struct{}

func (errTrip) RoundTrip(*http.Request) (*http.Response, error) { return nil, errNo("down") }

type errNo string

func (e errNo) Error() string { return string(e) }
