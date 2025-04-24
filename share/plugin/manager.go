package plugin

import (
	"share"
)

type PluginType int

const (
	ContextPluginType PluginType = iota
	DataPluginType
	ProviderPluginType
	AuthProviderPluginType
	EventPluginType
	SchedulerPluginType
)

func (p PluginType) String() string {
	switch p {
	case ContextPluginType:
		return "ContextPlugin"
	case DataPluginType:
		return "dataPlugin"
	case ProviderPluginType:
		return "ProviderPlugin"
	case AuthProviderPluginType:
		return "AuthProviderPlugin"
	case EventPluginType:
		return "EventPlugin"
	case SchedulerPluginType:
		return "SchedulerPlugin"
	default:
		return "unknown"
	}
}

type PluginInit interface {
	Name() string
	PluginType() PluginType
	InitContextPlugin(name string, param *share.Config) (ContextPlugin, error)
	InitProviderPlugin(name string, param *share.Config) (ProviderPlugin, error)
	InitAuthProviderPlugin(name string, param *share.Config) (AuthProviderPlugin, error)
	InitDataPlugin(name string, param *share.Config) (DataPlugin, error)
}
