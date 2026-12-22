package pg

import (
	"context"
	"fmt"
	"os"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"strings"
	"testing"

	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	zap.ReplaceGlobals(zap.NewNop())
	os.Exit(m.Run())
}

type fakeDS struct {
	fail    bool
	arrays  int
	singles int
	rows    map[string][]map[string]any
	one     map[string]map[string]any
}

func (f *fakeDS) GetType() db.DBType                    { return db.PostgresType }
func (f *fakeDS) GetParam() *share.Config               { return nil }
func (f *fakeDS) GetSchema() *string                    { return nil }
func (f *fakeDS) GetConnection() (db.Connection, error) { return nil, fmt.Errorf("no conn") }
func (f *fakeDS) Ping() bool                            { return false }
func (f *fakeDS) HandleResultWithQuery(context.Context, db.Query, db.OptionHandler) (*db.ResultConnection, error) {
	return nil, fmt.Errorf("no stream")
}
func (f *fakeDS) HandleSingleWithQuery(_ context.Context, query db.Query, _ db.OptionHandler) (map[string]any, bool, error) {
	f.singles++
	if f.fail {
		return nil, false, fmt.Errorf("db down")
	}
	id, _ := (*query.GetInput())["id"].(string)
	if row, ok := f.one[id]; ok {
		return row, true, nil
	}
	return nil, false, nil
}
func (f *fakeDS) HandleArrayWithQuery(_ context.Context, query db.Query, _ db.OptionHandler) ([]map[string]any, error) {
	f.arrays++
	if f.fail {
		return nil, fmt.Errorf("db down")
	}
	return f.rows[snapKind(query.GetBody())], nil
}

func snapKind(body string) string {
	switch {
	case strings.Contains(body, "t_sys_setting"):
		return "settings"
	case strings.Contains(body, "t_message"):
		return "messages"
	case strings.Contains(body, "temp_tree_page"):
		return "pages"
	case strings.Contains(body, "'edit'"):
		return "modifyActs"
	case strings.Contains(body, "'view'"):
		return "queryActs"
	case strings.Contains(body, "join t_object"):
		return "modify"
	case strings.Contains(body, "t_query"):
		return "queries"
	default:
		return ""
	}
}

func testRows() map[string][]map[string]any {
	return map[string][]map[string]any{
		"queries": {{
			"ck_id":              "Q1",
			"ck_provider":        "db",
			"cc_query":           "select 1",
			"cr_access":          "free",
			"cr_type":            "sql",
			"cr_cache":           "all",
			"cv_cache_key_param": []any{"id"},
		}, {
			"ck_id":       "Q2",
			"ck_provider": "db",
			"cc_query":    "select 2",
			"cr_access":   "session",
			"cr_type":     "sql",
		}},
		"pages": {{
			"ck_page":   "p1",
			"cn_action": "1",
			"cv_name":   "page",
			"cv_url":    "/p",
			"json":      map[string]any{"children": []any{}, "global_value": map[string]any{}, "route": map[string]any{}},
		}},
		"modify": {{
			"ck_id":       "po1",
			"ck_provider": "db",
			"cc_query":    "select 3",
		}},
		"settings": {{}},
		"messages": {{}},
	}
}

func newCtx(name string, params map[string]any) *plugin.Context {
	ctx := plugin.NewContext()
	ctx.QueryName = name
	ctx.Params = params
	return &ctx
}

func TestCacheInitKeepsPreviousSnapshot(t *testing.T) {
	ds := &fakeDS{rows: testRows(), fail: true}
	pl, err := NewCacheContextPlugin("essence", nil, ds)
	if err != nil {
		t.Fatal(err)
	}
	if err := pl.Init(false); err == nil {
		t.Fatal("expected load error")
	}
	_, err = pl.InitContext(newCtx("Q1", nil))
	if err != error_gate.NOTFOUND_QUERY {
		t.Fatalf("got %v", err)
	}
	misses := ds.singles

	ds.fail = false
	if err := pl.Init(false); err != nil {
		t.Fatal(err)
	}
	ctx := newCtx("Q1", map[string]any{"id": "a"})
	res, err := pl.InitContext(ctx)
	if err != nil || res != nil || ctx.Query.GetBody() != "select 1" {
		t.Fatalf("body %q res %v err %v", ctx.Query.GetBody(), res, err)
	}

	ds.fail = true
	if err := pl.Init(true); err == nil {
		t.Fatal("expected reload error")
	}
	ctx = newCtx("Q1", map[string]any{"id": "a"})
	res, err = pl.InitContext(ctx)
	if err != nil || res != nil || ctx.Query.GetBody() != "select 1" {
		t.Fatalf("snapshot lost, body %q err %v", ctx.Query.GetBody(), err)
	}
	if ds.singles != misses {
		t.Fatalf("snapshot path hit the database %d -> %d", misses, ds.singles)
	}
}

func TestCacheMissUsesOnline(t *testing.T) {
	ds := &fakeDS{
		rows: testRows(),
		one: map[string]map[string]any{
			"MISS": {
				"ck_id":       "MISS",
				"ck_provider": "db",
				"cc_query":    "select miss",
				"cr_access":   "free",
				"cr_type":     "sql",
			},
		},
	}
	pl, err := NewCacheContextPlugin("essence", nil, ds)
	if err != nil {
		t.Fatal(err)
	}
	if err := pl.Init(false); err != nil {
		t.Fatal(err)
	}
	ctx := newCtx("MISS", nil)
	res, err := pl.InitContext(ctx)
	if err != nil || res != nil || ctx.Query.GetBody() != "select miss" {
		t.Fatalf("body %q res %v err %v", ctx.Query.GetBody(), res, err)
	}
	if ds.singles != 1 {
		t.Fatalf("online lookups %d", ds.singles)
	}
	again := newCtx("MISS", nil)
	res, err = pl.InitContext(again)
	if err != nil || res != nil || again.Query.GetBody() != "select miss" {
		t.Fatalf("cached body %q res %v err %v", again.Query.GetBody(), res, err)
	}
	if ds.singles != 1 {
		t.Fatalf("second lookup hit the database %d", ds.singles)
	}
}

