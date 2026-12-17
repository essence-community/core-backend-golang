package main

import (
	"os"
	"share"
	"share/plugin"
	"strings"
	"testing"

	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	zap.ReplaceGlobals(zap.NewNop())
	os.Exit(m.Run())
}

func TestPaginationSQL(t *testing.T) {
	pl, err := NewPlugin("pq_default_pagination", share.NewConfig())
	if err != nil {
		t.Fatal(err)
	}
	ctx := plugin.NewContext()
	ctx.Action = plugin.StreamAction
	ctx.Query.SetBody("select 1")
	if err = pl.AfterInitQueryPerform(&ctx); err != nil {
		t.Fatal(err)
	}
	body := ctx.Query.GetBody()
	for _, part := range []string{
		"count(1) over() as jn_total_cnt",
		"select 1",
		") t\n",
		" where &FILTER\n",
		" order by &SORT\n",
		"offset &OFFSET rows\n",
		" fetch first &FETCH rows only\n",
	} {
		if !strings.Contains(body, part) {
			t.Fatalf("missing %q in %s", part, body)
		}
	}
}

func TestPaginationEmpty(t *testing.T) {
	pl, _ := NewPlugin("pq_default_pagination", share.NewConfig())
	ctx := plugin.NewContext()
	ctx.Action = plugin.StreamAction
	ctx.Query.SetBody("")
	if err := pl.AfterInitQueryPerform(&ctx); err != nil {
		t.Fatal(err)
	}
	if ctx.Query.GetBody() != "" {
		t.Fatalf("body %q", ctx.Query.GetBody())
	}
}

func TestPaginationNotSQL(t *testing.T) {
	pl, _ := NewPlugin("pq_default_pagination", share.NewConfig())
	ctx := plugin.NewContext()
	ctx.Action = plugin.SingleAction
	ctx.Query.SetBody("select 1")
	if err := pl.AfterInitQueryPerform(&ctx); err != nil {
		t.Fatal(err)
	}
	if ctx.Query.GetBody() != "select 1" {
		t.Fatalf("body %q", ctx.Query.GetBody())
	}
}
