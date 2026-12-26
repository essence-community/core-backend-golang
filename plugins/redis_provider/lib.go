package main

import (
	"context"
	"encoding/json"
	"fmt"
	"share"
	"share/plugin"
	"share/script"
	"strings"

	"github.com/redis/go-redis/v9"
)

var Plugin = plugin.NewNullInitProviderPlugin("redis", NewProviderPlugin)

type ProviderPlugin struct {
	plugin.ProviderPlugin
	url   string
	user  string
	pass  string
	extra map[string]any
	rdb   *redis.Client
	do    func(cmd string, args []any) (any, error)
}

func NewProviderPlugin(name string, param *share.Config) (plugin.ProviderPlugin, error) {
	rawURL, _ := param.GetString("url")
	user, _ := param.GetString("username")
	pass, _ := param.GetString("password")
	extra := map[string]any{}
	if text, ok := param.GetString("extra"); ok && text != "" {
		_ = json.Unmarshal([]byte(text), &extra)
	}
	p := &ProviderPlugin{
		ProviderPlugin: plugin.NewNullProviderPlugin(name, param),
		url:            rawURL,
		user:           user,
		pass:           pass,
		extra:          extra,
	}
	p.do = p.exec
	return p, nil
}

func (p *ProviderPlugin) Init(reload bool) error {
	plugin.DebugInit(p.Name(), reload)
	if p.url == "" {
		return nil
	}
	opt, err := redis.ParseURL(p.url)
	if err != nil {
		opt = &redis.Options{Addr: p.url}
	}
	if p.user != "" {
		opt.Username = p.user
	}
	if p.pass != "" {
		opt.Password = p.pass
	}
	if db, ok := p.extra["db"].(float64); ok {
		opt.DB = int(db)
	}
	p.rdb = redis.NewClient(opt)
	return nil
}

func (p *ProviderPlugin) ProcessSingle(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessSingle")
	return p.run(ctx)
}

func (p *ProviderPlugin) ProcessStream(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessStream")
	return p.run(ctx)
}

func (p *ProviderPlugin) run(ctx *plugin.Context) (*share.Result, share.ProcessError) {
	globals := map[string]any{}
	for k, v := range *ctx.Query.GetInput() {
		globals[k] = v
	}
	val, err := script.Eval(ctx.Ctx, ctx.Query.GetBody(), globals)
	if err != nil {
		return nil, share.NewProcessError(400, err.Error())
	}
	obj, _ := val.(map[string]any)
	cmd := strings.ToUpper(strings.TrimSpace(fmt.Sprint(obj["command"])))
	if cmd == "" || cmd == "<nil>" {
		return nil, share.NewProcessError(400, "unknown command")
	}
	res, err := p.do(cmd, anySlice(obj["args"]))
	if err != nil {
		return nil, share.NewProcessError(400, err.Error())
	}
	if path, _ := obj["resultPath"].(string); path != "" {
		res = walk(res, path)
	}
	rows := rowsOf(res)
	globals["rows"] = rows
	if expr, _ := obj["resultParse"].(string); expr != "" {
		parsed, err := script.Eval(ctx.Ctx, expr, globals)
		if err != nil {
			return nil, share.NewProcessError(400, err.Error())
		}
		rows = rowsOf(parsed)
	}
	if expr, _ := obj["resultRowParse"].(string); expr != "" {
		next := make([]any, 0, len(rows))
		for _, row := range rows {
			globals["row"] = row
			parsed, err := script.Eval(ctx.Ctx, expr, globals)
			if err != nil {
				return nil, share.NewProcessError(400, err.Error())
			}
			next = append(next, parsed)
		}
		rows = next
	}
	return share.NewArrayResultWithData(rows), nil
}

func (p *ProviderPlugin) exec(cmd string, args []any) (any, error) {
	if p.rdb == nil {
		return nil, fmt.Errorf("redis connection")
	}
	flat := make([]any, 0, len(args)+1)
	flat = append(flat, cmd)
	flat = append(flat, args...)
	return p.rdb.Do(context.Background(), flat...).Result()
}

func rowsOf(v any) []any {
	if arr, ok := v.([]any); ok {
		return arr
	}
	if v == nil {
		return nil
	}
	return []any{v}
}

func anySlice(v any) []any {
	arr, _ := v.([]any)
	return arr
}

func walk(v any, path string) any {
	cur := v
	for _, part := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return cur
}
