package db

import (
	"context"
	"fmt"
	"share"
	"strings"
	"sync"
)

type DBType int

const (
	PostgresType DBType = iota
	OracleType
)

func (d DBType) String() string {
	switch d {
	case PostgresType:
		return "Postgres"
	case OracleType:
		return "Oracle"
	default:
		return "Unknown"
	}
}

func FromString(s string) DBType {
	switch s {
	case "postgres", "postgresql":
		return PostgresType
	case "oracle":
		return OracleType
	default:
		return -1
	}
}

type ResultConnection struct {
	Result   chan map[string]any
	Metadata map[string]any
}

type OptionHandler struct {
	IsStream      bool
	IsAutoRelease bool
}

func NewOptionHandler() OptionHandler {
	return OptionHandler{
		IsStream:      true,
		IsAutoRelease: false,
	}
}

type Connection interface {
	GetType() DBType
	StartTx() error
	HandleResultWithQuery(context.Context, Query, OptionHandler) (ResultConnection, error)
	Commit() error
	RollBack() error
	Close() error
	Release() error
}

type DataSource interface {
	GetType() DBType
	GetParam() *share.Config
	GetConnection() (Connection, error)
	Ping() bool
	HandleResultWithQuery(context.Context, Query, OptionHandler) (ResultConnection, error)
}

type DataSourceManager struct {
	sync.Mutex
	sync.Once
	dataSource map[string]DataSource
}

var globalDataSourceManager = DataSourceManager{
	dataSource: make(map[string]DataSource),
}

func GetDataSourceManager() *DataSourceManager {
	globalDataSourceManager.Lock()
	defer globalDataSourceManager.Unlock()
	return &globalDataSourceManager
}

func (d *DataSourceManager) GetDataSource(name string) (DataSource, error) {
	if name == "" {
		return nil, fmt.Errorf("%s", "Not found empty name data source")
	}
	d.Lock()
	if ds, ok := d.dataSource[name]; ok {
		d.Unlock()
		return ds, nil
	}
	if arr, ok := share.GetConfig().GetConfigArray("dataSource"); ok {
		for _, conf := range arr {
			if disable, ok := conf.GetBool("disable"); ok && disable {
				continue
			}
			if nameKey, ok := conf.GetString("name"); ok && strings.Compare(nameKey, name) == 0 {
				if typeDBString, ok := conf.GetString("type"); ok {
					d.Unlock()
					return d.AddDataSource(name, FromString(typeDBString), conf)
				}
			}
		}
	}
	return nil, fmt.Errorf("Not found data source %s", name)
}

func getPlugin(name string, typeDs DBType, param share.Config) (DataSource, error) {
	// This function should be implemented to get the plugin based on the name and type
	// For now, we will return nil and no error
	switch typeDs {
	case PostgresType:
		// Initialize Postgres plugin
		return NewPostgres(name, param)
	case OracleType:
		// Initialize Oracle plugin
		return nil, nil
	default:
		return nil, nil
	}
}

func (d *DataSourceManager) AddDataSource(name string, typeDs DBType, param share.Config) (DataSource, error) {
	d.Lock()
	defer d.Unlock()
	if ds, ok := d.dataSource[name]; ok {
		return ds, nil
	}
	ds, err := getPlugin(name, typeDs, param)
	if err != nil {
		return nil, err
	}
	d.dataSource[name] = ds
	return ds, nil
}

func NewResultConnection() ResultConnection {
	return ResultConnection{
		Result:   make(chan map[string]any),
		Metadata: make(map[string]any),
	}
}

func (r *ResultConnection) GetResultArray() (res []map[string]any) {
	res = make([]map[string]any, 0)
	for {
		val, ok := <-r.Result
		if !ok {
			break
		}
		res = append(res, val)
	}
	return
}

func (r *ResultConnection) GetFirst() (first map[string]any, ok bool) {
	first, ok = <-r.Result
	if ok {
		r.AsyncReadResult()
	}
	return
}

func (res *ResultConnection) AsyncReadResult() {
	go func() {
		for {
			_, ok := <-res.Result
			if !ok {
				break
			}
		}
	}()
}
