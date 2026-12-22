package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"share"
	"share/db"
	"testing"

	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	zap.ReplaceGlobals(zap.NewNop())
	os.Exit(m.Run())
}

type fakeDS struct {
	kind db.DBType
}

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

func TestClientText(t *testing.T) {
	text, sent, ok := clientText(map[string]any{"ck_id": "n1", "cv_message": "plain"})
	if !ok || sent != 2 || text != "" {
		t.Fatalf("plain %s %d %v", text, sent, ok)
	}
	text, sent, ok = clientText(map[string]any{"ck_id": "n1", "cv_message": `{"export_excel":"/x","note":"no"}`})
	if !ok || sent != 2 || text != `[{"data":{"url":"/x"},"event":"export_excel"}]` {
		t.Fatalf("excel %s", text)
	}
	text, _, _ = clientText(map[string]any{"ck_id": "n1", "cv_message": `{"reloadpageobject":{"id":"p"}}`})
	if text != `[{"data":{"id":"p"},"event":"reloadpageobject"}]` {
		t.Fatalf("reload %s", text)
	}
	text, _, _ = clientText(map[string]any{"ck_id": "n1", "cv_message": `{"jt_message":"hi"}`})
	var got []map[string]any
	if err := json.Unmarshal([]byte(text), &got); err != nil {
		t.Fatal(err)
	}
	data := got[0]["data"].(map[string]any)
	if got[0]["event"] != "notification" || data["ck_id"] != "n1" || data["jt_message"] != "hi" {
		t.Fatalf("note %s", text)
	}
	_, sent, ok = clientText(map[string]any{"ck_id": "n1", "cv_message": `{`})
	if ok || sent != 0 {
		t.Fatalf("bad json sent %d ok %v", sent, ok)
	}
}

func TestReadSkipsEmptyUsersAndMarks(t *testing.T) {
	var queries int
	var sent []string
	var marks []string
	share.RegisterRuntime(share.Runtime{
		Users: func(string) []string { return nil },
		Send: func(user, provider, text string) {
			sent = append(sent, user+":"+text)
		},
	})
	t.Cleanup(func() { share.RegisterRuntime(share.Runtime{}) })

	p := &EventPlugin{
		name:     "note",
		provider: "ad",
		ds:       fakeDS{kind: db.PostgresType},
		query: func(body string, input map[string]any) ([]map[string]any, error) {
			queries++
			if body == sqlGetPG {
				raw, _ := json.Marshal([]map[string]any{{
					"ck_id": "n1", "ck_user": "u1", "cv_message": `{"cv_error":"e"}`,
				}})
				return []map[string]any{{"cv_json": string(raw)}}, nil
			}
			marks = append(marks, input["json"].(string))
			return nil, nil
		},
	}
	p.read()
	if queries != 0 || len(sent) != 0 {
		t.Fatalf("empty users queried %d sent %v", queries, sent)
	}

	share.RegisterRuntime(share.Runtime{
		Users: func(string) []string { return []string{"u1"} },
		Send: func(user, provider, text string) {
			sent = append(sent, user+":"+provider+":"+text)
		},
	})
	p.read()
	if queries == 0 || len(sent) != 1 || len(marks) != 1 {
		t.Fatalf("queries %d sent %v marks %v", queries, sent, marks)
	}
	if !json.Valid([]byte(marks[0])) || !containsSent(marks[0], 2) {
		t.Fatalf("mark %s", marks[0])
	}
}

func TestOraclePollDoesNotListen(t *testing.T) {
	listened := false
	prev := listenEvents
	listenEvents = func(db.DataSource, string, func(string), func(error)) (db.Listener, error) {
		listened = true
		return nopListen{}, nil
	}
	t.Cleanup(func() { listenEvents = prev })

	p := &EventPlugin{
		name:  "note",
		ds:    fakeDS{kind: db.OracleType},
		every: 5,
		query: func(string, map[string]any) ([]map[string]any, error) { return nil, nil },
	}
	if err := p.Init(false); err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	if listened {
		t.Fatal("oracle opened listen")
	}
}

func TestPostgresNotifyReads(t *testing.T) {
	prev := listenEvents
	var cb func(string)
	listenEvents = func(_ db.DataSource, channel string, onNotify func(string), _ func(error)) (db.Listener, error) {
		if channel != "events" {
			t.Fatalf("channel %s", channel)
		}
		cb = onNotify
		return nopListen{}, nil
	}
	t.Cleanup(func() { listenEvents = prev })

	reads := 0
	share.RegisterRuntime(share.Runtime{Users: func(string) []string { return []string{"u1"} }})
	t.Cleanup(func() { share.RegisterRuntime(share.Runtime{}) })
	p := &EventPlugin{
		name:  "note",
		ds:    fakeDS{kind: db.PostgresType},
		every: 60,
		query: func(body string, _ map[string]any) ([]map[string]any, error) {
			if body == sqlGetPG {
				reads++
			}
			return []map[string]any{{"cv_json": "[]"}}, nil
		},
	}
	if err := p.Init(false); err != nil {
		t.Fatal(err)
	}
	defer p.Destroy()
	before := reads
	cb(`{"table":"public.t_notification"}`)
	if reads != before+1 {
		t.Fatalf("reads %d -> %d", before, reads)
	}
}

func containsSent(raw string, sent int) bool {
	var msg map[string]any
	if json.Unmarshal([]byte(raw), &msg) != nil {
		return false
	}
	data, _ := msg["data"].(map[string]any)
	n, _ := data["cl_sent"].(float64)
	return int(n) == sent
}
