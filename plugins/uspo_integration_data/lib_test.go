package main

import (
	"os"
	"share"
	"share/plugin"
	"strings"
	"testing"

	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	zap.ReplaceGlobals(zap.NewNop())
	os.Exit(m.Run())
}

type fakeHTTP struct {
	urls []string
	body []byte
}

func (f *fakeHTTP) Do(method, url string, body []byte) (int, []byte, error) {
	f.urls = append(f.urls, method+" "+url)
	if body != nil {
		f.body = append([]byte(nil), body...)
	}
	if strings.Contains(url, "/status") {
		return 200, []byte(`{"status":"success"}`), nil
	}
	if strings.Contains(url, "/accept") {
		return 200, []byte(`{"queueId":"q1","resultCode":"success"}`), nil
	}
	return 200, []byte(`{"resultCode":"success"}`), nil
}

func pluginHTTP(t *testing.T, http poster) *DataPlugin {
	t.Helper()
	cfg := share.NewConfig()
	cfg.Set("urlReceiver", "http://recv")
	cfg.Set("prefixPath", "/rep")
	cfg.Set("queryNotification", "notify")
	pl, err := NewPlugin("uspo_integration", cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*DataPlugin)
	p.http = http
	return p
}

func TestNoFormat(t *testing.T) {
	http := &fakeHTTP{}
	pl := pluginHTTP(t, http)
	ctx := plugin.NewContext()
	ctx.Action = plugin.SingleAction
	ctx.QueryName = "report"
	(*ctx.Query.GetInput())["json"] = `{"service":{"cv_action":"i"},"data":{"ck_d_format":""}}`
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err != nil || res == nil {
		t.Fatal(err)
	}
	row := (<-res.Result).(map[string]any)
	errMap := row["cv_error"].(map[string]any)
	if row["ck_id"] != nil || errMap["900"] == nil || len(http.urls) != 0 {
		t.Fatalf("row %#v urls %v", row, http.urls)
	}
}

func TestAccept(t *testing.T) {
	http := &fakeHTTP{}
	pl := pluginHTTP(t, http)
	ctx := plugin.NewContext()
	ctx.Action = plugin.SingleAction
	(*ctx.Query.GetInput())["json"] = `{"service":{"cv_action":"i"},"data":{"ck_d_format":"x","ck_report":"r","cl_online":"1"}}`
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err != nil || res == nil {
		t.Fatal(err)
	}
	row := (<-res.Result).(map[string]any)
	url := row["cv_url"].(string)
	if row["ck_id"] != "q1" || !strings.HasPrefix(url, "/rep") || !strings.Contains(http.urls[0], "/accept") || !strings.Contains(string(http.body), "reportId") {
		t.Fatalf("row %#v urls %v", row, http.urls)
	}
}

func TestDelete(t *testing.T) {
	http := &fakeHTTP{}
	pl := pluginHTTP(t, http)
	ctx := plugin.NewContext()
	ctx.Action = plugin.SingleAction
	(*ctx.Query.GetInput())["json"] = `{"service":{"cv_action":"d"},"data":{"ck_id":"q9"}}`
	if _, err := pl.BeforeQueryExecutePerform(&ctx); err != nil {
		t.Fatal(err)
	}
	if len(http.urls) != 1 || !strings.Contains(http.urls[0], "/queue-delete") || !strings.Contains(string(http.body), "q9") {
		t.Fatalf("urls %v body %s", http.urls, http.body)
	}
}

func TestNotify(t *testing.T) {
	http := &fakeHTTP{}
	pl := pluginHTTP(t, http)
	ctx := plugin.NewContext()
	ctx.Action = plugin.SingleAction
	ctx.QueryName = "notify"
	(*ctx.Query.GetInput())["json"] = `{"service":{"cv_action":"i"},"data":{"ck_d_format":"x","ck_report":"r","cl_online":"1"}}`
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err != nil || res != nil || len(http.urls) != 0 {
		t.Fatalf("res %v err %v urls %v", res, err, http.urls)
	}
}
