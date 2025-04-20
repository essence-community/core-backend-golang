package plugin

import (
	"context"
	"share"
	"share/db"
	"strings"
	"time"

	"github.com/google/uuid"
)

type ActionType int

const (
	StreamAction ActionType = iota
	SingleAction
	AuthAction
	UploadAction
	DownloadAction
	RawAction
)

func (a ActionType) String() string {
	switch a {
	case StreamAction:
		return "stream"
	case SingleAction:
		return "single"
	case AuthAction:
		return "auth"
	case UploadAction:
		return "upload"
	case DownloadAction:
		return "download"
	case RawAction:
		return "raw"
	default:
		return "unknown"
	}
}

func FromStringAction(s string) ActionType {
	switch s {
	case "stream", "streaming", "sql":
		return StreamAction
	case "single", "dml":
		return SingleAction
	case "auth":
		return AuthAction
	case "upload":
		return UploadAction
	case "download", "file":
		return DownloadAction
	case "raw", "getfile":
		return RawAction
	default:
		return StreamAction
	}
}

type ContextPlugin interface {
	Name() string
	Init(reload bool) error
	Destroy() error
	InitContext(*Context) (*share.Result, share.ProcessError)
	HandleResult(*share.Result) (*share.Result, share.ProcessError)
}

type Context struct {
	RequestID        uuid.UUID           `json:"request_id"`
	Params           map[string]any      `json:"params"`
	RequestHeaders   map[string][]string `json:"headers"`
	ResponseMetadata map[string]any      `json:"response_metadata"`
	ResponseHeaders  map[string][]string `json:"response_headers"`
	QueryParams      map[string]string   `json:"query_params"`
	Method           string              `json:"method"`
	QueryName        string              `json:"query_name"`
	ProviderName     string              `json:"provider_name"`
	Action           ActionType          `json:"action"`
	ResponseCode     int                 `json:"response_code"`
	Accepted         []string            `json:"accepted"`
	PluginName       []string            `json:"plugin_name"`
	SessionId        uuid.UUID           `json:"session_id"`
	StartRequest     time.Time           `json:"-"`
	ContextPlugin    ContextPlugin       `json:"-"`
	Query            db.Query            `json:"-"`
	Session          *share.Session      `json:"-"`
	SessionStore     SessionStore        `json:"-"`
	Ctx              context.Context     `json:"-"`
}

func NewContext() Context {
	RequestID := uuid.Nil
	if uuid, err := uuid.NewV7(); err == nil {
		RequestID = uuid
	}
	return Context{
		RequestID:        RequestID,
		StartRequest:     time.Now(),
		Params:           make(map[string]any),
		RequestHeaders:   make(map[string][]string),
		ResponseMetadata: make(map[string]any),
		ResponseHeaders:  make(map[string][]string),
		QueryParams:      make(map[string]string),
		Method:           "",
		QueryName:        "",
		ProviderName:     "",
		Action:           StreamAction,
		Accepted:         []string{"application/json"},
		PluginName:       make([]string, 0),
		ResponseCode:     200,
		ContextPlugin:    nil,
		Query:            db.NewQuery(""),
		Session:          nil,
		SessionId:        uuid.Nil,
		SessionStore:     nil,
		Ctx:              context.Background(),
	}
}

func (c *Context) InitQuery() {
	for key, val := range c.Params {
		if strings.HasPrefix(key, share.OUT_PARAM_PREFIX) {
			(*c.Query.GetOutput())[key[4:]] = val
		} else {
			(*c.Query.GetInput())[key] = val
		}
	}
	if c.Session != nil {
		for key, val := range c.Session.Data {
			(*c.Query.GetInput())[share.SESSION_PARAM_PREFIX+key] = val
		}
		for key, val := range c.Session.PrivateData {
			(*c.Query.GetInput())[share.SESSION_PARAM_PRIVATE_PREFIX+key] = val
		}
	}
	for key, val := range c.RequestHeaders {
		if len(val) == 1 {
			(*c.Query.GetInput())[share.HEADER_PARAM_PREFIX+key] = val[0]
		} else {
			(*c.Query.GetInput())[share.HEADER_PARAM_PREFIX+key] = val
		}
	}
}
