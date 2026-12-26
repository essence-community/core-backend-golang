package main

import (
	"fmt"
	"os"
	"share"
	"share/plugin"
	"share/script"
	"strings"
	"time"
)

var Plugin = plugin.NewNullInitProviderPlugin("grpc_transform_proxy", NewProviderPlugin)

type ProviderPlugin struct {
	plugin.ProviderPlugin
	host     string
	port     string
	cred     string
	key      string
	cert     string
	proto    string
	pkg      string
	services map[string][]string
	cache    bool
	timeout  time.Duration
	clients  map[string]struct{}
	builds   int
	loads    int
	invoke   func(target, method string, args any) (any, error)
}

func NewProviderPlugin(name string, param *share.Config) (plugin.ProviderPlugin, error) {
	host, _ := param.GetString("host")
	port, _ := param.GetString("port")
	cred, _ := param.GetString("typeCredentials")
	key, _ := param.GetString("privateKey")
	cert, _ := param.GetString("certChain")
	proto, _ := param.GetString("proto")
	cache := true
	if v, ok := param.GetBool("cacheClient"); ok {
		cache = v
	}
	seconds, ok := param.GetInt("timeout")
	if !ok || seconds == 0 {
		seconds = 660
	}
	p := &ProviderPlugin{
		ProviderPlugin: plugin.NewNullProviderPlugin(name, param),
		host:           host,
		port:           port,
		cred:           cred,
		key:            key,
		cert:           cert,
		proto:          proto,
		cache:          cache,
		timeout:        time.Duration(seconds) * time.Second,
		clients:        map[string]struct{}{},
	}
	p.invoke = func(target, method string, args any) (any, error) {
		return nil, fmt.Errorf("grpc %s/%s: no channel %s:%s", target, method, p.host, p.port)
	}
	return p, nil
}

func (p *ProviderPlugin) Init(reload bool) error {
	plugin.DebugInit(p.Name(), reload)
	if p.host == "" || p.port == "" {
		return fmt.Errorf("host and port are required")
	}
	if p.cred == "ssl" && (p.key == "" || p.cert == "") {
		return fmt.Errorf("privateKey is required")
	}
	text, err := loadProto(p.proto)
	if err != nil {
		return err
	}
	pkg, services, err := parseProto(text)
	if err != nil {
		return err
	}
	p.pkg = pkg
	p.services = services
	p.loads++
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
	body := strings.TrimSpace(ctx.Query.GetBody())
	if body == "" {
		return nil, share.NewProcessError(101, "empty query")
	}
	globals := map[string]any{}
	for k, v := range *ctx.Query.GetInput() {
		globals[k] = v
	}
	val, err := script.Eval(ctx.Ctx, body, globals)
	if err != nil {
		return nil, share.NewProcessError(101, err.Error())
	}
	cfg, _ := val.(map[string]any)
	pkg := strings.TrimSpace(fmt.Sprint(cfg["package"]))
	if pkg == "" || pkg == "<nil>" {
		pkg = p.pkg
	}
	service := strings.TrimSpace(fmt.Sprint(cfg["service"]))
	method := strings.TrimSpace(fmt.Sprint(cfg["method"]))
	rpcs, ok := p.services[service]
	if !ok || service == "" || service == "<nil>" || !has(rpcs, method) {
		return nil, share.NewProcessError(101, "method not found")
	}
	if expr, _ := cfg["checkServerIdentity"].(string); expr != "" {
		got, err := script.Eval(ctx.Ctx, expr, map[string]any{"hostname": p.host, "cert": cfg["cert"]})
		if err != nil {
			return nil, share.NewProcessError(101, err.Error())
		}
		if rejected(got) {
			return nil, share.NewProcessError(400, "certificate rejected")
		}
	}
	target := pkg + "." + service
	if p.cache {
		if _, exists := p.clients[target]; !exists {
			p.clients[target] = struct{}{}
			p.builds++
		}
	} else {
		p.builds++
	}
	args := cfg["args"]
	if file, ok := args.(map[string]any); ok {
		if path, _ := file["path"].(string); path != "" {
			raw, err := os.ReadFile(path)
			if err != nil {
				return nil, share.NewProcessError(101, err.Error())
			}
			file["content"] = raw
		}
	}
	out, err := p.invoke(target, method, args)
	if err != nil {
		return nil, share.NewProcessError(400, err.Error())
	}
	rows := rowsOf(out)
	globals["rows"] = rows
	if expr, _ := cfg["resultParse"].(string); expr != "" {
		next, err := script.Eval(ctx.Ctx, expr, globals)
		if err != nil {
			return nil, share.NewProcessError(400, err.Error())
		}
		rows = rowsOf(next)
	}
	return share.NewArrayResultWithData(rows), nil
}

func has(list []string, method string) bool {
	for _, name := range list {
		if name == method {
			return true
		}
	}
	return false
}

func rejected(v any) bool {
	switch t := v.(type) {
	case bool:
		return !t
	case string:
		return true
	default:
		return false
	}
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
