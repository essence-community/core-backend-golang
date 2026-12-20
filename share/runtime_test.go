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
	if users := ContextUsers("ctx"); len(users) != 0 {
		t.Fatalf("context users %v", users)
	}
	if sessions := ContextSessions(); len(sessions) != 0 {
		t.Fatalf("sessions %v", sessions)
	}
	SendNotification("u", "ad", "hi")
	SendNotificationAll("all")
	SetMask(true)
	ReloadEssence()
	if err := DropProvider("ctx", "prov"); err != nil {
		t.Fatal(err)
	}
	if err := BroadcastCluster("reloadProvider", nil); err != nil {
		t.Fatal(err)
	}
	if logs.Len() != 6 {
		t.Fatalf("refusals %d", logs.Len())
	}
}

func TestRuntimeAfterRegister(t *testing.T) {
	var sent, all, mask, reload, drop, broadcast string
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
		ContextUsers: func(contextName string) []map[string]any {
			return []map[string]any{{"ck_id": contextName}}
		},
		ContextSessions: func() []map[string]any {
			return []map[string]any{{"id": "s1"}}
		},
		Broadcast: func(query string, data []byte) error {
			broadcast = query + ":" + string(data)
			return nil
		},
	})
	t.Cleanup(func() { RegisterRuntime(Runtime{}) })

	if got := WsUsers("ad"); len(got) != 1 || got[0] != "ad" {
		t.Fatalf("users %v", got)
	}
	if got := ContextUsers("ctx"); len(got) != 1 || got[0]["ck_id"] != "ctx" {
		t.Fatalf("context users %v", got)
	}
	if got := ContextSessions(); len(got) != 1 || got[0]["id"] != "s1" {
		t.Fatalf("sessions %v", got)
	}
	SendNotification("u1", "ad", "text")
	SendNotificationAll("everyone")
	SetMask(true)
	ReloadEssence()
	if err := DropProvider("ctx", "prov"); err != nil {
		t.Fatal(err)
	}
	if err := BroadcastCluster("reloadProvider", []byte("p")); err != nil {
		t.Fatal(err)
	}
	if sent != "u1:ad:text" || all != "everyone" || mask != "on" || reload != "yes" || drop != "ctx:prov" || broadcast != "reloadProvider:p" {
		t.Fatalf("sent %s all %s mask %s reload %s drop %s broadcast %s", sent, all, mask, reload, drop, broadcast)
	}
}
