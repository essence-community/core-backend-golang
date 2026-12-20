package pg

import (
	"encoding/json"
	"fmt"
	"regexp"
	"share"
	"share/db"
	"share/error_gate"
	"share/plugin"
	"share/utils"
	"strings"
)

const (
	defaultHeaderPrefix = "ESSENCE-"
	jsContentType       = "application/javascript"
)

// символы имени HTTP-заголовка, которые в ключе настройки заменяются на подчёркивание
var headerSymbol = regexp.MustCompile("[`~/\\.\\\\\\!\\-#%\\?&\\^\\(\\)\\[\\]\\;\\:\"\\'\\+\\*]+")

// isSysSettingsQuery проверяет, что имя запроса — выдача системных настроек
func (c *ContextOnlinePlugin) isSysSettingsQuery(name string) bool {
	want := GET_SYS_SETTINGS_QUERY
	if c.param != nil {
		if s, ok := c.param.GetString("getSysSettings"); ok && s != "" {
			want = strings.ToUpper(s)
		}
	}
	return name == want
}

// headerPrefix возвращает префикс заголовков, которые попадают в настройки
func (c *ContextOnlinePlugin) headerPrefix() string {
	if c.param != nil {
		if s, ok := c.param.GetString("headerPrefixSetting"); ok && s != "" {
			return s
		}
	}
	return defaultHeaderPrefix
}

// loadSettings читает строки t_sys_setting из источника данных
func (c *ContextOnlinePlugin) loadSettings(context *plugin.Context) ([]map[string]any, error) {
	return c.dataSource.HandleArrayWithQuery(context.Ctx, db.NewQuery(SYS_SETTINGS_SQL_ALL), db.NewOptionHandler())
}

// getSetting собирает ответ MTGetSysSettings: строки настроек, версия шлюза и заголовки
func (c *ContextOnlinePlugin) getSetting(context *plugin.Context) (*share.Result, share.ProcessError) {
	rows, err := c.loadSettings(context)
	if err != nil {
		return nil, error_gate.PLUGIN_ERROR
	}
	return answerSettings(c.headerPrefix(), context, rows, true)
}

// loadSettings для кэша берёт снимок и перечитывает таблицу, если запрошен конкретный ck_id
func (c *ContextCachePlugin) loadSettings(context *plugin.Context) ([]map[string]any, error) {
	params := utils.NewValueMapDisabledFormattedWithAnyData(context.Params)
	if _, ok := params.GetString("json.filter.ck_id"); ok {
		rows, err := c.ContextOnlinePlugin.loadSettings(context)
		if err != nil {
			return nil, err
		}
		c.snapMu.Lock()
		c.ensureSnap()
		c.snap.settings = rows
		c.snapMu.Unlock()
		return rows, nil
	}
	c.snapMu.RLock()
	if c.snap != nil {
		out := make([]map[string]any, len(c.snap.settings))
		copy(out, c.snap.settings)
		c.snapMu.RUnlock()
		return out, nil
	}
	c.snapMu.RUnlock()
	return c.ContextOnlinePlugin.loadSettings(context)
}

// getSetting для кэша отдаёт настройки из снимка
func (c *ContextCachePlugin) getSetting(context *plugin.Context) (*share.Result, share.ProcessError) {
	rows, err := c.loadSettings(context)
	if err != nil {
		return nil, error_gate.PLUGIN_ERROR
	}
	return answerSettings(c.headerPrefix(), context, rows, false)
}

// answerSettings добавляет версию шлюза и заголовки, затем отдаёт JSON или window.SETTINGS
func answerSettings(prefix string, context *plugin.Context, rows []map[string]any, versionFirst bool) (*share.Result, share.ProcessError) {
	data := make([]any, 0, len(rows)+2)
	version, _ := share.GetConfig().GetString("server.AppVersion")
	versionRow := map[string]any{
		"ck_id":          "core_gate_version",
		"cv_description": "Версия шлюза",
		"cv_value":       version,
	}
	if versionFirst {
		data = append(data, versionRow)
		data = append(data, headerSettings(prefix, context)...)
	}
	for _, row := range rows {
		data = append(data, row)
	}
	if !versionFirst {
		data = append(data, versionRow)
		data = append(data, headerSettings(prefix, context)...)
	}

	params := utils.NewValueMapDisabledFormattedWithAnyData(context.Params)
	if js, ok := params.GetBool("js"); ok && js {
		raw, err := json.Marshal(data)
		if err != nil {
			return nil, error_gate.PLUGIN_ERROR
		}
		context.ResponseHeaders.Set("Content-Type", jsContentType)
		return share.NewArrayResultWithCodeAndData(share.Break, []any{"window.SETTINGS = " + string(raw) + ";"}), nil
	}

	maps := make([]map[string]any, 0, len(data))
	for _, item := range data {
		if row, ok := item.(map[string]any); ok {
			maps = append(maps, row)
		}
	}
	maps = utils.ApplyJSONSortFilter(maps, context.Params["json"])
	data = make([]any, 0, len(maps))
	for _, row := range maps {
		data = append(data, row)
	}

	if ckId, ok := params.GetString("json.filter.ck_id"); ok && ckId != "" {
		filtered := make([]any, 0)
		for _, item := range data {
			row, _ := item.(map[string]any)
			if fmt.Sprint(row["ck_id"]) == ckId {
				filtered = append(filtered, item)
			}
		}
		data = filtered
	}
	return share.NewArrayResultWithData(data), nil
}

// headerSettings превращает заголовки с заданным префиксом в строки настроек
func headerSettings(prefix string, context *plugin.Context) []any {
	out := make([]any, 0)
	upperPrefix := strings.ToUpper(prefix)
	for key, values := range context.RequestHeaders {
		if !strings.HasPrefix(strings.ToUpper(key), upperPrefix) {
			continue
		}
		var value any = ""
		if len(values) == 1 {
			value = values[0]
		} else if len(values) > 1 {
			value = values
		}
		name := key
		if len(key) >= len(prefix) {
			name = key[len(prefix):]
		}
		out = append(out, map[string]any{
			"ck_id":          "g_sys_header_" + headerSymbol.ReplaceAllString(name, "_"),
			"cv_description": "Header " + key,
			"cv_value":       value,
		})
	}
	return out
}
