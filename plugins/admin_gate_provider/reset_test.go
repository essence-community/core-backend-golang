package main

import (
	"share"
	"share/plugin"
	"testing"
)

func TestResetProviderAndRestart(t *testing.T) {
	dropped := ""
	share.RegisterRuntime(share.Runtime{
		DropProvider: func(contextName, providerName string) error {
			dropped = contextName + ":" + providerName
			return nil
		},
		Broadcast: func(query string, data []byte) error { return nil },
	})
	t.Cleanup(func() { share.RegisterRuntime(share.Runtime{}) })

	p := newPlugin(t)
	ctx := plugin.NewContext()
	ctx.QueryName = "gtresetprovider"
	ctx.Params["json"] = `{"data":{"ck_id":"meta","ck_context":"essence"}}`
	res, err := p.ProcessSingle(&ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows := collect(t, res)
	if dropped != "essence:meta" || len(rows) != 1 || rows[0]["cv_error"] != nil {
		t.Fatalf("reset %s %#v", dropped, rows)
	}

	ctx.QueryName = "gtrestartgate"
	if _, err = p.ProcessSingle(&ctx); err == nil {
		t.Fatal("restart should fail")
	}
}
