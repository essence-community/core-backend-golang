package main

import (
	"share"
	"share/plugin"
	"strings"

	"go.uber.org/zap"
)

var Plugin = plugin.NewNullInitDataPlugin("pq_default_pagination", NewPlugin)

// Шаблон PQAddedDefaultPaginationAndFilter: $1 — исходное тело, макросы не подставляются.
const pageSQL = "select \n" +
	"  /*Pagination*/\n" +
	"  count(1) over() as jn_total_cnt,\n" +
	"  /*Data*/\n" +
	"  t.*\n" +
	"from (\n" +
	"$1\n" +
	") t\n" +
	" where &FILTER\n" +
	" order by &SORT\n" +
	"offset &OFFSET rows\n" +
	" fetch first &FETCH rows only\n"

type DataPlugin struct {
	plugin.DataPlugin
}

func (d *DataPlugin) AfterInitQueryPerform(ctx *plugin.Context) share.ProcessError {
	plugin.DebugRequest(ctx, d.Name(), "AfterInitQueryPerform")
	if ctx.Action != plugin.StreamAction {
		return nil
	}
	body := ctx.Query.GetBody()
	if body == "" {
		return nil
	}
	ctx.Query.SetBody(strings.Replace(pageSQL, "$1", body, 1))
	ctx.Logger.Log(share.TraceLevel, "pagination query",
		zap.String("data_plugin", d.Name()),
		zap.String("query", ctx.Query.GetBody()))
	return nil
}

func NewPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	return &DataPlugin{DataPlugin: plugin.NewNullDataPlugin(name, param)}, nil
}
