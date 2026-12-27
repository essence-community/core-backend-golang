package db

import (
	"fmt"
	"share"
	"testing"
	"time"
)

func TestDataSourceRejectsEmptyOracle(t *testing.T) {
	if err := share.GetConfig().LoadYamlString(`
dataSource:
  - name: oracle-no-cs
    type: oracle
  - name: ds-unknown
    type: mysql
`); err != nil {
		t.Fatal(err)
	}
	m := &DataSourceManager{dataSource: map[string]DataSource{}}

	ds, err := m.GetDataSource("ds-unknown")
	if err == nil || ds != nil {
		t.Fatalf("unknown type ds %v err %v", ds, err)
	}
	ds, err = m.GetDataSource("ds-unknown")
	if err == nil || ds != nil {
		t.Fatalf("repeat unknown ds %v err %v", ds, err)
	}
	if _, ok := m.dataSource["ds-unknown"]; ok {
		t.Fatal("unknown type stored")
	}

	ds, err = m.GetDataSource("oracle-no-cs")
	if err == nil || ds != nil {
		t.Fatalf("missing connectString ds %v err %v", ds, err)
	}
	ds, err = m.GetDataSource("oracle-no-cs")
	if err == nil || ds != nil {
		t.Fatalf("repeat missing connectString ds %v err %v", ds, err)
	}
	if _, ok := m.dataSource["oracle-no-cs"]; ok {
		t.Fatal("empty oracle stored")
	}
}

func TestOracleSettings(t *testing.T) {
	def := share.NewConfig()
	def.Set("connectString", "db:1521/svc")
	got, err := oracleSettingsFrom(def)
	if err != nil {
		t.Fatal(err)
	}
	if got.poolMax != 5 || got.poolMin != 0 || got.queryTimeout != 0 {
		t.Fatalf("defaults %+v", got)
	}

	cfg := share.NewConfig()
	cfg.Set("connectString", "db:1521/svc")
	cfg.Set("poolMax", 8)
	cfg.Set("poolMin", 1)
	cfg.Set("queryTimeout", 3)
	got, err = oracleSettingsFrom(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got.poolMax != 8 || got.poolMin != 1 || got.queryTimeout != 3*time.Second {
		t.Fatalf("configured %+v", got)
	}

	emptyTimeout := share.NewConfig()
	emptyTimeout.Set("connectString", "db:1521/svc")
	emptyTimeout.Set("queryTimeout", "")
	got, err = oracleSettingsFrom(emptyTimeout)
	if err != nil {
		t.Fatal(err)
	}
	if got.queryTimeout != 0 {
		t.Fatalf("empty queryTimeout %+v", got)
	}

	hourTimeout := share.NewConfig()
	hourTimeout.Set("connectString", "db:1521/svc")
	hourTimeout.Set("queryTimeout", "1h")
	got, err = oracleSettingsFrom(hourTimeout)
	if err != nil {
		t.Fatal(err)
	}
	if got.queryTimeout != time.Hour {
		t.Fatalf("duration queryTimeout %+v", got)
	}

	empty := share.NewConfig()
	if _, err = oracleSettingsFrom(empty); err == nil {
		t.Fatal("empty connectString")
	}
}

func TestIsORA04061(t *testing.T) {
	if isORA04061(nil) {
		t.Fatal("nil")
	}
	if isORA04061(fmt.Errorf("ORA-00942")) {
		t.Fatal("other ora")
	}
	if !isORA04061(fmt.Errorf("ORA-04061: existing state of package has been discarded")) {
		t.Fatal("04061")
	}
}

func TestOracleBindSkipsComment(t *testing.T) {
	q := NewQuery("select :id from t /* :id */ -- :id")
	(*q.GetInput())["id"] = "a"
	body, args := bindParams(q, ":")
	if body != "select :1 from t /* :id */ -- :id" {
		t.Fatalf("body %q", body)
	}
	if len(args) != 1 || args[0] != "a" {
		t.Fatalf("args %#v", args)
	}
}
