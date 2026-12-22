package db

import (
	"share"
	"testing"
)

func TestSchemaFrom(t *testing.T) {
	ok := share.NewConfig()
	ok.Set("schema", "s_mt")
	got, err := schemaFrom(ok)
	if err != nil || got != "s_mt" {
		t.Fatalf("s_mt: %q %v", got, err)
	}

	empty := share.NewConfig()
	got, err = schemaFrom(empty)
	if err != nil || got != "" {
		t.Fatalf("missing: %q %v", got, err)
	}

	blank := share.NewConfig()
	blank.Set("schema", "  ")
	got, err = schemaFrom(blank)
	if err != nil || got != "" {
		t.Fatalf("blank: %q %v", got, err)
	}

	for _, bad := range []string{"s_mt;drop", "a'b", "s mt", "s-mt", "1schema"} {
		cfg := share.NewConfig()
		cfg.Set("schema", bad)
		if _, err = schemaFrom(cfg); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestNewPostgresConfigRejectsBadSchema(t *testing.T) {
	cfg := share.NewConfig()
	cfg.Set("url", "postgres://localhost:5432/db")
	cfg.Set("schema", "s_mt;drop")
	if _, err := NewPostgresConfig(cfg); err == nil {
		t.Fatal("bad schema")
	}

	cfg.Set("schema", "s_mt")
	got, err := NewPostgresConfig(cfg)
	if err != nil || got == nil || got.AfterConnect == nil {
		t.Fatalf("good schema: %v %v", got, err)
	}
}

func TestOracleSettingsRejectsBadSchema(t *testing.T) {
	cfg := share.NewConfig()
	cfg.Set("connectString", "db:1521/svc")
	cfg.Set("schema", "s_mt;drop")
	if _, err := oracleSettingsFrom(cfg); err == nil {
		t.Fatal("bad schema")
	}

	cfg.Set("schema", "S_MT")
	got, err := oracleSettingsFrom(cfg)
	if err != nil || got.schema == nil || *got.schema != "S_MT" {
		t.Fatalf("good schema %+v %v", got, err)
	}
}
