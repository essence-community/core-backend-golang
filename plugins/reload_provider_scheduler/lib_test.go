package main

import (
	"share"
	"testing"
)

func TestExecuteDropsProvider(t *testing.T) {
	var got string
	share.RegisterRuntime(share.Runtime{
		DropProvider: func(contextName, providerName string) error {
			got = contextName + ":" + providerName
			return nil
		},
	})
	t.Cleanup(func() { share.RegisterRuntime(share.Runtime{}) })

	cfg := share.NewConfig()
	if err := cfg.LoadYamlString("providerName: db\ncontextName: essence\n"); err != nil {
		t.Fatal(err)
	}
	pl, err := NewSchedulerPlugin("reload", cfg)
	if err != nil {
		t.Fatal(err)
	}
	pl.Execute()
	if got != "essence:db" {
		t.Fatalf("drop %s", got)
	}

	got = ""
	share.RegisterRuntime(share.Runtime{})
	pl.Execute()
	if got != "" {
		t.Fatal("drop without handler")
	}
}
