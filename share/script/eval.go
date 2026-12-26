package script

import (
	"context"
	"embed"

	quickjs "github.com/go-quickjs/go-quickjs"
	"github.com/go-quickjs/go-quickjs/stdlib"
)

//go:embed js/libs.js
var libs embed.FS

// Eval выполняет выражение QuickJS как `result = (src)`.
// globals становятся глобальными переменными. Неизвестный идентификатор — ошибка движка.
func Eval(ctx context.Context, src string, globals map[string]any) (any, error) {
	rt := quickjs.New()
	defer rt.Close()
	if err := loadLibs(ctx, rt); err != nil {
		return nil, err
	}
	for key, val := range globals {
		if err := rt.Set(key, val); err != nil {
			return nil, err
		}
	}
	v, err := rt.Eval(`
	(async () => {
		let result = (` + src + `);
		return await result;
        })()
	`)
	if err != nil {
		return nil, err
	}
	res, err := v.Await(ctx)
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

// loadLibs кладёт в глобалы QuickJS библиотеки парсера, которых нет в движке.
func loadLibs(ctx context.Context, rt *quickjs.Runtime) error {
	if err := stdlib.Install(rt, stdlib.Config{}); err != nil {
		return err
	}
	src, err := libs.ReadFile("js/libs.js")
	if err != nil {
		return err
	}
	if _, err := rt.Eval(string(src)); err != nil {
		return err
	}
	v, err := rt.Eval(`import("util").then(m => { util = m.default ?? m; })`)
	if err != nil {
		return err
	}
	_, err = v.Await(ctx)
	return err
}
