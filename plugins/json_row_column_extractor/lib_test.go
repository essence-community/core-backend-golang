package main

import (
	"os"
	"reflect"
	"share"
	"share/plugin"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	zap.ReplaceGlobals(zap.NewNop())
	os.Exit(m.Run())
}

func pluginWith(t *testing.T, columns string, single bool) plugin.DataPlugin {
	t.Helper()
	cfg := share.NewConfig()
	if columns != "" {
		cfg.Set("columns", columns)
	}
	cfg.Set("extractSingleColumn", single)
	pl, err := NewPlugin("json_row_column_extractor", cfg)
	if err != nil {
		t.Fatal(err)
	}
	return pl
}

func run(t *testing.T, pl plugin.DataPlugin, code share.ResultType, rows ...map[string]any) []map[string]any {
	t.Helper()
	ctx := plugin.NewContext()
	in := share.NewResultWithCode(code)
	go func() {
		for _, row := range rows {
			in.Result <- row
		}
		close(in.Result)
	}()
	out, err := pl.AfterQueryExecutePerform(&ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if out == nil {
		t.Fatal("nil result")
	}
	var got []map[string]any
	for item := range out.Result {
		row, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("row %#v", item)
		}
		got = append(got, row)
	}
	return got
}

func TestExtractObject(t *testing.T) {
	pl := pluginWith(t, " payload , other", false)
	got := run(t, pl, share.Error, map[string]any{"payload": `{"a":1}`, "id": "x"})
	want := []map[string]any{{"a": float64(1), "id": "x"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v", got)
	}
}

func TestExtractArray(t *testing.T) {
	pl := pluginWith(t, "payload", false)
	got := run(t, pl, share.Success, map[string]any{
		"id":      7,
		"payload": `[{"a":1},{"a":2}]`,
	})
	want := []map[string]any{
		{"id": 7, "a": float64(1)},
		{"id": 7, "a": float64(2)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v", got)
	}
}

func TestExtractBadJSON(t *testing.T) {
	pl := pluginWith(t, "payload", false)
	row := map[string]any{"payload": "not-json", "id": 1}
	got := run(t, pl, share.Success, row)
	if !reflect.DeepEqual(got, []map[string]any{row}) {
		t.Fatalf("got %#v", got)
	}
}

func TestExtractSingleColumn(t *testing.T) {
	pl := pluginWith(t, "", true)
	got := run(t, pl, share.Success, map[string]any{"only": `{"a":1}`})
	want := []map[string]any{{"a": float64(1)}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v", got)
	}
}

func TestExtractSingleOff(t *testing.T) {
	pl := pluginWith(t, "", false)
	row := map[string]any{"only": `{"a":1}`}
	got := run(t, pl, share.Success, row)
	if !reflect.DeepEqual(got, []map[string]any{row}) {
		t.Fatalf("got %#v", got)
	}
}

func TestBreakDoesNotRead(t *testing.T) {
	pl := pluginWith(t, "payload", false)
	ctx := plugin.NewContext()
	in := share.NewResultWithCode(share.Break)
	in.Result = make(chan any)
	out, err := pl.AfterQueryExecutePerform(&ctx, in)
	if err != nil || out != nil {
		t.Fatalf("out %v err %v", out, err)
	}
	select {
	case in.Result <- map[string]any{"payload": `{"a":1}`}:
		t.Fatal("channel was read")
	case <-time.After(50 * time.Millisecond):
	}
}
