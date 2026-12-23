package plugin

import (
	"errors"
	"testing"
	"time"

	"share"
	splugin "share/plugin"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestRegisterEventScheduler(t *testing.T) {
	m := NewPluginManager()
	if err := m.register(splugin.NewNullInitEventPlugin("ev", nil)); err != nil {
		t.Fatalf("event: %v", err)
	}
	if err := m.register(splugin.NewNullInitSchedulerPlugin("sch", nil)); err != nil {
		t.Fatalf("scheduler: %v", err)
	}
	if _, ok := m.eventPlugins["ev"]; !ok {
		t.Fatal("event map")
	}
	if _, ok := m.schedulerPlugins["sch"]; !ok {
		t.Fatal("scheduler map")
	}
}

type fakeEvent struct {
	name      string
	param     *share.Config
	initErr   error
	inited    bool
	destroyed bool
}

func (f *fakeEvent) Name() string { return f.name }
func (f *fakeEvent) Init(bool) error {
	f.inited = true
	return f.initErr
}
func (f *fakeEvent) Destroy() error {
	f.destroyed = true
	return nil
}

type fakeSched struct {
	fakeEvent
	exec      int
	onDestroy func()
}

func (f *fakeSched) Execute() { f.exec++ }

func (f *fakeSched) Destroy() error {
	f.destroyed = true
	if f.onDestroy != nil {
		f.onDestroy()
	}
	return nil
}

func TestStartRuntimeSecondInitFails(t *testing.T) {
	core, logs := observer.New(zapcore.ErrorLevel)
	zap.ReplaceGlobals(zap.New(core))
	t.Cleanup(func() { zap.ReplaceGlobals(zap.NewNop()) })

	if err := share.GetConfig().LoadYamlString(`
plugin:
  event:
    - name: a
      plugin: ev
      parameter:
        k: v
    - name: b
      plugin: ev
    - name: off
      plugin: ev
      disable: true
  scheduler:
    - name: s1
      plugin: sch
    - name: s2
      plugin: sch
    - name: soff
      plugin: sch
      disable: true
`); err != nil {
		t.Fatal(err)
	}

	var events []*fakeEvent
	var scheds []*fakeSched
	m := NewPluginManager()
	m.register(splugin.NewNullInitEventPlugin("ev", func(name string, param *share.Config) (splugin.EventPlugin, error) {
		f := &fakeEvent{name: name, param: param}
		if name == "b" {
			f.initErr = errors.New("boom")
		}
		events = append(events, f)
		return f, nil
	}))
	m.register(splugin.NewNullInitSchedulerPlugin("sch", func(name string, param *share.Config) (splugin.SchedulerPlugin, error) {
		f := &fakeSched{fakeEvent: fakeEvent{name: name, param: param}}
		if name == "s2" {
			f.initErr = errors.New("boom")
		}
		scheds = append(scheds, f)
		return f, nil
	}))

	if err := m.StartRuntime(); err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].name != "a" || events[1].name != "b" {
		t.Fatalf("events created: %+v", namesOf(events))
	}
	if k, ok := events[0].param.GetString("k"); !ok || k != "v" || !events[0].inited {
		t.Fatal("a parameter or init")
	}
	if len(m.initedEvents) != 1 || m.initedEvents[0].Name() != "a" {
		t.Fatal("a should stay inited")
	}
	if len(scheds) != 2 || len(m.initedSchedulers) != 1 || m.initedSchedulers[0].Name() != "s1" {
		t.Fatal("scheduler list")
	}
	if !loggedName(logs, "init event plugin", "b") || !loggedName(logs, "init scheduler plugin", "s2") {
		t.Fatalf("logs: %v", logs.All())
	}

	m.StopRuntime()
	if !events[0].destroyed || events[1].destroyed {
		t.Fatal("destroy")
	}
	if !scheds[0].destroyed || scheds[1].destroyed {
		t.Fatal("scheduler destroy")
	}
}

func namesOf(events []*fakeEvent) []string {
	out := make([]string, len(events))
	for i, e := range events {
		out[i] = e.name
	}
	return out
}

func loggedName(logs *observer.ObservedLogs, msg, name string) bool {
	for _, e := range logs.All() {
		if e.Message != msg {
			continue
		}
		for _, f := range e.Context {
			if f.Key == "name" && f.String == name {
				return true
			}
		}
	}
	return false
}

