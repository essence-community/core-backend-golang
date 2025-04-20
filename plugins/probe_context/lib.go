package main

import (
	"fmt"
	"net/textproto"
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
	return "probe"
}

// PluginType implements plugin.PluginInit.
func (p IPlugin) PluginType() plugin.PluginType {
	return plugin.ContextPluginType
}

func NewPluginInit() plugin.PluginInit {
	return IPlugin{}
}

type ContextPlugin struct {
	name                string
	param               share.Config
	readinessDataSource []string
	livenessDataSource  []string
	startupDataSource   []string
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
	textproto.MIMEHeader(context.ResponseHeaders).Set(share.HEADER_NAME_CONTENT_TYPE, "text/plain")
	resultString := ""
	if path, ok := context.Params["path"]; ok {
		switch path {
		case "readiness":
			isSuccess := true
			for _, nameDs := range c.readinessDataSource {
				if ds, err := db.GetDataSourceManager().GetDataSource(nameDs); err != nil || !ds.Ping() {
					isSuccess = false
				}
			}
			if isSuccess {
				resultString = "ready"
			} else {
				context.ResponseCode = 500
				resultString = "not ready"
			}
		case "liveness":
			isSuccess := true
			for _, nameDs := range c.livenessDataSource {
				if ds, err := db.GetDataSourceManager().GetDataSource(nameDs); err != nil || !ds.Ping() {
					isSuccess = false
				}
			}
			if isSuccess {
				resultString = "alive"
			} else {
				context.ResponseCode = 500
				resultString = "down"
			}
		case "startup":
			isSuccess := true
			for _, nameDs := range c.startupDataSource {
				if ds, err := db.GetDataSourceManager().GetDataSource(nameDs); err != nil || !ds.Ping() {
					isSuccess = false
				}
			}
			if isSuccess {
				resultString = "started"
			} else {
				context.ResponseCode = 500
				resultString = "not start"
			}
		default:
			context.ResponseCode = 404
			resultString = "Not found probe"
		}
	} else {
		context.ResponseCode = 500
		resultString = "unimplemented"
	}
	go func() {
		res.Result <- resultString
		close(res.Result)
	}()

	return &res, nil
}

// Name implements plugin.ContextPlugin.
func (c *ContextPlugin) Name() string {
	return c.name
}

func NewContextPlugin(name string, param share.Config) (plugin.ContextPlugin, error) {
	readinessDataSource := make([]string, 0)
	livenessDataSource := make([]string, 0)
	startupDataSource := make([]string, 0)

	if val, ok := param.GetStringArray("readinessDataSource"); ok {
		readinessDataSource = val
	}
	if val, ok := param.GetStringArray("livenessDataSource"); ok {
		livenessDataSource = val
	}
	if val, ok := param.GetStringArray("startupDataSource"); ok {
		startupDataSource = val
	}
	contextPlugin := ContextPlugin{
		name:                name,
		param:               param,
		readinessDataSource: readinessDataSource,
		livenessDataSource:  livenessDataSource,
		startupDataSource:   startupDataSource,
	}
	return &contextPlugin, nil
}
