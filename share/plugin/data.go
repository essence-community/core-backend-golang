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

type NullDataPlugin struct {
	name  string
	param *share.Config
}

// AfterInitQueryPerform implements DataPlugin.
func (n *NullDataPlugin) AfterInitQueryPerform(context *Context) share.ProcessError {
	return nil
}

// AfterQueryExecutePerform implements DataPlugin.
func (n *NullDataPlugin) AfterQueryExecutePerform(context *Context, result *share.Result) (*share.Result, share.ProcessError) {
	return nil, nil
}

// BeforeInitQueryPerform implements DataPlugin.
func (n *NullDataPlugin) BeforeInitQueryPerform(context *Context) share.ProcessError {
	return nil
}

// BeforeQueryExecutePerform implements DataPlugin.
func (n *NullDataPlugin) BeforeQueryExecutePerform(context *Context) (*share.Result, share.ProcessError) {
	return nil, nil
}

// BeforeSession implements DataPlugin.
func (n *NullDataPlugin) BeforeSession(context *Context) (*share.Session, share.ProcessError) {
	return nil, nil
}

// Destroy implements DataPlugin.
func (n *NullDataPlugin) Destroy() error {
	return nil
}

// HandleError implements DataPlugin.
func (n *NullDataPlugin) HandleError(context *Context, err share.ProcessError) (*share.Result, share.ProcessError) {
	return nil, nil
}

// Init implements DataPlugin.
func (n *NullDataPlugin) Init(reload bool) error {
	return nil
}

// Name implements DataPlugin.
func (n *NullDataPlugin) Name() string {
	return n.name
}

func NewNullDataPlugin(name string, param *share.Config) DataPlugin {
	return &NullDataPlugin{
		name:  name,
		param: param,
	}
}
