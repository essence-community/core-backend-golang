package plugin

import (
	"testing"

	"share"
	splugin "share/plugin"
)

type fakeProvider struct {
	splugin.NullProviderPlugin
	name      string
	destroyed bool
}

func (f *fakeProvider) Name() string { return f.name }
func (f *fakeProvider) Destroy() error {
	f.destroyed = true
	return nil
}

type fakeContext struct {
	splugin.NullContextPlugin
	name   string
	reload int
}

func (f *fakeContext) Name() string { return f.name }
func (f *fakeContext) Init(reload bool) error {
	if reload {
		f.reload++
	}
	return nil
}

func TestDropProvider(t *testing.T) {
	m := NewPluginManager()
	p := &fakeProvider{name: "db"}
	m.initedProviderPlugins["ctx_db"] = &PluginProvider{ProviderPlugin: p}
	if err := m.DropProvider("ctx", "missing"); err != nil {
		t.Fatal(err)
	}
	if p.destroyed {
		t.Fatal("missing drop destroyed provider")
	}
	if err := m.DropProvider("ctx", "db"); err != nil {
		t.Fatal(err)
	}
	if !p.destroyed {
		t.Fatal("provider not destroyed")
	}
	if _, ok := m.initedProviderPlugins["ctx_db"]; ok {
		t.Fatal("provider key remains")
	}
}

func TestReloadEssenceCaches(t *testing.T) {
	if err := share.GetConfig().LoadYamlString(`
plugin:
  context:
    - name: cached
      plugin: essence
      parameter:
        enableCache: true
    - name: plain
      plugin: essence
      parameter:
        enableCache: false
    - name: other
      plugin: probe
      parameter:
        enableCache: true
`); err != nil {
		t.Fatal(err)
	}
	m := NewPluginManager()
	cached := &fakeContext{name: "cached"}
	plain := &fakeContext{name: "plain"}
	other := &fakeContext{name: "other"}
	m.initedContextPlugins["cached"] = cached
	m.initedContextPlugins["plain"] = plain
	m.initedContextPlugins["other"] = other
	m.ReloadEssenceCaches()
	if cached.reload != 1 || plain.reload != 0 || other.reload != 0 {
		t.Fatalf("reload cached %d plain %d other %d", cached.reload, plain.reload, other.reload)
	}
}
