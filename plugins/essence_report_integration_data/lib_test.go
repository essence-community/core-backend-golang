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

type fakeHTTP struct{ urls []string }

func (f *fakeHTTP) Do(method, url string, body []byte) (int, []byte, error) {
	f.urls = append(f.urls, method+" "+url)
	return 200, []byte(`{"success":true,"ck_id":"q1","cv_status":"success"}`), nil
}

func pluginHTTP(t *testing.T, http poster) *DataPlugin {
	t.Helper()
	cfg := share.NewConfig()
	cfg.Set("urlReceiver", "http://recv")
	pl, err := NewPlugin("essence_report_integration", cfg)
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
	(*ctx.Query.GetInput())["json"] = `{"service":{"cv_action":"i"},"data":{}}`
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err != nil || res == nil {
		t.Fatal(err)
	}
	row := (<-res.Result).(map[string]any)
	errMap := row["cv_error"].(map[string]any)
	if row["ck_id"] != nil || errMap["900"] == nil || len(http.urls) != 0 {
		t.Fatalf("%#v %v", row, http.urls)
	}
}

func TestExecute(t *testing.T) {
	http := &fakeHTTP{}
	pl := pluginHTTP(t, http)
	ctx := plugin.NewContext()
	ctx.Action = plugin.SingleAction
	(*ctx.Query.GetInput())["json"] = `{"service":{"cv_action":"i"},"data":{"ck_d_format":"pdf","ck_report":"r","cl_online":"1"}}`
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err != nil || res == nil {
		t.Fatal(err)
	}
	row := (<-res.Result).(map[string]any)
	if row["ck_id"] != "q1" || len(http.urls) != 1 || !strings.Contains(http.urls[0], "/execute") {
		t.Fatalf("%#v %v", row, http.urls)
	}
}

func TestEmptyJSON(t *testing.T) {
	http := &fakeHTTP{}
	pl := pluginHTTP(t, http)
	ctx := plugin.NewContext()
	ctx.Action = plugin.SingleAction
	res, err := pl.BeforeQueryExecutePerform(&ctx)
	if err != nil || res != nil || len(http.urls) != 0 {
		t.Fatalf("res %v err %v urls %v", res, err, http.urls)
	}
}
