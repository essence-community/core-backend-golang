package plugin

import (
	"share"
	"share/db"
)

type DataPlugin interface {
	Name() string
	Init(reload bool) error
	Destroy() error
	BeforeInitQueryPerform(
		context Context, query db.Query,
	) (share.Result, error)
	AfterInitQueryPerform(
		context Context, query db.Query,
	) (share.Result, error)
	BeforeQueryExecutePerform(
		context Context, query db.Query,
	) (share.Result, error)
	AfterQueryExecutePerform(
		context Context,
		result share.Result,
	) (share.Result, error)
	BeforeSession(
		context Context,
	) (share.Result, error)
	HandleError(
		context Context,
		err error,
	) (share.Result, error)
}
