package pg

import (
	"fmt"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"share/utils"
	"slices"
)

type ContextOnlinePlugin struct {
	name       string
	param      *share.Config
	dataSource db.DataSource
}

func (c *ContextOnlinePlugin) findQuery(context *plugin.Context) (res *share.Result, data *utils.ValueMap, err share.ProcessError) {
	query := db.NewQuery(FIND_QUERY_SQL)
	input := (*query.GetInput())
	input["id"] = context.QueryName
	first, ok, e := c.dataSource.HandleSingleWithQuery(context.Ctx, query, db.NewOptionHandler())
	if e != nil || !ok {
		err = error_gate.NOTFOUND_QUERY
		return
	}
	data = utils.NewValueMapDisabledFormattedWithAnyData(first)
	res, err = c.initQuery(data, context)

	return
}

func (c *ContextOnlinePlugin) initQuery(data *utils.ValueMap, context *plugin.Context) (res *share.Result, err share.ProcessError) {
	return c.initQueryWith(data, context, c.findQueryAction)
}

func (c *ContextOnlinePlugin) initQueryWith(data *utils.ValueMap, context *plugin.Context, actions func(*plugin.Context) []string) (res *share.Result, err share.ProcessError) {
	accessStr, _ := data.GetString("cr_access")
	access := AccessTypeFromString(accessStr)
	if context.Session == nil && access != FreeAccessType {
		err = error_gate.REQUIRED_AUTH
		return
	} else if access == FreeAccessType {
		context.Query.SetIsNeedSession(false)
	}
	if provider, ok := data.GetString("ck_provider"); ok && provider != "" {
		context.ProviderName = provider
	} else {
		err = error_gate.NOTFOUND_QUERY
		return
	}
	if val, ok := data.GetString("cn_action"); ok && val != "" {
		if context.Session == nil || !slices.Contains(context.Session.Action, val) {
			res = assessDeniedRes()
			return
		}
	}
	if access == PoSessionAccessType {
		isDenied := true
		for _, val := range actions(context) {
			if slices.Contains(context.Session.Action, val) {
				isDenied = false
				break
			}
		}
		if isDenied {
			res = assessDeniedRes()
			return
		}
	}
	queryStr, _ := data.GetString("cc_query")
	context.Query.SetBody(queryStr)
	if context.Action == plugin.AuthAction || context.Action == plugin.UnknownAction {
		action, _ := data.GetString("cr_type")
		context.Action = plugin.FromStringAction(action)
	}

	return
}

func (c *ContextOnlinePlugin) findQueryAction(context *plugin.Context) (res []string) {
	res = make([]string, 0)
	query := db.NewQuery(FIND_QUERY_ACTION_SQL)
	input := (*query.GetInput())
	input["id"] = context.Params["page_object"]
	arr, e := c.dataSource.HandleArrayWithQuery(context.Ctx, query, db.NewOptionHandler())
	if e != nil {
		return
	}
	for _, val := range arr {
		res = append(res, fmt.Sprint(val["cn_action"]))
	}
	return
}

func (c *ContextOnlinePlugin) findModify(context *plugin.Context) (res *share.Result, data *utils.ValueMap, err share.ProcessError) {
	query := db.NewQuery(FIND_MODIFY_SQL)
	input := (*query.GetInput())
	input["id"] = context.Params["page_object"]
	first, ok, e := c.dataSource.HandleSingleWithQuery(context.Ctx, query, db.NewOptionHandler())
	if e != nil || !ok {
		err = error_gate.NOTFOUND_QUERY
		return
	}
	data = utils.NewValueMapDisabledFormattedWithAnyData(first)
	res, err = c.initModify(data, context)

	return
}

func (c *ContextOnlinePlugin) initModify(data *utils.ValueMap, context *plugin.Context) (res *share.Result, err share.ProcessError) {
	return c.initModifyWith(data, context, c.findModifyAction)
}

func (c *ContextOnlinePlugin) initModifyWith(data *utils.ValueMap, context *plugin.Context, actions func(*plugin.Context) []string) (res *share.Result, err share.ProcessError) {
	if context.Session == nil {
		err = error_gate.REQUIRED_AUTH
		return
	}
	if provider, ok := data.GetString("ck_provider"); ok {
		context.ProviderName = provider
	} else {
		err = error_gate.NOTFOUND_QUERY
		return
	}

	isDenied := true
	for _, val := range actions(context) {
		if slices.Contains(context.Session.Action, val) {
			isDenied = false
			break
		}
	}
	if isDenied {
		res = assessDeniedRes()
		return
	}
	queryStr, _ := data.GetString("cc_query")
	context.Query.SetBody(queryStr)
	context.Query.SetIsModifyMacro(true)
	if context.Action == plugin.AuthAction || context.Action == plugin.UnknownAction {
		context.Action = plugin.SingleAction
	}

	return
}

