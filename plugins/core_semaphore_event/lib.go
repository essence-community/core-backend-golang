package main

import (
	"context"
	"encoding/json"
	"fmt"
	"share"
	"share/db"
	"share/plugin"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
)

var Plugin = plugin.NewNullInitEventPlugin("core_semaphore", NewEventPlugin)

var listenEvents = db.Listen

const sqlMask = "select t.cn_value from t_semaphore t where t.ck_id = 'GUI_blocked'"

type EventPlugin struct {
	plugin.NullEventPlugin
	name   string
	param  *share.Config
	ds     db.DataSource
	stop   chan struct{}
	listen db.Listener
	mu     sync.Mutex
	query  func() ([]map[string]any, error)
}

func NewEventPlugin(name string, param *share.Config) (plugin.EventPlugin, error) {
	p := &EventPlugin{name: name, param: param}
	p.query = p.queryDS
	return p, nil
}

func (p *EventPlugin) Name() string { return p.name }

func (p *EventPlugin) Init(reload bool) error {
	plugin.DebugInit(p.Name(), reload)
	_ = p.Destroy()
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
	p.stop = make(chan struct{})
	p.apply()
	if p.ds.GetType() == db.OracleType {
		go p.poll()
		return nil
	}
	l, err := listenEvents(p.ds, "events", p.onNotify, p.onListenError)
	if err != nil {
		return err
	}
	p.listen = l
	return nil
}

func (p *EventPlugin) Destroy() error {
	p.mu.Lock()
	if p.stop != nil {
		close(p.stop)
		p.stop = nil
	}
	l := p.listen
	p.listen = nil
	p.mu.Unlock()
	if l != nil {
		return l.Close()
	}
	return nil
}

func (p *EventPlugin) poll() {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-p.stop:
			return
		case <-tick.C:
			p.apply()
		}
	}
}

func (p *EventPlugin) onNotify(payload string) {
	plugin.DebugPlugin(p.Name(), "onNotify", zap.String("payload", payload))
	var msg map[string]any
	if json.Unmarshal([]byte(payload), &msg) != nil {
		return
	}
	table, _ := msg["table"].(string)
	if !strings.HasSuffix(strings.ToLower(table), "t_semaphore") {
		return
	}
	data, _ := msg["data"].(map[string]any)
	if data == nil {
		p.apply()
		return
	}
	share.SetMask(fmt.Sprint(data["cn_value"]) != "0")
}

func (p *EventPlugin) onListenError(err error) {
	zap.L().Error("semaphore listen", zap.String("name", p.name), zap.Error(err))
	time.AfterFunc(15*time.Second, func() {
		p.mu.Lock()
		stopped := p.stop == nil
		p.mu.Unlock()
		if stopped {
			return
		}
		if err := p.Init(true); err != nil {
			zap.L().Error("semaphore reload", zap.String("name", p.name), zap.Error(err))
		}
	})
}

func (p *EventPlugin) apply() {
	rows, err := p.query()
	if err != nil {
		zap.L().Error("semaphore read", zap.String("name", p.name), zap.Error(err))
		p.retry()
		return
	}
	if len(rows) == 0 {
		zap.L().Error("Not found GUI_blocked", zap.String("name", p.name))
		p.retry()
		return
	}
	share.SetMask(fmt.Sprint(rows[0]["cn_value"]) != "0")
}

func (p *EventPlugin) retry() {
	p.mu.Lock()
	stop := p.stop
	p.mu.Unlock()
	if stop == nil {
		return
	}
	time.AfterFunc(time.Second, func() {
		select {
		case <-stop:
		default:
			p.apply()
		}
	})
}

func (p *EventPlugin) queryDS() ([]map[string]any, error) {
	conn, err := p.ds.GetConnection()
	if err != nil {
		return nil, err
	}
	defer conn.Release()
	return conn.HandleArrayWithQuery(context.Background(), db.NewQuery(sqlMask), db.NewOptionHandler())
}
