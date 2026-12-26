package script

import (
	"context"
	"testing"
)

func TestEval(t *testing.T) {
	got, err := Eval(context.Background(), `({command: "GET", args: [jt_in_param]})`, map[string]any{"jt_in_param": "k"})
	if err != nil {
		t.Fatal(err)
	}
	obj, _ := got.(map[string]any)
	if obj["command"] != "GET" {
		t.Fatalf("%#v", got)
	}
	args, _ := obj["args"].([]any)
	if len(args) != 1 || args[0] != "k" {
		t.Fatalf("%#v", got)
	}
	if _, err = Eval(context.Background(), "{{{", nil); err == nil {
		t.Fatal("expected syntax error")
	}
	got, err = Eval(context.Background(), `add(2, 3)`, map[string]any{
		"add": func(a, b int) int { return a + b },
	})
	if err != nil || got != float64(5) {
		t.Fatalf("func %#v %v", got, err)
	}
	got, err = Eval(context.Background(), `({sum: lodash.add(2, 3), day: moment("2020-01-02").format("YYYY")})`, nil)
	obj, _ = got.(map[string]any)
	if err != nil || obj["sum"] != float64(5) || obj["day"] != "2020" {
		t.Fatalf("libs %#v %v", got, err)
	}
	got, err = Eval(context.Background(), `({q: QS.parse("a=1").a, y: YAML.load("a: 1").a, empty: isEmpty([]), buf: Buffer.from("ab").toString(), id: UUID.v4().length, fmt: util.format("%s", "x")})`, nil)
	obj, _ = got.(map[string]any)
	if err != nil || obj["q"] != "1" || obj["y"] != float64(1) || obj["empty"] != true || obj["buf"] != "ab" || obj["id"] != float64(36) || obj["fmt"] != "x" {
		t.Fatalf("utils %#v %v", got, err)
	}
}
