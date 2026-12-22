package main

import (
	"share"
	"share/plugin"
	"strconv"
	"time"

	"github.com/google/uuid"
	"go.octolab.org/sequence"
)

var Plugin = plugin.NewNullInitContextPlugin("mock", NewContextPlugin)

type ContextPlugin struct {
	plugin.ContextPlugin
	name  string
	param *share.Config
}

// InitContext implements plugin.ContextPlugin.
func (c *ContextPlugin) InitContext(context *plugin.Context) (*share.Result, share.ProcessError) {
	plugin.DebugRequest(context, c.Name(), "InitContext")
	res := share.NewResult()
	switch context.QueryName {
	case "STREAM":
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
	case "SINGLE":
		context.Action = plugin.SingleAction
		go func() {
			m := make(map[string]any)
			m["msg"] = `single`
			m["uuid"] = uuid.New()
			m["date"] = time.Now()
			res.Result <- m
			close(res.Result)
		}()
	case "FILE":
		go func() {
			m := make(map[string]any)
			m[share.FILE_NAME_COLUMN] = `example.json`
			m[share.FILE_MIME_COLUMN] = share.JSON_CONTENT_TYPE
			m[share.FILE_DATA_COLUMN] = `{"test":123}`
			res.Result <- m
			close(res.Result)
		}()
	case "ERROR":
		res.Code = share.Error
		go func() {
			res.Result <- share.NewGateError(500, "Test error")
			close(res.Result)
		}()
	case "FAULT":
		return nil, share.NewProcessError(999, "Test error")
	case "DB_SINGLE":
		context.ProviderName = "mock_database"
		context.Action = plugin.SingleAction
		context.Query.SetBody("select 1, now(), '{}'::jsonb")
		return nil, nil
	case "DB_STREAM":
		context.ProviderName = "mock_database"
		context.Action = plugin.StreamAction
		context.Query.SetBody("select * from t_query")
		return nil, nil
	case "DB_PREPARE_QUERY":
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
	case "MOCK_AUTH":
		context.ProviderName = "mock_auth"
		context.Action = plugin.AuthAction
		context.Query.SetBody("")
		return nil, nil
	default:
		go func() {
			close(res.Result)
		}()
	}

	return res, nil
}

func NewContextPlugin(name string, param *share.Config) (plugin.ContextPlugin, error) {
	contextPlugin := ContextPlugin{
		ContextPlugin: plugin.NewNullContextPlugin(name, param),
		name:          name,
		param:         param,
	}
	return &contextPlugin, nil
}
