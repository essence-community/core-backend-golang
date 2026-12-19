package cluster

import (
	"share"
	"time"
)

// Server — узел из списка кластера.
type Server struct {
	Name string
	Addr string
	Port int
}

// Config — параметры слушателя и исходящей сетки.
type Config struct {
	Enable  bool
	Node    string
	Port    int
	Cert    string
	Key     string
	CA      string
	Addr    string
	Servers []Server
	Retry   time.Duration
	Handle  func(query string, data []byte) ([]byte, error)
}

func (c Config) ready() bool {
	return c.Enable && c.Port > 0 && fileOK(c.Cert) && fileOK(c.Key) && fileOK(c.CA)
}

func (c Config) retry() time.Duration {
	if c.Retry > 0 {
		return c.Retry
	}
	return 15 * time.Second
}

func (c Config) selfAddr() string {
	if c.Addr == "" {
		return "127.0.0.1"
	}
	return c.Addr
}

// FromShare читает cluster.* из конфига процесса.
func FromShare(conf *share.Config) Config {
	var cfg Config
	cfg.Enable, _ = conf.GetBool("cluster.enable")
	cfg.Node, _ = conf.GetString("cluster.node")
	cfg.Port, _ = conf.GetInt("cluster.port")
	cfg.Cert, _ = conf.GetString("cluster.cert")
	cfg.Key, _ = conf.GetString("cluster.key")
	cfg.CA, _ = conf.GetString("cluster.ca")
	cfg.Addr, _ = conf.GetString("cluster.addr")
	if arr, ok := conf.GetConfigArray("cluster.servers"); ok {
		for _, item := range arr {
			var srv Server
			srv.Name, _ = item.GetString("name")
			srv.Addr, _ = item.GetString("addr")
			if srv.Addr == "" {
				srv.Addr, _ = item.GetString("ip")
			}
			srv.Port, _ = item.GetInt("port")
			if srv.Port == 0 {
				srv.Port = cfg.Port
			}
			if srv.Addr == "" {
				srv.Addr = "127.0.0.1"
			}
			cfg.Servers = append(cfg.Servers, srv)
		}
	}
	return cfg
}
