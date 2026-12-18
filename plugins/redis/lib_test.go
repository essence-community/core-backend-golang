package main

import (
	"share"
	"share/db"
	"share/plugin"
	"testing"
)

func TestRedis(t *testing.T) {
	cfg := share.NewConfig()
	cfg.Set("extra", `{"db":1}`)
	pl, err := NewProviderPlugin("redis", cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*ProviderPlugin)
	if p.extra["db"] != float64(1) {
		t.Fatalf("extra %#v", p.extra)
	}
	var called bool
	p.do = func(cmd string, args []any) (any, error) {
		called = true
		if cmd != "GET" || len(args) != 1 || args[0] != "k" {
			t.Fatalf("cmd %s %#v", cmd, args)
		}
		return "v", nil
	}
	ctx := plugin.NewContext()
	ctx.Query = db.NewQuery(`({command: "GET", args: [jt_in_param]})`)
	(*ctx.Query.GetInput())["jt_in_param"] = "k"
	res, perr := p.ProcessSingle(&ctx)
	if perr != nil {
		t.Fatal(perr)
	}
	if got := <-res.Result; got != "v" {
		t.Fatalf("row %#v", got)
	}

	called = false
	ctx.Query = db.NewQuery("{{{")
	if _, perr = p.ProcessSingle(&ctx); perr == nil || called {
		t.Fatalf("syntax %v called %v", perr, called)
	}

	p.do = func(string, []any) (any, error) { return nil, errNo("unknown") }
	ctx.Query = db.NewQuery(`({command: "nope", args: []})`)
	if _, perr = p.ProcessSingle(&ctx); perr == nil {
		t.Fatal("expected unknown command")
	}

	p.do = func(string, []any) (any, error) {
		return map[string]any{"data": map[string]any{"items": []any{"a", "b"}}}, nil
	}
	ctx.Query = db.NewQuery(`({command: "GET", args: ["k"], resultPath: "data.items"})`)
	res, perr = p.ProcessSingle(&ctx)
	if perr != nil {
		t.Fatal(perr)
	}
	if got := <-res.Result; got != "a" {
		t.Fatalf("path %#v", got)
	}

	bare, _ := NewProviderPlugin("redis", share.NewConfig())
	ctx.Query = db.NewQuery(`({command: "GET", args: ["k"]})`)
	if _, perr = bare.ProcessSingle(&ctx); perr == nil || perr.Error() == "" {
		t.Fatal("expected connection error")
	}
}

type errNo string

func (e errNo) Error() string { return string(e) }
