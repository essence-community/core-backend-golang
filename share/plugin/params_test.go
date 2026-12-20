package plugin

import (
	"strings"
	"testing"
)

type describedInit struct {
	PluginInit
	info ParamsInfo
}

func (d describedInit) ParamsInfo() ParamsInfo {
	return d.info
}

func TestOwnParamsInfo(t *testing.T) {
	base := NewNullInitProviderPlugin("p", nil)
	p := describedInit{
		PluginInit: base,
		info: ParamsInfo{
			"url": {Name: "URL", Type: ParamString},
		},
	}
	got := p.ParamsInfo()
	field, ok := got["url"]
	if !ok || field.Name != "URL" || field.Type != ParamString {
		t.Fatalf("own params %#v", got)
	}
}

func TestBaseParams(t *testing.T) {
	provider := NewNullInitProviderPlugin("p", nil).ParamsInfo()
	if _, ok := provider["defaultNeedSession"]; !ok {
		t.Fatal("provider base")
	}
	auth := NewNullInitAuthProviderPlugin("a", nil).ParamsInfo()
	if _, ok := auth["defaultNeedSession"]; !ok {
		t.Fatal("auth base")
	}
	ctx := NewNullInitContextPlugin("c", nil).ParamsInfo()
	if _, ok := ctx["attachmentType"]; !ok {
		t.Fatal("context base")
	}
	if len(NewNullInitDataPlugin("d", nil).ParamsInfo()) != 0 {
		t.Fatal("data base")
	}
}

func TestInitParamsDefaultBoolRequiredExtra(t *testing.T) {
	conf := ParamsInfo{
		"timeout": {Name: "Timeout", Type: ParamInteger, Default: 30},
		"flag":    {Name: "Flag", Type: ParamBoolean},
		"url":     {Name: "URL", Type: ParamString, Required: true},
	}
	got, err := InitParams(conf, map[string]any{"flag": "yes", "extra": "keep", "url": "http://x"})
	if err != nil {
		t.Fatal(err)
	}
	if got["timeout"] != 30 {
		t.Fatalf("default %v", got["timeout"])
	}
	if got["flag"] != true {
		t.Fatalf("bool %v", got["flag"])
	}
	if got["extra"] != "keep" {
		t.Fatalf("extra %v", got["extra"])
	}
	for _, raw := range []string{"true", "1", "yes", "on"} {
		got, err = InitParams(ParamsInfo{"flag": {Type: ParamBoolean}}, map[string]any{"flag": raw})
		if err != nil || got["flag"] != true {
			t.Fatalf("bool %s %v %v", raw, got, err)
		}
	}
	_, err = InitParams(conf, map[string]any{"flag": true})
	if err == nil || !strings.Contains(err.Error(), "url") {
		t.Fatalf("required %v", err)
	}
}
