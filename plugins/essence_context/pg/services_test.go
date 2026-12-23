package pg

import (
	"share"
	"share/error_gate"
	"share/plugin"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type memStore struct {
	users    map[string]map[string]any
	sessions map[uuid.UUID]*share.Session
}

func (m *memStore) LoadSession(uuid.UUID) (*share.Session, bool) { return nil, false }
func (m *memStore) CreateSession(string, string, time.Duration, string, []string, map[string]any) (*share.Session, bool) {
	return nil, false
}
func (m *memStore) SaveSession(sess *share.Session) bool {
	if m.sessions == nil {
		m.sessions = map[uuid.UUID]*share.Session{}
	}
	m.sessions[sess.SessionId] = sess
	return true
}
func (m *memStore) DeleteSession(uuid.UUID) bool     { return true }
func (m *memStore) IsExpire(uuid.UUID) bool          { return false }
func (m *memStore) IsExpires([]uuid.UUID) uuid.UUIDs { return nil }
func (m *memStore) DeleteUser(string, string) bool   { return true }
func (m *memStore) LoadUsers(string) ([]map[string]any, bool) {
	return nil, false
}
func (m *memStore) SaveCache(string, map[string]any) bool { return true }
func (m *memStore) DeleteCache(string) bool               { return true }
func (m *memStore) LoadCache(string) (map[string]any, bool) {
	return nil, false
}
func (m *memStore) LoadUser(id, provider string) (map[string]any, bool) {
	row, ok := m.users[id+"_"+provider]
	return row, ok
}
func (m *memStore) SaveUser(id, provider, _ string, data map[string]any) bool {
	if m.users == nil {
		m.users = map[string]map[string]any{}
	}
	m.users[id+"_"+provider] = data
	return true
}

func pageJSON() map[string]any {
	return map[string]any{
		"json": map[string]any{"filter": map[string]any{"ck_page": "p1"}},
	}
}

func TestOnlinePageServices(t *testing.T) {
	ds := &fakeDS{
		rows: testRows(),
		one: map[string]map[string]any{
			"p1": testRows()["pages"][0],
			"po1": {
				"ck_id":     "po1",
				"cn_action": "1",
				"json":      map[string]any{"ck_id": "po1", "cv_name": "obj"},
			},
		},
	}
	pl, err := NewOnlineContextPlugin("essence", nil, ds)
	if err != nil {
		t.Fatal(err)
	}

	denied := newCtx(GET_PAGE_QUERY, pageJSON())
	res, err := pl.InitContext(denied)
	if err != error_gate.REQUIRED_AUTH || res != nil {
		t.Fatalf("page без сессии: res %v err %v", res, err)
	}

	ctx := newCtx(GET_PAGE_QUERY, pageJSON())
	ctx.Session = &share.Session{Action: []string{"1"}}
	res, err = pl.InitContext(ctx)
	if err != nil || res == nil {
		t.Fatalf("v1 res %v err %v", res, err)
	}
	if rows := readRows(t, res); len(rows) != 0 {
		t.Fatalf("v1 children %#v", rows)
	}

	ctx = newCtx(GET_PAGE_2_QUERY, pageJSON())
	ctx.Session = &share.Session{Action: []string{"1"}}
	res, err = pl.InitContext(ctx)
	if err != nil || res == nil {
		t.Fatalf("v3 res %v err %v", res, err)
	}
	rows := readRows(t, res)
	if len(rows) != 1 {
		t.Fatalf("v3 %#v", rows)
	}
	page, _ := rows[0].(map[string]any)
	if _, ok := page["route"]; !ok {
		t.Fatalf("v3 без route %#v", page)
	}

	empty := newCtx(GET_PAGE_OBJECTS_QUERY, map[string]any{"json": map[string]any{"filter": map[string]any{}}})
	res, err = pl.InitContext(empty)
	if err != nil || res == nil || len(readRows(t, res)) != 0 {
		t.Fatalf("v2 без ck_parent res %v err %v", res, err)
	}

	ctx = newCtx(GET_PAGE_OBJECTS_QUERY, map[string]any{"json": map[string]any{"filter": map[string]any{"ck_parent": "p1"}}})
	ctx.Session = &share.Session{Action: []string{"1"}}
	res, err = pl.InitContext(ctx)
	if err != nil || res == nil {
		t.Fatalf("v2 res %v err %v", res, err)
	}

	obj := newCtx(GET_PAGE_OBJECT_QUERY, map[string]any{"json": `{"filter":{"ck_page_object":"po1"}}`})
	obj.Session = &share.Session{Action: []string{"1"}}
	res, err = pl.InitContext(obj)
	if err != nil || res == nil {
		t.Fatalf("object res %v err %v", res, err)
	}
	got := readRows(t, res)
	if len(got) != 1 || got[0].(map[string]any)["ck_id"] != "po1" {
		t.Fatalf("object %#v", got)
	}
}

func TestMetaResetCache(t *testing.T) {
	ds := &fakeDS{rows: testRows()}
	online, err := NewOnlineContextPlugin("essence", nil, ds)
	if err != nil {
		t.Fatal(err)
	}
	_, err = online.InitContext(newCtx(META_RESET_CACHE_QUERY, nil))
	if err != error_gate.REQUIRED_AUTH {
		t.Fatalf("без сессии %v", err)
	}
	ctx := newCtx(META_RESET_CACHE_QUERY, nil)
	ctx.Session = &share.Session{}
	res, err := online.InitContext(ctx)
	if err != nil || res == nil {
		t.Fatalf("online reset res %v err %v", res, err)
	}

	cache, err := NewCacheContextPlugin("essence", nil, ds)
	if err != nil {
		t.Fatal(err)
	}
	if err := cache.Init(false); err != nil {
		t.Fatal(err)
	}
	arrays := ds.arrays
	rows := testRows()
	rows["queries"][0]["cc_query"] = "select 9"
	ds.rows = rows
	ctx = newCtx(META_RESET_CACHE_QUERY, nil)
	ctx.Session = &share.Session{}
	res, err = cache.InitContext(ctx)
	if err != nil || res == nil {
		t.Fatalf("cache reset res %v err %v", res, err)
	}
	if ds.arrays <= arrays {
		t.Fatal("MetaResetCache не перечитал снимок")
	}
	again := newCtx("Q1", nil)
	if _, err := cache.InitContext(again); err != nil || again.Query.GetBody() != "select 9" {
		t.Fatalf("после сброса body %q err %v", again.Query.GetBody(), err)
	}
}

func TestModifyDefaultDepartment(t *testing.T) {
	ds := &fakeDS{rows: testRows()}
	pl, err := NewOnlineContextPlugin("essence", nil, ds)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pl.InitContext(newCtx(MODIFY_DEFAULT_DEPARTMENT_QUERY, map[string]any{
		"json": map[string]any{"data": map[string]any{"ck_dept": "d1"}},
	}))
	if err != error_gate.REQUIRED_AUTH {
		t.Fatalf("без сессии %v", err)
	}

	store := &memStore{users: map[string]map[string]any{
		"u1_core": {"ck_id": "u1"},
	}}
	ctx := newCtx(MODIFY_DEFAULT_DEPARTMENT_QUERY, map[string]any{
		"json": `{"data":{"ck_dept":"d1"}}`,
	})
	ctx.Session = &share.Session{Id: "u1", Provider: "core", Login: "ann", Data: map[string]any{}}
	ctx.SessionStore = store
	res, err := pl.InitContext(ctx)
	if err != nil || res == nil {
		t.Fatalf("dept res %v err %v", res, err)
	}
	if ctx.Session.Data["ck_dept"] != "d1" || ctx.Session.Data["cv_timezone"] != "+03:00" {
		t.Fatalf("session %#v", ctx.Session.Data)
	}
	user, ok := store.LoadUser("u1", "core")
	if !ok || user["ck_dept"] != "d1" {
		t.Fatalf("user %#v", user)
	}

	missing := newCtx(MODIFY_DEFAULT_DEPARTMENT_QUERY, map[string]any{
		"json": map[string]any{"data": map[string]any{"ck_dept": "d1"}},
	})
	missing.Session = &share.Session{Id: "nope", Provider: "core"}
	missing.SessionStore = store
	_, err = pl.InitContext(missing)
	if err != error_gate.REQUIRED_AUTH {
		t.Fatalf("нет пользователя %v", err)
	}
}

func TestPageAnonymousAction(t *testing.T) {
	ds := &fakeDS{one: map[string]map[string]any{
		"p1": {
			"ck_page":   "p1",
			"cn_action": "99999",
			"json":      map[string]any{"children": []any{}, "global_value": map[string]any{}, "route": map[string]any{}},
		},
	}}
	pl, err := NewOnlineContextPlugin("essence", nil, ds)
	if err != nil {
		t.Fatal(err)
	}
	res, err := pl.InitContext(newCtx(GET_PAGE_QUERY, pageJSON()))
	if err != nil || res == nil {
		t.Fatalf("anonymous res %v err %v", res, err)
	}
}

func TestPageLoadErrorIsNotAccessDenied(t *testing.T) {
	ds := &fakeDS{fail: true}
	pl, err := NewOnlineContextPlugin("essence", nil, ds)
	if err != nil {
		t.Fatal(err)
	}
	res, err := pl.InitContext(newCtx(GET_PAGE_2_QUERY, pageJSON()))
	if err != error_gate.PLUGIN_ERROR || res != nil {
		t.Fatalf("ошибка БД должна быть PLUGIN_ERROR, res %v err %v", res, err)
	}
}

func TestAccessDeniedHasCkId(t *testing.T) {
	if ASSESS_DENIED["ck_id"] != "" {
		t.Fatalf("accessDenied %#v", ASSESS_DENIED)
	}
	if _, ok := ASSESS_DENIED["cv_error"]; !ok {
		t.Fatalf("accessDenied %#v", ASSESS_DENIED)
	}
}

// TestPageSQLClosesJsonObject проверяет, что PAGE_SQL закрывает jsonb_build_object перед as json
func TestPageSQLClosesJsonObject(t *testing.T) {
	if !strings.Contains(FIND_PAGE_SQL, ")::jsonb)) as json") {
		t.Fatal("PAGE_SQL должен закрыть jsonb_build_object перед as json")
	}
}

var _ plugin.SessionStore = (*memStore)(nil)
