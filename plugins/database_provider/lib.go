package main

import (
	"context"
	"fmt"
	"share"
	"share/db"
	"share/plugin"
	"share/utils"
	"time"

	"go.uber.org/zap"
)

var Plugin = plugin.NewNullInitProviderPlugin("database", NewProviderPlugin)

type ProviderPlugin struct {
	plugin.ProviderPlugin
	name       string
	param      *share.Config
	dataSource db.DataSource
	timeout    *time.Duration
	core       bool
}

// InitContext implements plugin.ProviderPlugin.
func (p *ProviderPlugin) InitContext(context *plugin.Context) share.ProcessError {
	plugin.DebugRequest(context, p.Name(), "InitContext")
	conn, err := p.dataSource.GetConnection()
	if err != nil {
		return share.NewProcessError(500, err.Error())
	}
	context.Query.SetConnection(&conn)
	if p.core {
		if err := p.initTempTableSession(context, conn); err != nil {
			conn.Release()
			return err
		}
	}
	return nil
}

// ProcessSingle implements plugin.ProviderPlugin.
func (p *ProviderPlugin) ProcessSingle(ctx *plugin.Context) (res *share.Result, e share.ProcessError) {
	plugin.DebugRequest(ctx, p.Name(), "ProcessSingle")
	var (
		r          *db.ResultConnection
		err        error
		ctxtimeout context.Context
		cancel     context.CancelFunc
	)
	ctx.Logger.Log(share.TraceLevel, "Run ProcessSingle Query", zap.Any("query", ctx.Query))
	if p.timeout != nil {
		ctxtimeout, cancel = context.WithTimeout(context.Background(), *p.timeout)
	} else {
		ctxtimeout = context.Background()
		cancel = func() {}
	}
	if conn := ctx.Query.GetConnection(); conn != nil {
		r, err = (*conn).HandleResultWithQuery(ctxtimeout, ctx.Query, db.OptionHandler{IsStream: false})
	} else {
		r, err = p.dataSource.HandleResultWithQuery(ctxtimeout, ctx.Query, db.OptionHandler{IsStream: false})
	}

	if err != nil {
		defer cancel()
		return nil, share.NewProcessError(500, err.Error())
	}
	res = share.NewResult()
	go func() {
		defer cancel()
		for val := range r.Result {
			res.Result <- val
		}
		close(res.Result)
	}()
	res.Metadata = r.Metadata
	return res, nil
}

// ProcessStream implements plugin.ProviderPlugin.
func (p *ProviderPlugin) ProcessStream(context *plugin.Context) (res *share.Result, e share.ProcessError) {
	plugin.DebugRequest(context, p.Name(), "ProcessStream")
	var (
		r   *db.ResultConnection
		err error
	)
	context.Logger.Log(share.TraceLevel, "Run ProcessStream Query", zap.Any("query", context.Query))
	if conn := context.Query.GetConnection(); conn != nil {
		r, err = (*conn).HandleResultWithQuery(context.Ctx, context.Query, db.OptionHandler{IsStream: true})
	} else {
		r, err = p.dataSource.HandleResultWithQuery(context.Ctx, context.Query, db.OptionHandler{IsStream: true})
	}

	if err != nil {
		return nil, share.NewProcessError(500, err.Error())
	}
	res = share.NewResult()
	go func() {
		for val := range r.Result {
			res.Result <- val
		}
		close(res.Result)
	}()
	res.Metadata = r.Metadata
	return res, nil
}

var DEFAULT_TIMEOUT time.Duration = time.Minute * 30

func NewProviderPlugin(name string, param *share.Config) (plugin.ProviderPlugin, error) {
	var timeoutlink *time.Duration
	ds, ok := param.GetString("db.dataSource")
	if !ok {
		return nil, fmt.Errorf("Not found db.dataSource provider %s", name)
	}
	dataSource, err := db.GetDataSourceManager().GetDataSource(ds)
	if err != nil {
		return nil, err
	}
	timeout, ok := param.GetString("timeout")
	if ok {
		val := utils.ParseDuration(timeout, DEFAULT_TIMEOUT)
		timeoutlink = &val
	}
	core, _ := param.GetBool("core")
	pl := ProviderPlugin{
		ProviderPlugin: plugin.NewNullProviderPlugin(name, param),
		name:           name,
		param:          param,
		dataSource:     dataSource,
		timeout:        timeoutlink,
		core:           core,
	}
	return &pl, nil
}
