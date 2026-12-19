package cluster

import (
	"testing"

	"share"
)

func TestStartProcessWithoutPort(t *testing.T) {
	conf := share.NewConfig()
	if err := conf.LoadYamlString("server:\n  port: 8080\n"); err != nil {
		t.Fatal(err)
	}
	cfg := FromShare(conf)
	if cfg.Port != 0 {
		t.Fatalf("port %d", cfg.Port)
	}
	node, err := Start(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if node != nil || node.Listening() {
		t.Fatal("cluster started without port")
	}
}

func TestStartProcessDisabled(t *testing.T) {
	dir := t.TempDir()
	certs := writeCerts(t, dir)
	port := freePort(t)
	conf := share.NewConfig()
	yaml := "cluster:\n  enable: false\n  node: a\n  port: " + itoaPort(port) + "\n  cert: " + certs.cert + "\n  key: " + certs.key + "\n  ca: " + certs.ca + "\n"
	if err := conf.LoadYamlString(yaml); err != nil {
		t.Fatal(err)
	}
	cfg := FromShare(conf)
	if cfg.Enable {
		t.Fatal("enable")
	}
	node, err := Start(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if node != nil || node.Listening() {
		t.Fatal("cluster started with enable false")
	}
}

func TestStartProcessWithCerts(t *testing.T) {
	dir := t.TempDir()
	certs := writeCerts(t, dir)
	port := freePort(t)
	conf := share.NewConfig()
	yaml := "cluster:\n  enable: true\n  node: a\n  port: " + itoaPort(port) + "\n  cert: " + certs.cert + "\n  key: " + certs.key + "\n  ca: " + certs.ca + "\n"
	if err := conf.LoadYamlString(yaml); err != nil {
		t.Fatal(err)
	}
	cfg := FromShare(conf)
	cfg.Handle = Execute
	node, err := Start(cfg)
	if err != nil || node == nil || !node.Listening() {
		t.Fatalf("start: %v", err)
	}
	node.Stop()
	if node.Listening() {
		t.Fatal("still listening")
	}
}

func itoaPort(port int) string {
	if port == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for port > 0 {
		i--
		buf[i] = byte('0' + port%10)
		port /= 10
	}
	return string(buf[i:])
}
