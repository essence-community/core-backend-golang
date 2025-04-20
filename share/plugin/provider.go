package plugin

import (
	"share"
)

type ProviderPlugin interface {
	Name() string
	Init(reload bool) error
	InitContext(context *Context) share.ProcessError
	ProcessStream(context *Context) (*share.Result, share.ProcessError)
	ProcessSingle(context *Context) (*share.Result, share.ProcessError)
	Destroy() error
}

type AuthProviderPlugin interface {
	Name() string
	IsMinAnswer() bool
	BeforeSessionInit(context *Context) error
	AfterSessionInit(context *Context) error
	Init(reload bool) error
	InitSessionStore(store SessionStore) error
	InitContext(context *Context) share.ProcessError
	ProcessAuth(context *Context) (*share.Session, share.ProcessError)
	ProcessStream(context *Context) (*share.Result, share.ProcessError)
	ProcessSingle(context *Context) (*share.Result, share.ProcessError)
	Destroy() error
}
