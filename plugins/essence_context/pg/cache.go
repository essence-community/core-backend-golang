package pg

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"share/utils"
	"strings"
	"sync"
)

type ContextCachePlugin struct {
	*ContextOnlinePlugin
	snapMu sync.RWMutex // ponytail: one lock for the snapshot, split if reload stalls requests
	snap   *memSnap
}

type memSnap struct {
	queries    map[string]map[string]any
	pages      map[string]map[string]any
	modifies   map[string]map[string]any
	queryActs  map[string][]string
	modifyActs map[string][]string
	messages   []map[string]any
	settings   []map[string]any
	results    map[string][]any
}

func (c *ContextCachePlugin) queryRow(id string) (map[string]any, bool) {
	c.snapMu.RLock()
	defer c.snapMu.RUnlock()
	if c.snap == nil {
		return nil, false
	}
	row, ok := c.snap.queries[id]
	return row, ok
}

func (c *ContextCachePlugin) modifyRow(id string) (map[string]any, bool) {
	c.snapMu.RLock()
	defer c.snapMu.RUnlock()
	if c.snap == nil {
		return nil, false
	}
	row, ok := c.snap.modifies[id]
	return row, ok
}

func (c *ContextCachePlugin) pageRow(id string) (map[string]any, bool) {
	c.snapMu.RLock()
	defer c.snapMu.RUnlock()
	if c.snap == nil {
		return nil, false
	}
	row, ok := c.snap.pages[id]
	return row, ok
}

func (c *ContextCachePlugin) actionRow(id string, query bool) ([]string, bool) {
	c.snapMu.RLock()
	defer c.snapMu.RUnlock()
	if c.snap == nil {
		return nil, false
	}
	var src []string
	var ok bool
	if query {
		src, ok = c.snap.queryActs[id]
	} else {
		src, ok = c.snap.modifyActs[id]
	}
	if !ok {
		return nil, false
	}
	return append([]string{}, src...), true
}

func cachePaths(data *utils.ValueMap) []string {
	var paths []string
	for i := 0; ; i++ {
		s, ok := data.GetString(fmt.Sprintf("cv_cache_key_param[%d]", i))
		if !ok {
			break
		}
		paths = append(paths, s)
	}
	if len(paths) > 0 {
		return paths
	}
	if s, ok := data.GetStringArray("cv_cache_key_param"); ok {
		return s
	}
	return nil
}

func paramAt(params map[string]any, path string) any {
	var cur any = params
	for _, part := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return cur
}

func cacheKey(name string, params map[string]any, paths []string) string {
	vals := make([]any, len(paths))
	for i, path := range paths {
		vals[i] = paramAt(params, path)
	}
	buf, _ := json.Marshal(vals)
	sum := sha1.Sum(buf)
	return name + "_" + hex.EncodeToString(sum[:])
}

func (c *ContextCachePlugin) loadSnap(ctx context.Context) (*memSnap, error) {
	load := func(body string) ([]map[string]any, error) {
		return c.dataSource.HandleArrayWithQuery(ctx, db.NewQuery(body), db.NewOptionHandler())
	}
	settings, err := load(SYS_SETTINGS_SQL_ALL)
	if err != nil {
		return nil, err
	}
	pages, err := load(PAGE_SQL_ALL)
	if err != nil {
		return nil, err
	}
	queries, err := load(QUERY_SQL_ALL)
	if err != nil {
		return nil, err
	}
	queryActs, err := load(QUERY_ACTION_SQL_ALL)
	if err != nil {
		return nil, err
	}
	modifies, err := load(MODIFY_SQL_ALL)
	if err != nil {
		return nil, err
	}
	modifyActs, err := load(MODIFY_ACTION_SQL_ALL)
	if err != nil {
		return nil, err
	}
	messages, err := load(MESSAGE_SQL_ALL)
	if err != nil {
		return nil, err
	}
	snap := &memSnap{
		queries:    map[string]map[string]any{},
		pages:      map[string]map[string]any{},
		modifies:   map[string]map[string]any{},
		queryActs:  indexActs(queryActs),
		modifyActs: indexActs(modifyActs),
		messages:   messages,
		settings:   settings,
		results:    map[string][]any{},
	}
	for _, row := range queries {
		if id := rowID(row["ck_id"]); id != "" {
			snap.queries[id] = row
		}
	}
	for _, row := range pages {
		if id := rowID(row["ck_page"]); id != "" {
			snap.pages[id] = row
		}
		if url, ok := row["cv_url"].(string); ok && url != "" {
			snap.pages[url] = row
		}
	}
	for _, row := range modifies {
		if id := rowID(row["ck_id"]); id != "" {
			snap.modifies[id] = row
		}
	}
	return snap, nil
}

