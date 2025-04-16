package plugin

import (
	value "share/value"
)

type PluginType int

const (
	ContextPluginType PluginType = iota
	DataPluginType
	ProviderPluginType
	EventPluginType
	SchedulerPluginType
)

type PluginInit interface {
	Name() string
	PluginType() PluginType
	InitContextPlugin(name string, param map[string]value.Value) (ContextPlugin, error)
	InitProviderPlugin(name string, param map[string]value.Value) (ProviderPlugin, error)
	InitDataPlugin(name string, param map[string]value.Value) (DataPlugin, error)
}