func TestCacheAccess(t *testing.T) {
	ds := &fakeDS{rows: testRows()}
	pl, err := NewCacheContextPlugin("essence", nil, ds)
	if err != nil {
		t.Fatal(err)
	}
	if err := pl.Init(false); err != nil {
		t.Fatal(err)
	}
	ctx := newCtx("Q1", nil)
	res, err := pl.InitContext(ctx)
	if err != nil || res != nil || ctx.Query.GetBody() != "select 1" || ctx.Query.IsNeedSession() {
		t.Fatalf("free: body %q need %v err %v res %v", ctx.Query.GetBody(), ctx.Query.IsNeedSession(), err, res)
	}
	ctx = newCtx("Q2", nil)
	res, err = pl.InitContext(ctx)
	if err != error_gate.REQUIRED_AUTH || res != nil || ctx.Query.GetBody() != "" {
		t.Fatalf("auth: body %q res %v err %v", ctx.Query.GetBody(), res, err)
	}

	ctx = newCtx(GET_PAGE_QUERY, map[string]any{"json": map[string]any{"filter": map[string]any{"ck_page": "p1"}}})
	ctx.Session = &share.Session{Action: []string{"1"}}
	res, err = pl.InitContext(ctx)
	if err != nil || res == nil {
		t.Fatalf("page res %v err %v", res, err)
	}
	if ds.singles != 0 {
		t.Fatalf("page hit the database %d", ds.singles)
	}
}

func TestCacheResultRoundTrip(t *testing.T) {
	ds := &fakeDS{rows: testRows()}
	pl, err := NewCacheContextPlugin("essence", nil, ds)
	if err != nil {
		t.Fatal(err)
	}
	if err := pl.Init(false); err != nil {
		t.Fatal(err)
	}
	params := map[string]any{"id": "a"}
	ctx := newCtx("Q1", params)
	if _, err := pl.InitContext(ctx); err != nil {
		t.Fatal(err)
	}
	out := share.NewArrayResultWithData([]any{map[string]any{"n": 1}})
	out.Metadata = map[string]any{
		"cache":     ctx.ResponseMetadata["cache"],
		"cache_key": ctx.ResponseMetadata["cache_key"],
	}
	stored, err := pl.HandleResult(out)
	if err != nil || stored == nil {
		t.Fatal(err)
	}
	arrays := ds.arrays
	again := newCtx("Q1", params)
	res, err := pl.InitContext(again)
	if err != nil || res == nil {
		t.Fatal(err)
	}
	got := readRows(t, res)
	if len(got) != 1 || got[0].(map[string]any)["n"] != 1 {
		t.Fatalf("rows %#v", got)
	}
	if ds.arrays != arrays || ds.singles != 0 {
		t.Fatalf("lookup queried db arrays %d->%d singles %d", arrays, ds.arrays, ds.singles)
	}

	other := newCtx("Q1", map[string]any{"id": "b"})
	res, err = pl.InitContext(other)
	if err != nil || res != nil || other.Query.GetBody() != "select 1" {
		t.Fatalf("other key substituted cache: res %v body %q err %v", res, other.Query.GetBody(), err)
	}

	ds.fail = false
	if err := pl.Init(true); err != nil {
		t.Fatal(err)
	}
	res, err = pl.InitContext(newCtx("Q1", params))
	if err != nil || res != nil {
		t.Fatalf("reload kept rows res %v err %v", res, err)
	}
}

func TestCacheReloadRereadsSnapshot(t *testing.T) {
	ds := &fakeDS{rows: testRows()}
	pl, err := NewCacheContextPlugin("essence", nil, ds)
	if err != nil {
		t.Fatal(err)
	}
	if err := pl.Init(false); err != nil {
		t.Fatal(err)
	}
	params := map[string]any{"id": "a"}
	ctx := newCtx("Q1", params)
	if _, err := pl.InitContext(ctx); err != nil {
		t.Fatal(err)
	}
	out := share.NewArrayResultWithData([]any{map[string]any{"n": 1}})
	out.Metadata = map[string]any{
		"cache":     ctx.ResponseMetadata["cache"],
		"cache_key": ctx.ResponseMetadata["cache_key"],
	}
	if _, err := pl.HandleResult(out); err != nil {
		t.Fatal(err)
	}

	rows := testRows()
	rows["queries"][0]["cc_query"] = "select 9"
	ds.rows = rows
	if err := pl.Init(true); err != nil {
		t.Fatal(err)
	}
	again := newCtx("Q1", params)
	res, err := pl.InitContext(again)
	if err != nil || res != nil || again.Query.GetBody() != "select 9" {
		t.Fatalf("reload body %q res %v err %v", again.Query.GetBody(), res, err)
	}
}

func readRows(t *testing.T, res *share.Result) []any {
	t.Helper()
	var rows []any
	for v := range res.Result {
		rows = append(rows, v)
	}
	return rows
}
