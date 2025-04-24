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
func (p IPlugin) InitAuthProviderPlugin(name string, param *share.Config) (plugin.AuthProviderPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// InitContextPlugin implements plugin.PluginInit.
func (p IPlugin) InitContextPlugin(name string, param *share.Config) (plugin.ContextPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// InitDataPlugin implements plugin.PluginInit.
func (p IPlugin) InitDataPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// InitProviderPlugin implements plugin.PluginInit.
func (p IPlugin) InitProviderPlugin(name string, param *share.Config) (plugin.ProviderPlugin, error) {
	return NewProviderPlugin(name, param)
}

// Name implements plugin.PluginInit.
func (p IPlugin) Name() string {
	return "database"
}

// PluginType implements plugin.PluginInit.
func (p IPlugin) PluginType() plugin.PluginType {
	return plugin.ProviderPluginType
}

func NewPluginInit() plugin.PluginInit {
	return IPlugin{}
}

type ProviderPlugin struct {
	name       string
	param      *share.Config
	dataSource db.DataSource
}

// Destroy implements plugin.ProviderPlugin.
func (p *ProviderPlugin) Destroy() error {
	return nil
}

// Init implements plugin.ProviderPlugin.
func (p *ProviderPlugin) Init(reload bool) error {
	return nil
}

// InitContext implements plugin.ProviderPlugin.
func (p *ProviderPlugin) InitContext(context *plugin.Context) share.ProcessError {
	conn, err := p.dataSource.GetConnection()
	if err != nil {
		return share.NewProcessError(500, err.Error())
	}
	context.Query.SetConnection(&conn)
	return nil
}

// Name implements plugin.ProviderPlugin.
func (p *ProviderPlugin) Name() string {
	return p.name
}

// ProcessSingle implements plugin.ProviderPlugin.
func (p *ProviderPlugin) ProcessSingle(context *plugin.Context) (*share.Result, share.ProcessError) {
	res := share.NewResult()
	var (
		r   *db.ResultConnection
		err error
	)
	context.Logger.Trace().Msgf("Run ProcessSingle Query %v", context.Query)
	if conn := context.Query.GetConnection(); conn != nil {
		r, err = (*conn).HandleResultWithQuery(context.Ctx, context.Query, db.OptionHandler{IsStream: false})
	} else {
		r, err = p.dataSource.HandleResultWithQuery(context.Ctx, context.Query, db.OptionHandler{IsStream: false})
	}

	if err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	go func() {
		for val := range r.Result {
			res.Result <- val
		}
		close(res.Result)
	}()
	res.Metadata = r.Metadata
	return &res, nil
}

// ProcessStream implements plugin.ProviderPlugin.
func (p *ProviderPlugin) ProcessStream(context *plugin.Context) (*share.Result, share.ProcessError) {
	res := share.NewResult()
	var (
		r   *db.ResultConnection
		err error
	)
	context.Logger.Trace().Msgf("Run ProcessStream Query %v", context.Query)
	if conn := context.Query.GetConnection(); conn != nil {
		r, err = (*conn).HandleResultWithQuery(context.Ctx, context.Query, db.OptionHandler{IsStream: true})
	} else {
		r, err = p.dataSource.HandleResultWithQuery(context.Ctx, context.Query, db.OptionHandler{IsStream: true})
	}

	if err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	go func() {
		for val := range r.Result {
			res.Result <- val
		}
		close(res.Result)
	}()
	res.Metadata = r.Metadata
	return &res, nil
}

func NewProviderPlugin(name string, param *share.Config) (plugin.ProviderPlugin, error) {
	ds, ok := param.GetString("db.dataSource")
	if !ok {
		return nil, fmt.Errorf("Not found db.dataSource provider %s", name)
	}
	dataSource, err := db.GetDataSourceManager().GetDataSource(ds)
	if err != nil {
		return nil, err
	}
	pl := ProviderPlugin{
		name:       name,
		param:      param,
		dataSource: dataSource,
	}
	return &pl, nil
}
