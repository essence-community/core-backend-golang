package main

import (
	"context"
	"fmt"
	"os"
	"share"
	"share/db"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	zap.ReplaceGlobals(zap.NewNop())
	os.Exit(m.Run())
}

type fakeDS struct{}

func (fakeDS) GetType() db.DBType { return db.PostgresType }
func (fakeDS) GetParam() *share.Config {
	return nil
}
func (fakeDS) GetSchema() *string                    { return nil }
func (fakeDS) GetConnection() (db.Connection, error) { return nil, fmt.Errorf("no") }
func (fakeDS) Ping() bool                            { return false }
func (fakeDS) HandleResultWithQuery(context.Context, db.Query, db.OptionHandler) (*db.ResultConnection, error) {
	return nil, fmt.Errorf("no")
}
func (fakeDS) HandleSingleWithQuery(context.Context, db.Query, db.OptionHandler) (map[string]any, bool, error) {
	return nil, false, fmt.Errorf("no")
}
func (fakeDS) HandleArrayWithQuery(context.Context, db.Query, db.OptionHandler) ([]map[string]any, error) {
	return nil, fmt.Errorf("no")
}

type nopListen struct{}

func (nopListen) Close() error { return nil }

func TestHistoryReloadAndListenFlag(t *testing.T) {
	reloads := 0
	share.RegisterRuntime(share.Runtime{ReloadEssence: func() { reloads++ }})
	t.Cleanup(func() { share.RegisterRuntime(share.Runtime{}) })

	hist := []map[string]any{}
	p := &EventPlugin{
		name:  "pages",
		ds:    fakeDS{},
		every: 5000,
		query: func(body string, input map[string]any) ([]map[string]any, error) {
			if body == sqlNow {
				return []map[string]any{{"ct_change": "2026-01-01T00:00:00Z"}}, nil
			}
			return hist, nil
		},
	}
	if err := p.startMark(); err != nil {
		t.Fatal(err)
	}
	p.check()
	if reloads != 0 || p.mark != "2026-01-01T00:00:00Z" {
		t.Fatalf("empty history reload %d mark %s", reloads, p.mark)
	}
	hist = []map[string]any{{"ct_change": "2026-01-02T00:00:00Z"}}
	p.check()
	if reloads != 1 || p.mark != "2026-01-02T00:00:00Z" {
		t.Fatalf("reload %d mark %s", reloads, p.mark)
	}

	listened := false
	prev := listenEvents
	listenEvents = func(db.DataSource, string, func(string), func(error)) (db.Listener, error) {
		listened = true
		return nopListen{}, nil
	}
	t.Cleanup(func() { listenEvents = prev })
	p.listenOn = false
	if err := p.Init(false); err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	if listened {
		t.Fatal("listen opened while enableListen is false")
	}
	p.listenOn = true
	if err := p.Init(false); err != nil {
		t.Fatal(err)
	}
	if !listened {
		t.Fatal("listen not opened while enableListen is true")
	}
}

func TestDefaultTimer(t *testing.T) {
	pl, err := NewEventPlugin("pages", nil)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*EventPlugin)
	if p.every != 5000*time.Millisecond || p.listenOn {
		t.Fatalf("every %s listen %v", p.every, p.listenOn)
	}
}
