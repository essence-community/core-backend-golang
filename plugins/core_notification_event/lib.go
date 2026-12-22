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

var Plugin = plugin.NewNullInitEventPlugin("core_notification", NewEventPlugin)

var listenEvents = db.Listen

const (
	sqlGetPG = "select pkg_json_notification.f_get_notification(:json::jsonb) as cv_json"
	sqlGetOracle = "select t.ck_id, t.ck_user, t.cv_message from t_notification t\n" +
		" where sysdate between t.cd_st and t.cd_en and t.cl_sent = 0"
	sqlModifyPG     = "select pkg_json_notification.f_modify_notification(:json::jsonb) as result"
	sqlModifyOracle = "select PKG_JSON_NOTIFICATION.f_modify_notification(:json) as result from dual"
)

type EventPlugin struct {
	plugin.NullEventPlugin
	name     string
	param    *share.Config
	ds       db.DataSource
	provider string
	every    time.Duration
	stop     chan struct{}
	listen   db.Listener
	mu       sync.Mutex
	query    func(body string, input map[string]any) ([]map[string]any, error)
}

func NewEventPlugin(name string, param *share.Config) (plugin.EventPlugin, error) {
	p := &EventPlugin{
		NullEventPlugin: plugin.NullEventPlugin{},
		name:            name,
		param:           param,
		every:           5 * time.Second,
	}
	if param != nil {
		if v, ok := param.GetString("authProvider"); ok {
			p.provider = v
		}
		if n, ok := param.GetInt("timeoutTimer"); ok && n > 0 {
			p.every = time.Duration(n) * time.Second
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
	p.stop = make(chan struct{})
	go p.loop()
	if p.ds.GetType() == db.PostgresType {
		l, err := listenEvents(p.ds, "events", p.onNotify, p.onListenError)
		if err != nil {
			return err
		}
		p.listen = l
	}
	p.read()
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
			p.read()
		}
	}
}

func (p *EventPlugin) onNotify(payload string) {
	plugin.DebugPlugin(p.Name(), "onNotify", zap.String("payload", payload))
	if tableEnds(payload, "t_notification") {
		p.read()
	}
}

func (p *EventPlugin) onListenError(err error) {
	zap.L().Error("notification listen", zap.String("name", p.name), zap.Error(err))
	time.AfterFunc(15*time.Second, func() {
		p.mu.Lock()
		stopped := p.stop == nil
		p.mu.Unlock()
		if stopped {
			return
		}
		if err := p.Init(true); err != nil {
			zap.L().Error("notification reload", zap.String("name", p.name), zap.Error(err))
		}
	})
}

func (p *EventPlugin) read() {
	users := share.WsUsers(p.provider)
	if len(users) == 0 {
		return
	}
	rows, err := p.load(users)
	if err != nil {
		zap.L().Error("notification read", zap.String("name", p.name), zap.Error(err))
		return
	}
	want := map[string]bool{}
	for _, id := range users {
		want[id] = true
	}
	for _, row := range rows {
		user := fmt.Sprint(row["ck_user"])
		if p.ds != nil && p.ds.GetType() == db.OracleType && !want[user] {
			continue
		}
		text, sent, ok := clientText(row)
		if ok && text != "" {
			share.SendNotification(user, p.provider, text)
		}
		if err := p.mark(row, sent); err != nil {
			zap.L().Error("notification status", zap.String("name", p.name), zap.Error(err))
		}
	}
}

func (p *EventPlugin) load(users []string) ([]map[string]any, error) {
	if p.ds != nil && p.ds.GetType() == db.OracleType {
		return p.query(sqlGetOracle, nil)
	}
	raw, err := json.Marshal(userJSON(users))
	if err != nil {
		return nil, err
	}
	got, err := p.query(sqlGetPG, map[string]any{"json": string(raw)})
	if err != nil {
		return nil, err
	}
	var out []map[string]any
	for _, row := range got {
		part, err := decodeJSONRows(row["cv_json"])
		if err != nil {
			return nil, err
		}
		out = append(out, part...)
	}
	return out, nil
}

func (p *EventPlugin) mark(row map[string]any, sent int) error {
	data := map[string]any{}
	for k, v := range row {
		data[k] = v
	}
	data["cl_sent"] = sent
	raw, err := json.Marshal(map[string]any{
		"data":    data,
		"service": map[string]any{"cv_action": "U"},
	})
	if err != nil {
		return err
	}
	sql := sqlModifyPG
	if p.ds != nil && p.ds.GetType() == db.OracleType {
		sql = sqlModifyOracle
	}
	_, err = p.query(sql, map[string]any{"json": string(raw)})
	return err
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

func userJSON(users []string) []map[string]any {
	out := make([]map[string]any, 0, len(users))
	for _, id := range users {
		out = append(out, map[string]any{"ck_id": id})
	}
	return out
}

func decodeJSONRows(v any) ([]map[string]any, error) {
	var raw []byte
	switch t := v.(type) {
	case string:
		raw = []byte(t)
	case []byte:
		raw = t
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return nil, err
		}
		raw = b
	}
	var rows []map[string]any
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	out := rows[:0]
	for _, row := range rows {
		if row != nil {
			out = append(out, row)
		}
	}
	return out, nil
}

func clientText(row map[string]any) (string, int, bool) {
	msg, err := parseMessage(row["cv_message"])
	if err != nil {
		return "", 0, false
	}
	id := row["ck_id"]
	if !empty(msg["export_excel"]) {
		return mustJSON([]map[string]any{{
			"data":  map[string]any{"url": msg["export_excel"]},
			"event": "export_excel",
		}}), 2, true
	}
	if !empty(msg["reloadpageobject"]) {
		return mustJSON([]map[string]any{{
			"data":  msg["reloadpageobject"],
			"event": "reloadpageobject",
		}}), 2, true
	}
	if empty(msg["cv_error"]) && empty(msg["jt_message"]) && empty(msg["jt_form_message"]) && len(msg) == 0 {
		return "", 2, true
	}
	data := map[string]any{"ck_id": id}
	for k, v := range msg {
		data[k] = v
	}
	return mustJSON([]map[string]any{{"data": data, "event": "notification"}}), 2, true
}

func parseMessage(v any) (map[string]any, error) {
	text, _ := v.(string)
	if !strings.HasPrefix(text, "{") {
		return map[string]any{}, nil
	}
	var msg map[string]any
	if err := json.Unmarshal([]byte(text), &msg); err != nil {
		return nil, err
	}
	if msg == nil {
		msg = map[string]any{}
	}
	return msg, nil
}

func empty(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case string:
		return t == ""
	case []any:
		return len(t) == 0
	case map[string]any:
		return len(t) == 0
	default:
		return false
	}
}

func mustJSON(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}

func tableEnds(payload, suffix string) bool {
	var msg map[string]any
	if json.Unmarshal([]byte(payload), &msg) != nil {
		return false
	}
	table, _ := msg["table"].(string)
	return strings.HasSuffix(strings.ToLower(table), suffix)
}