func TestSchedulerCron(t *testing.T) {
	core, logs := observer.New(zapcore.ErrorLevel)
	zap.ReplaceGlobals(zap.New(core))
	t.Cleanup(func() { zap.ReplaceGlobals(zap.NewNop()) })

	if err := share.GetConfig().LoadYamlString(`
plugin:
  event: []
  scheduler:
    - name: every
      plugin: sch
      enable: true
      cron: "* * * * *"
    - name: bad
      plugin: sch
      enable: true
      cron: "nope"
    - name: secs
      plugin: sch
      enable: true
      cron: "30 * * * * *"
    - name: off
      plugin: sch
      enable: false
      cron: "* * * * *"
    - name: empty
      plugin: sch
      enable: true
      cron: ""
    - name: disabled
      plugin: sch
      disable: true
      enable: true
      cron: "* * * * *"
    - name: missing
      plugin: sch
      cron: "* * * * *"
`); err != nil {
		t.Fatal(err)
	}

	byName := map[string]*fakeSched{}
	m := NewPluginManager()
	m.register(splugin.NewNullInitSchedulerPlugin("sch", func(name string, param *share.Config) (splugin.SchedulerPlugin, error) {
		f := &fakeSched{fakeEvent: fakeEvent{name: name}}
		f.onDestroy = func() {
			if len(m.schedCron.Entries()) != 0 {
				t.Errorf("jobs left before destroy %s", name)
			}
		}
		byName[name] = f
		return f, nil
	}))
	if err := m.StartRuntime(); err != nil {
		t.Fatal(err)
	}
	if _, ok := byName["disabled"]; ok {
		t.Fatal("disabled created")
	}
	for _, name := range []string{"every", "secs", "off", "empty", "bad", "missing"} {
		if byName[name] == nil || !byName[name].inited {
			t.Fatalf("not inited %s", name)
		}
	}
	if !loggedName(logs, "scheduler cron", "bad") {
		t.Fatalf("bad cron log: %v", logs.All())
	}

	now := time.Date(2020, 6, 15, 12, 0, 10, 0, m.schedCron.Location())
	minuteAt := time.Date(2020, 6, 15, 12, 1, 0, 0, now.Location())
	secondAt := time.Date(2020, 6, 15, 12, 0, 30, 0, now.Location())
	var minuteHit, secondHit bool
	for _, e := range m.schedCron.Entries() {
		next := e.Schedule.Next(now)
		switch {
		case next.Equal(minuteAt):
			minuteHit = true
			e.Job.Run()
		case next.Equal(secondAt):
			secondHit = true
			e.Job.Run()
		default:
			t.Fatalf("unexpected next %v", next)
		}
	}
	if !minuteHit || !secondHit {
		t.Fatal("schedules")
	}
	if byName["every"].exec != 1 || byName["secs"].exec != 1 {
		t.Fatalf("exec every=%d secs=%d", byName["every"].exec, byName["secs"].exec)
	}
	for _, name := range []string{"off", "empty", "bad", "missing"} {
		if byName[name].exec != 0 {
			t.Fatalf("%s executed", name)
		}
	}

	m.StopRuntime()
	for _, name := range []string{"every", "secs", "off", "empty", "bad", "missing"} {
		if !byName[name].destroyed {
			t.Fatalf("not destroyed %s", name)
		}
	}
	if byName["every"].exec != 1 || byName["secs"].exec != 1 {
		t.Fatal("exec after stop")
	}
}

type dropProv struct {
	splugin.NullProviderPlugin
	destroyed bool
}

func (d *dropProv) Destroy() error {
	d.destroyed = true
	return nil
}

type reloadCtx struct {
	splugin.NullContextPlugin
	reloads int
}

func (r *reloadCtx) Init(reload bool) error {
	if reload {
		r.reloads++
	}
	return nil
}

func TestDropContextAndReload(t *testing.T) {
	m := NewPluginManager()
	prov := &dropProv{}
	other := &dropProv{}
	m.initedProviderPlugins["gate_rest"] = &PluginProvider{ProviderPlugin: prov}
	m.initedProviderPlugins["other_rest"] = &PluginProvider{ProviderPlugin: other}
	one := &dropProv{}
	m.initedProviderPlugins["gate_one"] = &PluginProvider{ProviderPlugin: one}
	if err := m.DropProvider("gate", "one"); err != nil {
		t.Fatal(err)
	}
	if !one.destroyed {
		t.Fatal("drop provider")
	}
	if err := m.DropProvider("gate", "missing"); err != nil {
		t.Fatal(err)
	}
	if err := m.DropContextProviders("missing"); err != nil {
		t.Fatal(err)
	}
	if err := m.DropContextProviders("gate"); err != nil {
		t.Fatal(err)
	}
	if !prov.destroyed || other.destroyed {
		t.Fatal("drop context providers")
	}
	if _, ok := m.initedProviderPlugins["gate_rest"]; ok {
		t.Fatal("provider key")
	}
	if err := m.DropContextProviders(""); err != nil {
		t.Fatal(err)
	}
	if !other.destroyed {
		t.Fatal("drop all")
	}

	if err := m.ReloadContext("missing"); err != nil {
		t.Fatal(err)
	}
	ctx := &reloadCtx{}
	m.initedContextPlugins["gate"] = ctx
	if err := m.ReloadContext("gate"); err != nil {
		t.Fatal(err)
	}
	if ctx.reloads != 1 {
		t.Fatalf("reload %d", ctx.reloads)
	}
	if err := m.ReloadAllContexts(); err != nil {
		t.Fatal(err)
	}
	if ctx.reloads != 2 {
		t.Fatalf("reload all %d", ctx.reloads)
	}
}

func TestGetDataPluginWithoutParameter(t *testing.T) {
	if err := share.GetConfig().LoadYamlString(`
plugin:
  data:
    - name: preparequery
      plugin: prepare_query
      provider: meta
`); err != nil {
		t.Fatal(err)
	}
	m := NewPluginManager()
	var got *share.Config
	init := splugin.NewNullInitDataPlugin("prepare_query", func(name string, param *share.Config) (splugin.DataPlugin, error) {
		if param == nil {
			t.Fatal("nil param")
		}
		got = param
		return splugin.NewNullDataPlugin(name, param), nil
	})
	if err := m.register(init); err != nil {
		t.Fatal(err)
	}
	p, err := m.GetDataPlugin("preparequery", "essence", "meta")
	if err != nil {
		t.Fatal(err)
	}
	if p == nil || got == nil {
		t.Fatal("plugin")
	}
}
