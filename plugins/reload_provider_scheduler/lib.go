package main

import (
	"share"
	"share/plugin"
)

var Plugin = plugin.NewNullInitSchedulerPlugin("reload_provider", NewSchedulerPlugin)

type SchedulerPlugin struct {
	plugin.NullSchedulerPlugin
	name     string
	param    *share.Config
	provider string
	context  string
}

func NewSchedulerPlugin(name string, param *share.Config) (plugin.SchedulerPlugin, error) {
	p := &SchedulerPlugin{name: name, param: param}
	if param != nil {
		p.provider, _ = param.GetString("providerName")
		p.context, _ = param.GetString("contextName")
	}
	return p, nil
}

func (p *SchedulerPlugin) Name() string { return p.name }

func (p *SchedulerPlugin) Init(reload bool) error {
	plugin.DebugInit(p.Name(), reload)
	return nil
}

func (p *SchedulerPlugin) Execute() {
	plugin.DebugPlugin(p.Name(), "Execute")
	_ = share.DropProvider(p.context, p.provider)
}

func (p *SchedulerPlugin) Destroy() error { return nil }
