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

var Plugin = plugin.NewNullInitEventPlugin("check_essence_update", NewEventPlugin)

var listenEvents = db.Listen

const (
	sqlNow = "select CURRENT_TIMESTAMP as ct_change"
	sqlHist = "select t.* from s_mt.t_page_update_history t\n" +
		" where date_trunc('second', t.ct_change) > date_trunc('second', :ct_change::timestamptz)\n" +
		" order by t.ct_change asc"
)

type EventPlugin struct {
	plugin.NullEventPlugin
	name    string
	param   *share.Config
	ds      db.DataSource
	every   time.Duration
	listenOn bool
	mark    string
	stop    chan struct{}
	listen  db.Listener
	mu      sync.Mutex
	query   func(body string, input map[string]any) ([]map[string]any, error)
}

func NewEventPlugin(name string, param *share.Config) (plugin.EventPlugin, error) {
	p := &EventPlugin{name: name, param: param, every: 5000 * time.Millisecond}
	if param != nil {
		if n, ok := param.GetInt("timeoutTimer"); ok && n > 0 {
			p.every = time.Duration(n) * time.Millisecond
		}
		if on, ok := param.GetBool("enableListen"); ok {
			p.listenOn = on
		}
	}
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
	if p.ds.GetType() != db.PostgresType {
		return fmt.Errorf("page history requires postgres")
	}
	if err := p.startMark(); err != nil {
		return err
	}
	p.check()
	p.stop = make(chan struct{})
	go p.loop()
	if !p.listenOn {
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

func (p *EventPlugin) loop() {
	tick := time.NewTicker(p.every)
	defer tick.Stop()
	for {
		select {
		case <-p.stop:
			return
		case <-tick.C:
			p.check()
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
	if strings.HasSuffix(strings.ToLower(table), "t_page_update_history") {
		p.check()
	}
}

func (p *EventPlugin) onListenError(err error) {
	zap.L().Error("page history listen", zap.String("name", p.name), zap.Error(err))
	time.AfterFunc(15*time.Second, func() {
		p.mu.Lock()
		stopped := p.stop == nil
		p.mu.Unlock()
		if stopped {
			return
		}
		if err := p.Init(true); err != nil {
			zap.L().Error("page history reload", zap.String("name", p.name), zap.Error(err))
		}
	})
}

func (p *EventPlugin) startMark() error {
	rows, err := p.query(sqlNow, nil)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("current timestamp missing")
	}
	p.mark = stamp(rows[0]["ct_change"])
	return nil
}

func (p *EventPlugin) check() {
	rows, err := p.query(sqlHist, map[string]any{"ct_change": p.mark})
	if err != nil {
		zap.L().Error("page history read", zap.String("name", p.name), zap.Error(err))
		return
	}
	if len(rows) == 0 {
		return
	}
	share.ReloadEssence()
	p.mark = stamp(rows[len(rows)-1]["ct_change"])
}

func (p *EventPlugin) queryDS(body string, input map[string]any) ([]map[string]any, error) {
	conn, err := p.ds.GetConnection()
	if err != nil {
		return nil, err
	}
	defer conn.Release()
	q := db.NewQuery(body)
	if input != nil {
		q.SetInput(input)
	}
	return conn.HandleArrayWithQuery(context.Background(), q, db.NewOptionHandler())
}

func stamp(v any) string {
	switch t := v.(type) {
	case time.Time:
		return t.UTC().Format(time.RFC3339Nano)
	case string:
		return t
	default:
		return fmt.Sprint(v)
	}
}
