package script

import "testing"

func TestEval(t *testing.T) {
	got, err := Eval(`({command: "GET", args: [jt_in_param]})`, map[string]any{"jt_in_param": "k"})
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
	if _, err = Eval("{{{", nil); err == nil {
		t.Fatal("expected syntax error")
	}
}
