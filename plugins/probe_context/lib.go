package main

import (
	"net/textproto"
	"share"
	"share/db"
	"share/plugin"
)

var Plugin = plugin.NewNullInitContextPlugin("probe", NewContextPlugin)

type ContextPlugin struct {
	plugin.ContextPlugin
	name                string
	param               *share.Config
	readinessDataSource []string
	livenessDataSource  []string
	startupDataSource   []string
}

// InitContext implements plugin.ContextPlugin.
func (c *ContextPlugin) InitContext(context *plugin.Context) (res *share.Result, err share.ProcessError) {
	plugin.DebugRequest(context, c.Name(), "InitContext")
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
	res = share.NewSingleResultWithCodeAndData(share.Break, resultString)
	return
}

func NewContextPlugin(name string, param *share.Config) (plugin.ContextPlugin, error) {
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
		ContextPlugin:       plugin.NewNullContextPlugin(name, param),
		name:                name,
		param:               param,
		readinessDataSource: readinessDataSource,
		livenessDataSource:  livenessDataSource,
		startupDataSource:   startupDataSource,
	}
	return &contextPlugin, nil
}
