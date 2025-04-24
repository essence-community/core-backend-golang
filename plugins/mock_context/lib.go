package main

import (
	"fmt"
	"share"
	"share/plugin"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.octolab.org/sequence"
)

type IPlugin struct{}

var Plugin = NewPluginInit()

// InitAuthProviderPlugin implements plugin.PluginInit.
func (p IPlugin) InitAuthProviderPlugin(name string, param *share.Config) (plugin.AuthProviderPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// InitContextPlugin implements plugin.PluginInit.
func (p IPlugin) InitContextPlugin(name string, param *share.Config) (plugin.ContextPlugin, error) {
	return NewContextPlugin(name, param)
}

// InitDataPlugin implements plugin.PluginInit.
func (p IPlugin) InitDataPlugin(name string, param *share.Config) (plugin.DataPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// InitProviderPlugin implements plugin.PluginInit.
func (p IPlugin) InitProviderPlugin(name string, param *share.Config) (plugin.ProviderPlugin, error) {
	return nil, fmt.Errorf("unimplemented %s", name)
}

// Name implements plugin.PluginInit.
func (p IPlugin) Name() string {
	return "mock"
}

// PluginType implements plugin.PluginInit.
func (p IPlugin) PluginType() plugin.PluginType {
	return plugin.ContextPluginType
}

func NewPluginInit() plugin.PluginInit {
	return IPlugin{}
}

type ContextPlugin struct {
	name  string
	param *share.Config
}

// Destroy implements plugin.ContextPlugin.
func (c *ContextPlugin) Destroy() error {
	return nil
}

// HandleResult implements plugin.ContextPlugin.
func (c *ContextPlugin) HandleResult(res *share.Result) (*share.Result, share.ProcessError) {
	return nil, nil
}

// Init implements plugin.ContextPlugin.
func (c *ContextPlugin) Init(reload bool) error {
	return nil
}

// InitContext implements plugin.ContextPlugin.
func (c *ContextPlugin) InitContext(context *plugin.Context) (*share.Result, share.ProcessError) {
	res := share.NewResult()
	switch strings.ToLower(context.QueryName) {
	case "stream":
		go func() {
			for i := range sequence.Simple(10) {
				m := make(map[string]any)
				m["msg"] = `stream_` + strconv.Itoa(i)
				m["uuid"] = uuid.New()
				m["date"] = time.Now()
				res.Result <- m
			}
			close(res.Result)
		}()
	case "single":
		context.Action = plugin.SingleAction
		go func() {
			m := make(map[string]any)
			m["msg"] = `single`
			m["uuid"] = uuid.New()
			m["date"] = time.Now()
			res.Result <- m
			close(res.Result)
		}()
	case "file":
		go func() {
			m := make(map[string]any)
			m[share.FILE_NAME_COLUMN] = `example.json`
			m[share.FILE_MIME_COLUMN] = share.JSON_CONTENT_TYPE
			m[share.FILE_DATA_COLUMN] = `{"test":123}`
			res.Result <- m
			close(res.Result)
		}()
	case "error":
		res.Code = share.Error
		go func() {
			res.Result <- share.NewGateError(500, "Test error")
			close(res.Result)
		}()
	case "fault":
		return nil, share.NewProcessError(999, "Test error")
	case "db_single":
		context.ProviderName = "mock_database"
		context.Action = plugin.SingleAction
		context.Query.SetBody("select 1, now(), '{}'::jsonb")
		return nil, nil
	case "db_stream":
		context.ProviderName = "mock_database"
		context.Action = plugin.StreamAction
		context.Query.SetBody("select * from t_query")
		return nil, nil
	case "db_prepare_query":
		context.ProviderName = "mock_database"
		context.Action = plugin.StreamAction
		context.Query.SetBody(`
select count(1) over() as jn_total_cnt, t.* 
from ( select * from t_query q
where &FILTER
/*##filter.ck_id*/
and q.ck_id = :json::jsonb#>>'{filter,ck_id}'
/*filter.ck_id##*/
order by &SORT
	) t
offset &OFFSET rows
 fetch first &FETCH rows only
`)
		return nil, nil
	case "mock_auth":
		context.ProviderName = "mock_auth"
		context.Action = plugin.AuthAction
		context.Query.SetBody("")
		return nil, nil
	default:
		go func() {
			close(res.Result)
		}()
	}

	return &res, nil
}

// Name implements plugin.ContextPlugin.
func (c *ContextPlugin) Name() string {
	return c.name
}

func NewContextPlugin(name string, param *share.Config) (plugin.ContextPlugin, error) {
	contextPlugin := ContextPlugin{
		name:  name,
		param: param,
	}
	return &contextPlugin, nil
}