func rowID(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

func indexActs(rows []map[string]any) map[string][]string {
	out := map[string][]string{}
	for _, row := range rows {
		id := rowID(row["ck_id"])
		if id == "" {
			continue
		}
		out[id] = append(out[id], fmt.Sprint(row["cn_action"]))
	}
	return out
}

func (c *ContextCachePlugin) Destroy() error {
	return nil
}

func (c *ContextCachePlugin) HandleResult(res *share.Result) (*share.Result, share.ProcessError) {
	plugin.DebugPlugin(c.Name(), "HandleResult")
	if res == nil || res.Code != share.Success || res.Metadata == nil {
		return nil, nil
	}
	mode, _ := res.Metadata["cache"].(string)
	key, _ := res.Metadata["cache_key"].(string)
	if key == "" || (mode != "all" && mode != "back") {
		return nil, nil
	}
	rows := make([]any, 0)
	for val := range res.Result {
		rows = append(rows, val)
	}
	c.snapMu.Lock()
	if c.snap != nil {
		c.snap.results[key] = rows
	}
	c.snapMu.Unlock()
	return share.NewArrayResultWithData(rows), nil
}

func (c *ContextCachePlugin) Init(reload bool) error {
	plugin.DebugInit(c.Name(), reload)
	next, err := c.loadSnap(context.Background())
	if err != nil {
		return err
	}
	c.snapMu.Lock()
	c.snap = next
	c.snapMu.Unlock()
	return nil
}

func (c *ContextCachePlugin) findQuery(context *plugin.Context) (res *share.Result, data *utils.ValueMap, err share.ProcessError) {
	row, ok := c.queryRow(context.QueryName)
	if !ok {
		res, data, err = c.ContextOnlinePlugin.findQuery(context)
		if data != nil {
			c.saveQuery(context.QueryName, data)
			if err == nil && res == nil {
				c.markResultCache(data, context)
			}
		}
		return
	}
	data = utils.NewValueMapDisabledFormattedWithAnyData(row)
	res, err = c.initQueryWith(data, context, c.findQueryAction)
	if err != nil || res != nil {
		return
	}
	c.markResultCache(data, context)
	return
}

func (c *ContextCachePlugin) markResultCache(data *utils.ValueMap, context *plugin.Context) {
	mode, _ := data.GetString("cr_cache")
	paths := cachePaths(data)
	context.ResponseMetadata["cache"] = mode
	context.ResponseMetadata["cache_key_param"] = paths
	if mode == "all" || mode == "back" {
		context.ResponseMetadata["cache_key"] = cacheKey(context.QueryName, context.Params, paths)
	}
}

func (c *ContextCachePlugin) saveQuery(id string, data *utils.ValueMap) {
	row := map[string]any{"ck_id": id}
	for _, key := range []string{"ck_provider", "cc_query", "cr_access", "cr_type", "cr_cache", "cn_action"} {
		if s, ok := data.GetString(key); ok && s != "" {
			row[key] = s
		}
	}
	if paths := cachePaths(data); len(paths) > 0 {
		vals := make([]any, len(paths))
		for i, path := range paths {
			vals[i] = path
		}
		row["cv_cache_key_param"] = vals
	}
	c.snapMu.Lock()
	defer c.snapMu.Unlock()
	c.ensureSnap()
	c.snap.queries[id] = row
}

func (c *ContextCachePlugin) findQueryAction(context *plugin.Context) []string {
	id := fmt.Sprint(context.Params["page_object"])
	rows, ok := c.actionRow(id, true)
	if !ok {
		rows = c.ContextOnlinePlugin.findQueryAction(context)
		if len(rows) > 0 {
			c.saveActs(id, true, rows)
		}
	}
	return rows
}

func (c *ContextCachePlugin) findModify(context *plugin.Context) (res *share.Result, data *utils.ValueMap, err share.ProcessError) {
	id := fmt.Sprint(context.Params["page_object"])
	row, ok := c.modifyRow(id)
	if !ok {
		res, data, err = c.ContextOnlinePlugin.findModify(context)
		if data != nil {
			c.saveModify(id, data)
		}
		return
	}
	data = utils.NewValueMapDisabledFormattedWithAnyData(row)
	res, err = c.initModifyWith(data, context, c.findModifyAction)
	return
}

func (c *ContextCachePlugin) findModifyAction(context *plugin.Context) []string {
	id := fmt.Sprint(context.Params["page_object"])
	rows, ok := c.actionRow(id, false)
	if !ok {
		rows = c.ContextOnlinePlugin.findModifyAction(context)
		if len(rows) > 0 {
			c.saveActs(id, false, rows)
		}
	}
	return rows
}

func (c *ContextCachePlugin) findPage(context *plugin.Context, pageId string) (*PageObject, share.ProcessError) {
	row, ok := c.pageRow(pageId)
	if !ok {
		loaded, err := c.loadPage(context, pageId)
		if loaded == nil || err != nil {
			return nil, err
		}
		c.savePage(pageId, loaded)
		return finishPage(context, loaded), nil
	}
	return finishPage(context, row), nil
}

func (c *ContextCachePlugin) saveModify(id string, data *utils.ValueMap) {
	row := map[string]any{"ck_id": id}
	for _, key := range []string{"ck_provider", "cc_query", "cv_modify"} {
		if s, ok := data.GetString(key); ok && s != "" {
			row[key] = s
		}
	}
	c.snapMu.Lock()
	defer c.snapMu.Unlock()
	c.ensureSnap()
	c.snap.modifies[id] = row
}

func (c *ContextCachePlugin) savePage(id string, row map[string]any) {
	c.snapMu.Lock()
	defer c.snapMu.Unlock()
	c.ensureSnap()
	c.snap.pages[id] = row
	if url, ok := row["cv_url"].(string); ok && url != "" {
		c.snap.pages[url] = row
	}
}

func (c *ContextCachePlugin) saveActs(id string, query bool, rows []string) {
	c.snapMu.Lock()
	defer c.snapMu.Unlock()
	c.ensureSnap()
	copied := append([]string{}, rows...)
	if query {
		c.snap.queryActs[id] = copied
		return
	}
	c.snap.modifyActs[id] = copied
}

func (c *ContextCachePlugin) ensureSnap() {
	if c.snap != nil {
		return
	}
	c.snap = &memSnap{
		queries:    map[string]map[string]any{},
		pages:      map[string]map[string]any{},
		modifies:   map[string]map[string]any{},
		queryActs:  map[string][]string{},
		modifyActs: map[string][]string{},
		results:    map[string][]any{},
	}
}

func (c *ContextCachePlugin) findPageOnlyObject(context *plugin.Context) (res *share.Result, err share.ProcessError) {
	return c.findPages(context, "1")
}

func (c *ContextCachePlugin) findPageAll(context *plugin.Context) (res *share.Result, err share.ProcessError) {
	return c.findPages(context, "3")
}

func (c *ContextCachePlugin) InitContext(context *plugin.Context) (res *share.Result, err share.ProcessError) {
	plugin.DebugRequest(context, c.Name(), "InitContext")
	if context.QueryName == "" {
		return nil, error_gate.NOTFOUND_QUERY
	}
	if res = c.cachedResult(context); res != nil {
		return res, nil
	}
	switch context.QueryName {
	case GET_PAGE_2_QUERY:
		res, err = c.findPages(context, "3")
	case GET_PAGE_QUERY:
		res, err = c.findPages(context, "1")
	case GET_PAGE_OBJECTS_QUERY:
		res, err = c.findPages(context, "2")
	case GET_PAGE_OBJECT_QUERY:
		res, err = c.findObjectPage(context)
	case MODIFY_QUERY:
		res, _, err = c.findModify(context)
	case META_RESET_CACHE_QUERY:
		res, err = resetMetaCache(context, c.Init)
	case MODIFY_DEFAULT_DEPARTMENT_QUERY:
		res, err = modifyDefaultDepartment(context)
	case GET_SYS_SETTINGS_QUERY:
		res, err = c.getSetting(context)
	default:
		res, _, err = c.findQuery(context)
	}
	return
}

func (c *ContextCachePlugin) cachedResult(context *plugin.Context) *share.Result {
	switch context.QueryName {
	case GET_PAGE_2_QUERY, GET_SYS_SETTINGS_QUERY, GET_PAGE_QUERY, GET_PAGE_OBJECTS_QUERY, GET_PAGE_OBJECT_QUERY, MODIFY_QUERY, META_RESET_CACHE_QUERY, MODIFY_DEFAULT_DEPARTMENT_QUERY:
		return nil
	}
	row, ok := c.queryRow(context.QueryName)
	if !ok {
		return nil
	}
	mode := fmt.Sprint(row["cr_cache"])
	if mode != "all" && mode != "back" {
		return nil
	}
	paths := cachePaths(utils.NewValueMapDisabledFormattedWithAnyData(row))
	key := cacheKey(context.QueryName, context.Params, paths)
	c.snapMu.RLock()
	var rows []any
	if c.snap != nil {
		rows, ok = c.snap.results[key]
	}
	c.snapMu.RUnlock()
	if !ok {
		return nil
	}
	return share.NewArrayResultWithData(append([]any{}, rows...))
}

func (c *ContextCachePlugin) Name() string {
	return c.name
}

func NewCacheContextPlugin(name string, param *share.Config, dataSource db.DataSource) (plugin.ContextPlugin, error) {
	return &ContextCachePlugin{
		ContextOnlinePlugin: &ContextOnlinePlugin{
			name:       name,
			param:      param,
			dataSource: dataSource,
		},
	}, nil
}
