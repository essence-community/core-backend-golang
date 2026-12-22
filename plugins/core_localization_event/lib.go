package main

import (
	"encoding/json"
	"fmt"
	"share"
	"share/db"
	"share/plugin"
	"strings"
	"time"

	"go.uber.org/zap"
)

var Plugin = plugin.NewNullInitEventPlugin("core_localization", NewEventPlugin)

var listenEvents = db.Listen

type EventPlugin struct {
	plugin.NullEventPlugin
	name   string
	param  *share.Config
	ds     db.DataSource
	listen db.Listener
	stop   bool
}

func NewEventPlugin(name string, param *share.Config) (plugin.EventPlugin, error) {
	return &EventPlugin{name: name, param: param}, nil
}

func (p *EventPlugin) Name() string { return p.name }

func (p *EventPlugin) Init(reload bool) error {
	plugin.DebugInit(p.Name(), reload)
	_ = p.Destroy()
	p.stop = false
	if p.ds == nil {
		dsName, ok := "", false
		if p.param != nil {
			dsName, ok = p.param.GetString("db.dataSource")
		}
		if !ok || dsName == "" {
			return fmt.Errorf("Not found db.dataSource event %s", p.name)
		}
		ds, err := db.GetDataSourceManager().GetDataSource(dsName)
		if err != nil {
			return err
		}
		p.ds = ds
	}
	if p.ds.GetType() != db.PostgresType {
		return fmt.Errorf("localization requires postgres")
	}
	l, err := listenEvents(p.ds, "events", p.onNotify, p.onListenError)
	if err != nil {
		return err
	}
	p.listen = l
	return nil
}

func (p *EventPlugin) Destroy() error {
	p.stop = true
	if p.listen == nil {
		return nil
	}
	err := p.listen.Close()
	p.listen = nil
	return err
}

func (p *EventPlugin) onNotify(payload string) {
	plugin.DebugPlugin(p.Name(), "onNotify", zap.String("payload", payload))
	var msg map[string]any
	if json.Unmarshal([]byte(payload), &msg) != nil {
		return
	}
	table, _ := msg["table"].(string)
	if !strings.HasSuffix(strings.ToLower(table), "t_localization") {
		return
	}
	raw, err := json.Marshal([]map[string]any{{
		"data":  msg["data"],
		"event": "localization",
	}})
	if err != nil {
		return
	}
	share.SendNotificationAll(string(raw))
}

func (p *EventPlugin) onListenError(err error) {
	zap.L().Error("localization listen", zap.String("name", p.name), zap.Error(err))
	time.AfterFunc(15*time.Second, func() {
		if p.stop {
			return
		}
		if err := p.Init(true); err != nil {
			zap.L().Error("localization reload", zap.String("name", p.name), zap.Error(err))
		}
	})
}
