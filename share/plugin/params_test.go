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
	if _, ok := provider["lvlLogger"]; !ok {
		t.Fatal("provider lvlLogger")
	}
	if _, ok := provider["lvl_logger"]; ok {
		t.Fatal("provider lvl_logger")
	}
	for _, key := range []string{"defaultNeedSession", "defaultType", "defaultUseMacros", "needSession", "type", "useMacros"} {
		if _, ok := provider[key]; ok {
			t.Fatalf("provider %s", key)
		}
	}
	auth := NewNullInitAuthProviderPlugin("a", nil).ParamsInfo()
	if _, ok := auth["lvlLogger"]; !ok {
		t.Fatal("auth base")
	}
	ctx := NewNullInitContextPlugin("c", nil).ParamsInfo()
	if _, ok := ctx["maxPostSize"]; !ok {
		t.Fatal("context base")
	}
	if _, ok := ctx["attachmentType"]; ok {
		t.Fatal("attachmentType")
	}
	for _, key := range []string{"maxFileSize", "maxLogParamLen", "maxPostSize", "lvlLogger"} {
		if _, ok := ctx[key]; !ok {
			t.Fatalf("context %s", key)
		}
	}
	if _, ok := ctx["lvl_logger"]; ok {
		t.Fatal("context lvl_logger")
	}
	if _, ok := ctx["skipAccessLog"]; !ok {
		t.Fatal("context skipAccessLog")
	}
	if _, ok := ctx["paramSession"]; ok {
		t.Fatal("paramSession")
	}
	if _, ok := ctx["enableHelmet"]; !ok {
		t.Fatal("context enableHelmet")
	}
	if _, ok := ctx["enableCors"]; !ok {
		t.Fatal("context enableCors")
	}
	cors, ok := ctx["cors"]
	if !ok || cors.Type != ParamFormNested {
		t.Fatalf("context cors %#v", ctx["cors"])
	}
	if _, ok := cors.Childs["origin"]; !ok {
		t.Fatal("cors origin")
	}
	store, ok := ctx["sessionStore"]
	if !ok || store.Type != ParamFormNested {
		t.Fatalf("context sessionStore %#v", ctx["sessionStore"])
	}
	if _, ok := store.Childs["cookie"]; !ok {
		t.Fatal("sessionStore cookie")
	}
	helmet, ok := ctx["helmet"]
	if !ok || helmet.Type != ParamFormNested {
		t.Fatalf("context helmet %#v", ctx["helmet"])
	}
	csp, ok := helmet.Childs["contentSecurityPolicy"]
	if !ok || csp.Type != ParamFormNested {
		t.Fatal("helmet contentSecurityPolicy")
	}
	if _, ok := csp.Childs["directives"]; !ok {
		t.Fatal("helmet directives")
	}
	for _, key := range []string{
		"crossOriginEmbedderPolicy", "crossOriginOpenerPolicy", "crossOriginResourcePolicy",
		"originAgentCluster", "referrerPolicy", "strictTransportSecurity",
		"xContentTypeOptions", "xDnsPrefetchControl", "xDownloadOptions", "xFrameOptions",
		"xPermittedCrossDomainPolicies", "xPoweredBy", "xXssProtection",
	} {
		if _, ok := helmet.Childs[key]; !ok {
			t.Fatalf("helmet %s", key)
		}
	}
	ownCtx := NewNullInitContextPlugin("c", nil).(*NullInitPlugin)
	ownCtx.SetParamsInfo(ParamsInfo{"db": {Name: "Источник", Type: ParamFormNested}})
	gotCtx := ownCtx.ParamsInfo()
	if _, ok := gotCtx["db"]; !ok {
		t.Fatal("own context key")
	}
	if _, ok := gotCtx["sessionStore"]; !ok {
		t.Fatal("context enrich sessionStore")
	}
	if _, ok := gotCtx["skipAccessLog"]; !ok {
		t.Fatal("context enrich skipAccessLog")
	}
	if _, ok := gotCtx["helmet"]; !ok {
		t.Fatal("context enrich helmet")
	}
	if _, ok := ownCtx.paramsInfo["sessionStore"]; ok {
		t.Fatal("mutated own context params")
	}
	if len(NewNullInitDataPlugin("d", nil).ParamsInfo()) != 0 {
		t.Fatal("data base")
	}
	sched := NewNullInitSchedulerPlugin("s", nil).ParamsInfo()
	lock, ok := sched["shedlock"]
	if !ok || lock.Type != ParamFormNested {
		t.Fatalf("scheduler shedlock %#v", sched)
	}
	if _, ok := lock.Childs["table"]; !ok {
		t.Fatal("shedlock table")
	}
	own := NewNullInitSchedulerPlugin("s", nil).(*NullInitPlugin)
	own.SetParamsInfo(ParamsInfo{"providerName": {Name: "Провайдер", Type: ParamString}})
	got := own.ParamsInfo()
	if _, ok := got["providerName"]; !ok {
		t.Fatal("own scheduler key")
	}
	if _, ok := got["shedlock"]; !ok {
		t.Fatal("scheduler enrich")
	}
	if _, ok := own.paramsInfo["shedlock"]; ok {
		t.Fatal("mutated own params")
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
