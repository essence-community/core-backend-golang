package main

import (
	"context/essence/pg"
	"fmt"
	"share"
	"share/db"
	"share/plugin"
)

var Plugin = plugin.NewNullInitContextPlugin("essence", NewContextPlugin)

func NewContextPlugin(name string, param *share.Config) (res plugin.ContextPlugin, err error) {
	ds, ok := param.GetString("db.dataSource")
	if !ok {
		return nil, fmt.Errorf("Not found db.dataSource provider %s", name)
	}
	dataSource, err := db.GetDataSourceManager().GetDataSource(ds)
	if err != nil {
		return nil, err
	}
	isCache, _ := param.GetBool("enableCache")
	if isCache {
		res, err = pg.NewCacheContextPlugin(name, param, dataSource)
	} else {
		res, err = pg.NewOnlineContextPlugin(name, param, dataSource)
	}
	return
}
