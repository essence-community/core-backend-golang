package plugin

import (
	"share"
)

type DataPlugin interface {
	Name() string
	Init(reload bool) error
	Destroy() error
	BeforeInitQueryPerform(
		context *Context,
	) share.ProcessError
	AfterInitQueryPerform(
		context *Context,
	) share.ProcessError
	BeforeQueryExecutePerform(
		context *Context,
	) (*share.Result, share.ProcessError)
	AfterQueryExecutePerform(
		context *Context,
		result *share.Result,
	) (*share.Result, share.ProcessError)
	BeforeSession(context *Context) (*share.Session, share.ProcessError)
	HandleError(
		context *Context,
		err share.ProcessError,
	) (*share.Result, share.ProcessError)
}
