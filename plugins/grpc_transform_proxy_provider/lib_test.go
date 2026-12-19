package main

import (
	"os"
	"path/filepath"
	"share"
	"share/db"
	"share/plugin"
	"testing"
)

func TestGrpc(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.proto")
	proto := "syntax = \"proto3\"; package demo; service Greeter { rpc Hello (HelloRequest) returns (HelloReply); }"
	if err := os.WriteFile(path, []byte(proto), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := share.NewConfig()
	cfg.Set("proto", path)
	cfg.Set("host", "127.0.0.1")
	cfg.Set("port", "50051")
	pl, err := NewProviderPlugin("grpc_transform_proxy", cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*ProviderPlugin)
	if err = p.Init(false); err != nil {
		t.Fatal(err)
	}
	calls := 0
	p.invoke = func(target, method string, args any) (any, error) {
		calls++
		if target != "demo.Greeter" || method != "Hello" {
			t.Fatalf("call %s %s", target, method)
		}
		return map[string]any{"ok": true}, nil
	}
	ctx := plugin.NewContext()
	ctx.Query = db.NewQuery(`({package: "demo", service: "Greeter", method: "Hello", args: {name: "a"}, streamResponse: false})`)
	res, perr := p.ProcessSingle(&ctx)
	if perr != nil {
		t.Fatal(perr)
	}
	if (<-res.Result).(map[string]any)["ok"] != true {
		t.Fatal("row")
	}
	if _, perr = p.ProcessSingle(&ctx); perr != nil {
		t.Fatal(perr)
	}
	if p.builds != 1 || p.loads != 1 || calls != 2 {
		t.Fatalf("builds %d loads %d calls %d", p.builds, p.loads, calls)
	}
	ctx.Query = db.NewQuery(`({package: "demo", service: "Greeter", method: "Missing"})`)
	before := calls
	if _, perr = p.ProcessSingle(&ctx); perr == nil || perr.GetCode() != 101 || calls != before {
		t.Fatalf("missing %v calls %d", perr, calls)
	}
	ctx.Query = db.NewQuery(`({package: "demo", service: "Greeter", method: "Hello", checkServerIdentity: "false"})`)
	if _, perr = p.ProcessSingle(&ctx); perr == nil || perr.GetCode() != 400 || calls != before {
		t.Fatalf("cert %v", perr)
	}

	ssl := share.NewConfig()
	ssl.Set("proto", path)
	ssl.Set("host", "127.0.0.1")
	ssl.Set("port", "1")
	ssl.Set("typeCredentials", "ssl")
	bad, _ := NewProviderPlugin("grpc_transform_proxy", ssl)
	if bad.Init(false) == nil {
		t.Fatal("ssl without key")
	}
	broken := share.NewConfig()
	broken.Set("proto", "syntax = \"proto3\";")
	broken.Set("host", "127.0.0.1")
	broken.Set("port", "1")
	noSvc, _ := NewProviderPlugin("grpc_transform_proxy", broken)
	if noSvc.Init(false) == nil {
		t.Fatal("no service")
	}
}

func TestNoCache(t *testing.T) {
	cfg := share.NewConfig()
	cfg.Set("proto", `syntax = "proto3"; package demo; service Greeter { rpc Hello (A) returns (B); }`)
	cfg.Set("host", "127.0.0.1")
	cfg.Set("port", "1")
	cfg.Set("cacheClient", false)
	pl, err := NewProviderPlugin("grpc_transform_proxy", cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*ProviderPlugin)
	if err = p.Init(false); err != nil {
		t.Fatal(err)
	}
	p.invoke = func(string, string, any) (any, error) { return map[string]any{"ok": true}, nil }
	ctx := plugin.NewContext()
	ctx.Query = db.NewQuery(`({service: "Greeter", method: "Hello"})`)
	if _, perr := p.ProcessSingle(&ctx); perr != nil {
		t.Fatal(perr)
	}
	if _, perr := p.ProcessSingle(&ctx); perr != nil {
		t.Fatal(perr)
	}
	if p.builds != 2 {
		t.Fatal(p.builds)
	}
}
