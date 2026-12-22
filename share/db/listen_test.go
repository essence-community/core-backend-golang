package db

import (
	"context"
	"fmt"
	"share"
	"testing"
)

type stubDS struct {
	kind DBType
}

func (s stubDS) GetType() DBType { return s.kind }
func (s stubDS) GetParam() *share.Config {
	return nil
}
func (s stubDS) GetSchema() *string                 { return nil }
func (s stubDS) GetConnection() (Connection, error) { return nil, fmt.Errorf("no conn") }
func (s stubDS) Ping() bool                         { return false }
func (s stubDS) HandleResultWithQuery(context.Context, Query, OptionHandler) (*ResultConnection, error) {
	return nil, fmt.Errorf("no query")
}
func (s stubDS) HandleSingleWithQuery(context.Context, Query, OptionHandler) (map[string]any, bool, error) {
	return nil, false, fmt.Errorf("no query")
}
func (s stubDS) HandleArrayWithQuery(context.Context, Query, OptionHandler) ([]map[string]any, error) {
	return nil, fmt.Errorf("no query")
}

type stubListen struct {
	closed bool
}

func (s *stubListen) Close() error {
	s.closed = true
	return nil
}

func TestListenRejectsOracle(t *testing.T) {
	called := false
	prev := listenOpen
	listenOpen = func(DataSource, string, func(string), func(error)) (Listener, error) {
		called = true
		return &stubListen{}, nil
	}
	t.Cleanup(func() { listenOpen = prev })

	_, err := Listen(stubDS{kind: OracleType}, "events", nil, nil)
	if err == nil {
		t.Fatal("oracle listen must fail")
	}
	if called {
		t.Fatal("oracle must not open listener")
	}
}

func TestListenPostgresDeliversAndCloses(t *testing.T) {
	prev := listenOpen
	var got string
	hold := &stubListen{}
	listenOpen = func(_ DataSource, channel string, onNotify func(string), _ func(error)) (Listener, error) {
		if channel != "events" {
			t.Fatalf("channel %s", channel)
		}
		onNotify(`{"table":"t_notification"}`)
		return hold, nil
	}
	t.Cleanup(func() { listenOpen = prev })

	l, err := Listen(stubDS{kind: PostgresType}, "events", func(payload string) { got = payload }, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != `{"table":"t_notification"}` {
		t.Fatalf("payload %s", got)
	}
	if err = l.Close(); err != nil || !hold.closed {
		t.Fatalf("close %v closed %v", err, hold.closed)
	}
}
