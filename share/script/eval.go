package script

import (
	quickjs "github.com/go-quickjs/go-quickjs"
)

// Eval выполняет выражение QuickJS как `result = (src)`.
// globals становятся глобальными переменными. Неизвестный идентификатор — ошибка движка.
func Eval(src string, globals map[string]any) (any, error) {
	rt := quickjs.New()
	defer rt.Close()
	for key, val := range globals {
		if err := rt.Set(key, val); err != nil {
			return nil, err
		}
	}
	if _, err := rt.Eval("result = (" + src + ")"); err != nil {
		return nil, err
	}
	res, err := rt.Get("result")
	if err != nil {
		return nil, err
	}
	if res.IsUndefined() || res.IsNull() {
		return nil, nil
	}
	var out any
	if err = res.Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}
