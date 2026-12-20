package pg

import (
	"encoding/json"
	"fmt"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"share/utils"
	"slices"
)

const anonymousAction = "99999"

// findPages отдаёт страницу по версии API: 1 и 2 — children, 3 — вся страница
func (c *ContextOnlinePlugin) findPages(context *plugin.Context, version string) (*share.Result, share.ProcessError) {
	return c.findPagesWith(context, version, c.findPage)
}

// findPages для кэша читает страницу из снимка
func (c *ContextCachePlugin) findPages(context *plugin.Context, version string) (*share.Result, share.ProcessError) {
	return c.ContextOnlinePlugin.findPagesWith(context, version, c.findPage)
}

// findPagesWith ищет страницу и проверяет право просмотра
func (c *ContextOnlinePlugin) findPagesWith(context *plugin.Context, version string, load func(*plugin.Context, string) (*PageObject, share.ProcessError)) (*share.Result, share.ProcessError) {
	params := requestMap(context)
	if !hasJSON(context) {
		return assessDeniedRes(), nil
	}
	pageKey := "json.filter.ck_page"
	if version == "2" {
		pageKey = "json.filter.ck_parent"
	}
	pageId, ok := params.GetString(pageKey)
	if !ok || pageId == "" {
		if version == "2" {
			return share.NewArrayResultWithData([]any{}), nil
		}
		return assessDeniedRes(), nil
	}
	page, err := load(context, pageId)
	if err != nil {
		return nil, err
	}
	if page == nil {
		if version == "2" {
			return share.NewArrayResultWithData([]any{}), nil
		}
		return assessDeniedRes(), nil
	}
	if res, err := pageAccess(context, page.Action); res != nil || err != nil {
		return res, err
	}
	if version == "3" {
		return share.NewArrayResultWithData([]any{map[string]any{
			"children":     page.Json.Children,
			"global_value": page.Json.GlobalValue,
			"route":        page.Json.Route,
		}}), nil
	}
	children := make([]any, 0, len(page.Json.Children))
	for _, child := range page.Json.Children {
		children = append(children, child)
	}
	return share.NewArrayResultWithData(children), nil
}

// findObjectPage возвращает JSON объекта страницы после проверки права просмотра
func (c *ContextOnlinePlugin) findObjectPage(context *plugin.Context) (*share.Result, share.ProcessError) {
	params := requestMap(context)
	id, ok := params.GetString("json.filter.ck_page_object")
	if !ok || id == "" {
		return assessDeniedRes(), nil
	}
	query := db.NewQuery(PAGE_OBJECT_SQL)
	(*query.GetInput())["id"] = id
	row, exist, e := c.dataSource.HandleSingleWithQuery(context.Ctx, query, db.NewOptionHandler())
	if e != nil {
		return nil, error_gate.PLUGIN_ERROR
	}
	if !exist {
		return assessDeniedRes(), nil
	}
	if res, err := pageAccess(context, actionValue(row["cn_action"])); res != nil || err != nil {
		return res, err
	}
	return share.NewArrayResultWithData(pageObjectJSON(row["json"])), nil
}

// resetMetaCache перечитывает метаданные контекста по запросу MetaResetCache
func resetMetaCache(context *plugin.Context, init func(bool) error) (*share.Result, share.ProcessError) {
	if context.Session == nil {
		return nil, error_gate.REQUIRED_AUTH
	}
	if err := init(true); err != nil {
		return nil, error_gate.PLUGIN_ERROR
	}
	return share.NewArrayResultWithData([]any{map[string]any{"ck_id": "", "cv_error": nil}}), nil
}

// modifyDefaultDepartment записывает подразделение и часовой пояс в данные пользователя и сессии
func modifyDefaultDepartment(context *plugin.Context) (*share.Result, share.ProcessError) {
	if context.Session == nil {
		return nil, error_gate.REQUIRED_AUTH
	}
	params := requestMap(context)
	if !hasJSON(context) {
		return assessDeniedRes(), nil
	}
	dept, ok := params.GetString("json.data.ck_dept")
	if !ok || dept == "" {
		return assessDeniedRes(), nil
	}
	tz, ok := params.GetString("json.data.cv_timezone")
	if !ok || tz == "" {
		tz = "+03:00"
	}
	if context.SessionStore != nil {
		user, found := context.SessionStore.LoadUser(context.Session.Id, context.Session.Provider)
		if !found {
			return nil, error_gate.REQUIRED_AUTH
		}
		if user == nil {
			user = map[string]any{}
		}
		user["ck_dept"] = dept
		user["cv_timezone"] = tz
		context.SessionStore.SaveUser(context.Session.Id, context.Session.Provider, context.Session.Login, user)
	}
	if context.Session.Data == nil {
		context.Session.Data = map[string]any{}
	}
	context.Session.Data["ck_dept"] = dept
	context.Session.Data["cv_timezone"] = tz
	context.Session.IsNew = true
	if context.SessionStore != nil {
		context.SessionStore.SaveSession(context.Session)
	}
	return share.NewArrayResultWithData([]any{map[string]any{"ck_id": dept, "cv_error": nil}}), nil
}

// pageAccess проверяет cn_action страницы или объекта по действиям сессии
func pageAccess(context *plugin.Context, action string) (*share.Result, share.ProcessError) {
	if action != "" && action != "0" && (action == anonymousAction || (context.Session != nil && slices.Contains(context.Session.Action, action))) {
		return nil, nil
	}
	if context.Session == nil {
		return nil, error_gate.REQUIRED_AUTH
	}
	return assessDeniedRes(), nil
}

// pageObjectJSON приводит json объекта страницы к массиву, как в CorePGContext
func pageObjectJSON(raw any) []any {
	switch v := raw.(type) {
	case []any:
		return v
	case map[string]any:
		return []any{v}
	case string:
		var obj any
		if json.Unmarshal([]byte(v), &obj) == nil {
			return pageObjectJSON(obj)
		}
	case []byte:
		var obj any
		if json.Unmarshal(v, &obj) == nil {
			return pageObjectJSON(obj)
		}
	}
	return []any{}
}

// requestMap собирает параметры запроса и разбирает строковый json
func requestMap(context *plugin.Context) *utils.ValueMap {
	params := context.Params
	if params == nil {
		params = map[string]any{}
	}
	vm := utils.NewValueMapDisabledFormattedWithAnyData(params)
	if _, ok := vm.Get("json.filter"); ok {
		return vm
	}
	if nested, ok := vm.Get("json.json"); ok && nested != nil {
		return utils.NewValueMapDisabledFormattedWithAnyData(map[string]any{"json": nested})
	}
	return vm
}

// hasJSON проверяет, что в запросе передан параметр json
func hasJSON(context *plugin.Context) bool {
	if context.Params == nil {
		return false
	}
	raw, ok := context.Params["json"]
	if !ok || raw == nil {
		return false
	}
	if s, isStr := raw.(string); isStr && s == "" {
		return false
	}
	return true
}

// actionValue приводит cn_action к строке для сравнения с действиями сессии
func actionValue(v any) string {
	if v == nil {
		return ""
	}
	s := fmt.Sprint(v)
	if s == "<nil>" {
		return ""
	}
	return s
}
