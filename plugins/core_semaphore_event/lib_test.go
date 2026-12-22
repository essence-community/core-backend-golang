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

type fakeDS struct{ kind db.DBType }

func (f fakeDS) GetType() db.DBType { return f.kind }
func (f fakeDS) GetParam() *share.Config {
	return nil
}
func (f fakeDS) GetSchema() *string                    { return nil }
func (f fakeDS) GetConnection() (db.Connection, error) { return nil, fmt.Errorf("no") }
func (f fakeDS) Ping() bool                            { return false }
func (f fakeDS) HandleResultWithQuery(context.Context, db.Query, db.OptionHandler) (*db.ResultConnection, error) {
	return nil, fmt.Errorf("no")
}
func (f fakeDS) HandleSingleWithQuery(context.Context, db.Query, db.OptionHandler) (map[string]any, bool, error) {
	return nil, false, fmt.Errorf("no")
}
func (f fakeDS) HandleArrayWithQuery(context.Context, db.Query, db.OptionHandler) ([]map[string]any, error) {
	return nil, fmt.Errorf("no")
}

type nopListen struct{}

func (nopListen) Close() error { return nil }

func TestStartMaskAndMissingRow(t *testing.T) {
	var masks []bool
	share.RegisterRuntime(share.Runtime{SetMask: func(on bool) { masks = append(masks, on) }})
	t.Cleanup(func() { share.RegisterRuntime(share.Runtime{}) })

	reads := 0
	p := &EventPlugin{
		name: "sem",
		ds:   fakeDS{kind: db.PostgresType},
		query: func() ([]map[string]any, error) {
			reads++
			if reads == 1 {
				return nil, nil
			}
			return []map[string]any{{"cn_value": 1}}, nil
		},
	}
	p.stop = make(chan struct{})
	p.apply()
	if len(masks) != 0 {
		t.Fatalf("missing row changed mask %v", masks)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && len(masks) == 0 {
		time.Sleep(20 * time.Millisecond)
	}
	close(p.stop)
	if len(masks) != 1 || !masks[0] {
		t.Fatalf("retry mask %v reads %d", masks, reads)
	}
}

func TestPostgresPayloadAndOraclePoll(t *testing.T) {
	var masks []bool
	share.RegisterRuntime(share.Runtime{SetMask: func(on bool) { masks = append(masks, on) }})
	t.Cleanup(func() { share.RegisterRuntime(share.Runtime{}) })

	p := &EventPlugin{name: "sem", ds: fakeDS{kind: db.PostgresType}}
	p.onNotify(`{"table":"T_SEMAPHORE","data":{"cn_value":0}}`)
	if len(masks) != 1 || masks[0] {
		t.Fatalf("payload mask %v", masks)
	}

	listened := false
	prev := listenEvents
	listenEvents = func(db.DataSource, string, func(string), func(error)) (db.Listener, error) {
		listened = true
		return nopListen{}, nil
	}
	t.Cleanup(func() { listenEvents = prev })
	ora := &EventPlugin{
		name:  "sem",
		ds:    fakeDS{kind: db.OracleType},
		query: func() ([]map[string]any, error) { return []map[string]any{{"cn_value": 0}}, nil },
	}
	if err := ora.Init(false); err != nil {
		t.Fatal(err)
	}
	defer ora.Destroy()
	if listened {
		t.Fatal("oracle opened listen")
	}
}
