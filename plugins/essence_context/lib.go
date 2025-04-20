package main

import (
	"fmt"
	"share"
	"share/db"
	"share/plugin"
)

type IPlugin struct{}

var Plugin = NewPluginInit()

// InitAuthProviderPlugin implements plugin.PluginInit.
func (p IPlugin) InitAuthProviderPlugin(name string, param share.Config) (plugin.AuthProviderPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// InitContextPlugin implements plugin.PluginInit.
func (p IPlugin) InitContextPlugin(name string, param share.Config) (plugin.ContextPlugin, error) {
	return NewContextPlugin(name, param)
}

// InitDataPlugin implements plugin.PluginInit.
func (p IPlugin) InitDataPlugin(name string, param share.Config) (plugin.DataPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// InitProviderPlugin implements plugin.PluginInit.
func (p IPlugin) InitProviderPlugin(name string, param share.Config) (plugin.ProviderPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// Name implements plugin.PluginInit.
func (p IPlugin) Name() string {
	return "essence"
}

// PluginType implements plugin.PluginInit.
func (p IPlugin) PluginType() plugin.PluginType {
	return plugin.ContextPluginType
}

func NewPluginInit() plugin.PluginInit {
	return IPlugin{}
}

type ContextPlugin struct {
	name       string
	param      share.Config
	dataSource db.DataSource
}

// Destroy implements plugin.ContextPlugin.
func (c *ContextPlugin) Destroy() error {
	return nil
}

// HandleResult implements plugin.ContextPlugin.
func (c *ContextPlugin) HandleResult(res *share.Result) (*share.Result, share.ProcessError) {
	return nil, nil
}

// Init implements plugin.ContextPlugin.
func (c *ContextPlugin) Init(reload bool) error {
	return nil
}

// InitContext implements plugin.ContextPlugin.
func (c *ContextPlugin) InitContext(context *plugin.Context) (*share.Result, share.ProcessError) {
	res := share.NewResultWithCode(share.Break)

	go func() {
		res.Result <- ""
		close(res.Result)
	}()

	return &res, nil
}

// Name implements plugin.ContextPlugin.
func (c *ContextPlugin) Name() string {
	return c.name
}

func NewContextPlugin(name string, param share.Config) (plugin.ContextPlugin, error) {
	ds, ok := param.GetString("db.dataSource")
	if !ok {
		return nil, fmt.Errorf("Not found db.dataSource provider %s", name)
	}
	dataSource, err := db.GetDataSourceManager().GetDataSource(ds)
	if err != nil {
		return nil, err
	}
	contextPlugin := ContextPlugin{
		name:       name,
		param:      param,
		dataSource: dataSource,
	}
	return &contextPlugin, nil
}
