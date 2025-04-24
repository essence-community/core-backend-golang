package session

import (
	"share"
	"share/plugin"
)

func GetStore(plugin string, param *share.Config) (plugin.SessionStore, error) {
	switch plugin {
	case "database":
		return NewDataBaseStore(param)
	default:
		return NewInMemoryStore(), nil
	}
}
