package main

import (
	"share"
	"share/error_gate"
	"share/plugin"
	"strings"
)

var Plugin = plugin.NewNullInitProviderPlugin("admin_gate", NewProviderPlugin)

const passwordMask = "5e884898da28047151d0e56f8dc6292773603d0d6aabbdd62a11ef721d1542d8"

type ProviderPlugin struct {
	plugin.ProviderPlugin
}

func NewProviderPlugin(name string, param *share.Config) (plugin.ProviderPlugin, error) {
	return &ProviderPlugin{
		ProviderPlugin: plugin.NewNullProviderPlugin(name, param),
	}, nil
}

func (p *ProviderPlugin) InitContext(ctx *plugin.Context) share.ProcessError {
	plugin.DebugRequest(ctx, p.Name(), "InitContext")
	name := queryName(ctx)
	if name == "modify" || knownQuery(name) {
		return nil
	}
	return error_gate.NOTFOUND_QUERY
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
	name := queryName(ctx)
	if name == "modify" {
		return modify(ctx)
	}
	rows, err := handle(ctx, name)
	if err != nil {
		return nil, err
	}
	out := make([]any, len(rows))
	for i, row := range rows {
		out[i] = row
	}
	return share.NewArrayResultWithData(out), nil
}

func queryName(ctx *plugin.Context) string {
	if ctx == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(ctx.QueryName))
}

func knownQuery(name string) bool {
	switch name {
	case "gtgetboolean",
		"gtgetusers", "gtgetsessions", "gtgetservers",
		"gtgetconfproviders", "gtgetinitedproviders",
		"gtgetevent", "gtgetconfigs", "gtgetconfplugins", "gtgetconfquery", "gtgetschedulers",
		"gtgetpluginsclass", "gtgetprovidersclass", "gtgetconfigclass", "gtgetschedulerclass", "gtgeteventclass",
		"gtgetprovidersetting", "gtgetcontextsetting", "gtgetpluginsetting", "gtgetschedulersetting", "gtgeteventsetting",
		"gtresetprovider", "gtresetallprovider", "gtresetconfig", "gtresetallconfig", "gtresetdefaultconfig",
		"gtrestartgate", "gtrestartfullgate", "gtreloadpluginsclass", "gtreloadprovidersclass", "gtreloadconfigclass",
		"gtresetscheduler", "gtresetallscheduler":
		return true
	default:
		return false
	}
}

func handle(ctx *plugin.Context, name string) ([]map[string]any, share.ProcessError) {
	switch name {
	case "gtgetboolean":
		return []map[string]any{{"ck_id": true}, {"ck_id": false}}, nil
	case "gtgetconfquery":
		return []map[string]any{}, nil
	case "gtgetusers":
		return sortFilter(ctx, listUsers(ctx)), nil
	case "gtgetsessions":
		rows := sortFilter(ctx, share.ContextSessions())
		if len(rows) > 20 {
			rows = rows[:20]
		}
		return rows, nil
	case "gtgetservers":
		return sortFilter(ctx, listServers()), nil
	case "gtgetconfproviders":
		return sortFilter(ctx, listConfig("plugin.provider", "provider")), nil
	case "gtgetconfigs":
		return sortFilter(ctx, listConfig("plugin.context", "context")), nil
	case "gtgetconfplugins":
		return sortFilter(ctx, listConfig("plugin.data", "data")), nil
	case "gtgetevent":
		return sortFilter(ctx, listConfig("plugin.event", "event")), nil
	case "gtgetschedulers":
		return sortFilter(ctx, listConfig("plugin.scheduler", "scheduler")), nil
	case "gtgetinitedproviders":
		rows := []map[string]any{{"ck_id": "all"}}
		for _, row := range listConfig("plugin.provider", "provider") {
			rows = append(rows, map[string]any{"ck_id": row["ck_id"]})
		}
		return sortFilter(ctx, rows), nil
	case "gtgetpluginsclass":
		return sortFilter(ctx, classRows("data")), nil
	case "gtgetprovidersclass":
		return sortFilter(ctx, classRows("provider")), nil
	case "gtgetconfigclass":
		return sortFilter(ctx, classRows("context")), nil
	case "gtgetschedulerclass":
		return sortFilter(ctx, classRows("scheduler")), nil
	case "gtgeteventclass":
		return sortFilter(ctx, classRows("event")), nil
	case "gtgetprovidersetting":
		return loadSetting(ctx, "provider", "plugin.provider")
	case "gtgetcontextsetting":
		return loadSetting(ctx, "context", "plugin.context")
	case "gtgetpluginsetting":
		return loadSetting(ctx, "data", "plugin.data")
	case "gtgetschedulersetting":
		return loadSetting(ctx, "scheduler", "plugin.scheduler")
	case "gtgeteventsetting":
		return loadSetting(ctx, "event", "plugin.event")
	case "gtresetprovider", "gtresetallprovider", "gtresetconfig", "gtresetallconfig", "gtresetdefaultconfig":
		return reset(ctx, name)
	case "gtrestartgate", "gtrestartfullgate", "gtreloadpluginsclass", "gtreloadprovidersclass", "gtreloadconfigclass", "gtresetscheduler", "gtresetallscheduler":
		return nil, error_gate.NOT_IMPLEMENTED
	default:
		return nil, error_gate.NOTFOUND_QUERY
	}
}
