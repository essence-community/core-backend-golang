package http

import (
	"testing"

	"share"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestRegisterProcessRuntime(t *testing.T) {
	core, logs := observer.New(zapcore.ErrorLevel)
	zap.ReplaceGlobals(zap.New(core))
	t.Cleanup(func() {
		zap.ReplaceGlobals(zap.NewNop())
		share.RegisterRuntime(share.Runtime{})
	})
	RegisterProcessRuntime()
	share.SendNotificationAll("probe")
	share.SetMask(false)
	share.ReloadEssence()
	if err := share.DropProvider("ctx", "missing"); err != nil {
		t.Fatal(err)
	}
	if users := share.ContextUsers("missing"); len(users) != 0 {
		t.Fatalf("users %v", users)
	}
	if sessions := share.ContextSessions(); len(sessions) != 0 {
		t.Fatalf("sessions %v", sessions)
	}
	if err := share.BroadcastCluster("reloadProvider", []byte(`{"name":"missing"}`)); err != nil {
		t.Fatal(err)
	}
	if logs.Len() != 0 {
		t.Fatalf("runtime still unregistered: %v", logs.All())
	}
}
