package ctrl

import (
	"share"
	"testing"
)

func TestContextLimitsFromRecord(t *testing.T) {
	conf := share.NewConfig()
	conf.Set("maxPostSize", 1024)
	conf.Set("maxFileSize", 2048)
	conf.Set("maxLogParamLen", 16)
	conf.Set("lvlLogger", "DEBUG")
	conf.Set("parameter", map[string]any{
		"maxPostSize": 4096,
		"lvlLogger":   "INFO",
	})
	if got := contextLimit(conf, "maxPostSize", 10<<20); got != 1024 {
		t.Fatalf("maxPostSize %d", got)
	}
	if got := contextLimit(conf, "maxFileSize", 10<<20); got != 2048 {
		t.Fatalf("maxFileSize %d", got)
	}
	if got := contextLimit(conf, "maxLogParamLen", 2048); got != 16 {
		t.Fatalf("maxLogParamLen %d", got)
	}
	if got := contextLoggerLevel(conf); got != "DEBUG" {
		t.Fatalf("lvlLogger %q", got)
	}
}

func TestContextLimitsFromParameter(t *testing.T) {
	conf := share.NewConfig()
	conf.Set("parameter", map[string]any{
		"maxPostSize":    1024,
		"maxFileSize":    2048,
		"maxLogParamLen": 16,
		"lvlLogger":      "DEBUG",
	})
	if got := contextLimit(conf, "maxPostSize", 10<<20); got != 1024 {
		t.Fatalf("maxPostSize %d", got)
	}
	if got := contextLimit(conf, "maxFileSize", 10<<20); got != 2048 {
		t.Fatalf("maxFileSize %d", got)
	}
	if got := contextLimit(conf, "maxLogParamLen", 2048); got != 16 {
		t.Fatalf("maxLogParamLen %d", got)
	}
	if got := contextLoggerLevel(conf); got != "DEBUG" {
		t.Fatalf("lvlLogger %q", got)
	}
	if got := contextLimit(share.NewConfig(), "maxPostSize", 10<<20); got != 10<<20 {
		t.Fatalf("default %d", got)
	}
}
