package share

import (
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestRuntimeBeforeRegister(t *testing.T) {
	RegisterRuntime(Runtime{})
	core, logs := observer.New(zapcore.ErrorLevel)
	zap.ReplaceGlobals(zap.New(core))
	t.Cleanup(func() {
		zap.ReplaceGlobals(zap.NewNop())
		RegisterRuntime(Runtime{})
	})

	if users := WsUsers("ad"); len(users) != 0 {
		t.Fatalf("users %v", users)
	}
	SendNotification("u", "ad", "hi")
	SendNotificationAll("all")
	SetMask(true)
	ReloadEssence()
	if err := DropProvider("ctx", "prov"); err != nil {
		t.Fatal(err)
	}
	if logs.Len() != 5 {
		t.Fatalf("refusals %d", logs.Len())
	}
}

func TestRuntimeAfterRegister(t *testing.T) {
	var sent, all, mask, reload, drop string
	RegisterRuntime(Runtime{
		Users: func(provider string) []string { return []string{provider} },
		Send: func(user, provider, text string) {
			sent = user + ":" + provider + ":" + text
		},
		SendAll:       func(text string) { all = text },
		SetMask:       func(on bool) { mask = "on" },
		ReloadEssence: func() { reload = "yes" },
		DropProvider: func(contextName, providerName string) error {
			drop = contextName + ":" + providerName
			return nil
		},
	})
	t.Cleanup(func() { RegisterRuntime(Runtime{}) })

	if got := WsUsers("ad"); len(got) != 1 || got[0] != "ad" {
		t.Fatalf("users %v", got)
	}
	SendNotification("u1", "ad", "text")
	SendNotificationAll("everyone")
	SetMask(true)
	ReloadEssence()
	if err := DropProvider("ctx", "prov"); err != nil {
		t.Fatal(err)
	}
	if sent != "u1:ad:text" || all != "everyone" || mask != "on" || reload != "yes" || drop != "ctx:prov" {
		t.Fatalf("sent %s all %s mask %s reload %s drop %s", sent, all, mask, reload, drop)
	}
}
