package main

import (
	"os"
	"share"
	"testing"

	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	zap.ReplaceGlobals(zap.NewNop())
	os.Exit(m.Run())
}

func TestLocalizationNotify(t *testing.T) {
	var got []string
	share.RegisterRuntime(share.Runtime{SendAll: func(text string) { got = append(got, text) }})
	t.Cleanup(func() { share.RegisterRuntime(share.Runtime{}) })
	p := &EventPlugin{name: "loc"}
	p.onNotify(`{"table":"s.t_localization","data":{"ck_id":"a","cv_value":"b"}}`)
	p.onNotify(`{"table":"t_notification","data":{"ck_id":"a"}}`)
	if len(got) != 1 || got[0] != `[{"data":{"ck_id":"a","cv_value":"b"},"event":"localization"}]` {
		t.Fatalf("sent %v", got)
	}
}
