package script

import (
	"encoding/json"
	"fmt"

	quickjs "github.com/buke/quickjs-go"
)

// Eval выполняет выражение QuickJS как `result = (src)`.
// globals становятся глобальными переменными. Неизвестный идентификатор — ошибка движка.
func Eval(src string, globals map[string]any) (any, error) {
	rt := quickjs.NewRuntime()
	defer rt.Close()
	ctx := rt.NewContext()
	defer ctx.Close()
	for key, val := range globals {
		raw, err := json.Marshal(val)
		if err != nil {
			return nil, err
		}
		js, err := ctx.Eval("(" + string(raw) + ")")
		if err != nil {
			return nil, err
		}
		ctx.Globals().Set(key, js)
	}
	res, err := ctx.Eval("result = (" + src + ")")
	if err != nil {
		return nil, err
	}
	text := res.JSONStringify()
	res.Free()
	if text == "" || text == "undefined" {
		return nil, nil
	}
	var out any
	if err = json.Unmarshal([]byte(text), &out); err != nil {
		return nil, fmt.Errorf("script result: %w", err)
	}
	return out, nil
}
