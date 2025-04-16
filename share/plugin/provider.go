package plugin

import (
	"share"
	"share/db"
)

type ProviderPlugin interface {
	Name() string
	Init(reload bool) error
	InitContext(context Context, query db.Query) error
	ProcessStream(context Context, query db.Query) (share.Result, error)
	ProcessSingle(context Context, query db.Query) (share.Result, error)
	Destroy() error
}