func (c *ContextOnlinePlugin) findModifyAction(context *plugin.Context) (res []string) {
	res = make([]string, 0)
	query := db.NewQuery(FIND_MODIFY_ACTION_SQL)
	input := (*query.GetInput())
	input["id"] = context.Params["page_object"]
	arr, e := c.dataSource.HandleArrayWithQuery(context.Ctx, query, db.NewOptionHandler())
	if e != nil {
		return
	}
	for _, val := range arr {
		res = append(res, fmt.Sprint(val["cn_action"]))
	}
	return
}

func assessDeniedRes() (res *share.Result) {
	res = share.NewSingleResultWithData(ASSESS_DENIED)
	return
}

func (c *ContextOnlinePlugin) findPageOnlyObject(context *plugin.Context) (res *share.Result, err share.ProcessError) {
	params := utils.NewValueMapDisabledFormattedWithAnyData(context.Params)
	pageId, exist := params.GetString("json.filter.page_id")
	if !exist {
		res = assessDeniedRes()
		return
	}
	object, err := c.findPage(context, pageId)
	if err != nil {
		return
	}
	res = share.NewSingleResultWithData(object.Json.Children)
	return
}

func (c *ContextOnlinePlugin) findPageAll(context *plugin.Context) (res *share.Result, err share.ProcessError) {
	params := utils.NewValueMapDisabledFormattedWithAnyData(context.Params)
	pageId, exist := params.GetString("json.filter.page_id")
	if !exist {
		res = assessDeniedRes()
		return
	}
	object, err := c.findPage(context, pageId)
	if err != nil {
		return
	}
	res = share.NewSingleResultWithData(object.Json)
	return
}

func (c *ContextOnlinePlugin) loadPage(context *plugin.Context, pageId string) (map[string]any, share.ProcessError) {
	query := db.NewQuery(FIND_PAGE_SQL)
	input := (*query.GetInput())
	input["id"] = pageId
	arr, exist, e := c.dataSource.HandleSingleWithQuery(context.Ctx, query, db.NewOptionHandler())
	if e != nil || !exist {
		return nil, nil
	}
	return arr, nil
}

func (c *ContextOnlinePlugin) findPage(context *plugin.Context, pageId string) (res *PageObject, err share.ProcessError) {
	arr, err := c.loadPage(context, pageId)
	if arr == nil || err != nil {
		return nil, err
	}
	res = finishPage(context, arr)
	return
}

func finishPage(context *plugin.Context, row map[string]any) *PageObject {
	data := utils.NewValueMapDisabledFormattedWithAnyData(row)
	pageObject := PageObject{}
	data.GetValueToAny("", &pageObject)
	if slices.Contains(context.Session.Action, pageObject.Action) {
		return nil
	}
	return &pageObject
}

// Destroy implements plugin.ContextPlugin.
func (c *ContextOnlinePlugin) Destroy() error {
	return nil
}

// HandleResult implements plugin.ContextPlugin.
func (c *ContextOnlinePlugin) HandleResult(res *share.Result) (*share.Result, share.ProcessError) {
	return nil, nil
}

// Init implements plugin.ContextPlugin.
func (c *ContextOnlinePlugin) Init(reload bool) error {
	return nil
}

// InitContext implements plugin.ContextPlugin.
func (c *ContextOnlinePlugin) InitContext(context *plugin.Context) (res *share.Result, err share.ProcessError) {
	if context.QueryName == "" {
		return nil, error_gate.NOTFOUND_QUERY
	}
	switch context.QueryName {
	case GET_PAGE_2_QUERY:
		res, err = c.findPageAll(context)
	case GET_PAGE_QUERY:
		res, err = c.findPageOnlyObject(context)
	case MODIFY_QUERY:
		res, _, err = c.findModify(context)
	default:
		res, _, err = c.findQuery(context)
	}
	return
}

// Name implements plugin.ContextPlugin.
func (c *ContextOnlinePlugin) Name() string {
	return c.name
}

func NewOnlineContextPlugin(name string, param *share.Config, dataSource db.DataSource) (plugin.ContextPlugin, error) {
	contextPlugin := &ContextOnlinePlugin{
		name:       name,
		param:      param,
		dataSource: dataSource,
	}
	return contextPlugin, nil
}
