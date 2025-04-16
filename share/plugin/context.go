package plugin

import (
	"share"
	"share/db"

	"github.com/google/uuid"
)

type ResultContextType int

const (
	BreakResult ResultContextType = iota
	InitContext
)

type ResultContext struct {
	Type            ResultContextType
	Result          *share.Result
	Context         *Context
	ResponseHeaders *map[string]string
}

type ContextPlugin interface {
	Name() string
	Init(Context) (ResultContext, error)
	HandleResult(share.Result) (share.Result, error)
}

type Context struct {
	RequestID       uuid.UUID              `json:"request_id"`
	Params          map[string]interface{} `json:"params"`
	RequestHeaders  map[string]string      `json:"headers"`
	Metadata        map[string]interface{} `json:"metadata"`
	ResponseHeaders map[string]string      `json:"response_headers"`
	QueryParams     map[string]string      `json:"query_params"`
	Method          string                 `json:"method"`
	QueryName       string                 `json:"query_name"`
	ProviderName    string                 `json:"provider_name"`
	ContextPlugin   ContextPlugin
	Query           db.Query
}
