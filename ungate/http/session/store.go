package session

import (
	"share"
	"share/plugin"
)

func GetStore(plugin string, param share.Config) plugin.SessionStore {
	switch plugin {
	default:
		return NewInMemoryStore()
	}
}
