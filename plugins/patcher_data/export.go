package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"share/db"
	"strconv"
	"strings"
	"time"

	"embed"
)

//go:embed assets
var gradleFS embed.FS

type col struct{ name, kind, def string }

type rowSpec struct {
	tpl  string
	cols []col
}

type sqlFile struct{ b strings.Builder }

type exp struct {
	ctx   context.Context
	conn  db.Connection
	files map[string][]byte
}

const (
	changeHead = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n" +
		"<databaseChangeLog\n" +
		"  xmlns=\"http://www.liquibase.org/xml/ns/dbchangelog\"\n" +
		"  xmlns:xsi=\"http://www.w3.org/2001/XMLSchema-instance\"\n" +
		"  xsi:schemaLocation=\"http://www.liquibase.org/xml/ns/dbchangelog\n" +
		"         http://www.liquibase.org/xml/ns/dbchangelog/dbchangelog-3.1.xsd\">\n"
	locHead = "INSERT INTO s_mt.t_localization (ck_id, ck_d_lang, cr_namespace, cv_value, ck_user, ct_change)\n" +
		"select t.ck_id, t.ck_d_lang, t.cr_namespace, t.cv_value, t.ck_user, t.ct_change::timestamp from (\n"
	locSep  = "    union all\n"
	locTail = ") as t \n" +
		" join s_mt.t_d_lang dl\n" +
		" on t.ck_d_lang = dl.ck_id\n" +
		"on conflict on constraint cin_u_localization_1 do update set ck_id = excluded.ck_id, ck_d_lang = excluded.ck_d_lang, cr_namespace = excluded.cr_namespace, cv_value = excluded.cv_value, ck_user = excluded.ck_user, ct_change = excluded.ct_change;"
	wideSep = "        union all\n"
)

func buildZip(ctx context.Context, conn db.Connection, folder, dbName string, doc map[string]any) ([]byte, error) {
	e := &exp{ctx: ctx, conn: conn, files: map[string][]byte{}}
	if err := e.gradle(); err != nil {
		return nil, err
	}
	data, _ := doc["data"].(map[string]any)
	if data == nil {
		data = map[string]any{}
	}
	var err error
	switch folder {
	case "integr":
		err = e.integr(data)
	case "user":
		err = e.user(data)
	case "report":
		err = e.report(data)
	default:
		folder = "meta"
		err = e.meta(data)
	}
	if err != nil {
		return nil, err
	}
	addMD5(e.files, folder+"/")
	e.files["liquibase.properties"] = []byte("driver: org.postgresql.Driver\nurl: jdbc:postgresql://127.0.0.1:5432/" + dbName + "\nusername: s_su\npassword: s_su\n")
	e.files["db.changelog.xml"] = []byte(changeHead + "        <include file=\"./" + folder + "/" + folder + ".xml\" />\n</databaseChangeLog>")
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, body := range e.files {
		f, err := w.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err = f.Write(body); err != nil {
			return nil, err
		}
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (e *exp) gradle() error {
	return fs.WalkDir(gradleFS, "assets", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := gradleFS.ReadFile(path)
		if err != nil {
			return err
		}
		e.files[strings.TrimPrefix(path, "assets/")] = b
		return nil
	})
}

func (e *exp) q(key, param string, val any) ([]map[string]any, error) {
	query := db.NewQuery(patchSQL[key])
	query.SetIsNeedSession(false)
	(*query.GetInput())[param] = val
	return e.conn.HandleArrayWithQuery(e.ctx, query, db.NewOptionHandler())
}

func (e *exp) meta(data map[string]any) error {
	var include, includePage, includeQuery []string
	if v, ok := present(data, "cct_sys_setting"); ok {
		f, err := e.rows("SysSetting_meta", "meta/SysSetting", "meta/sqlSysSetting", "cct_sys_setting", v)
		if err != nil {
			return err
		}
		e.save("meta/SysSetting_meta.sql", f)
		include = append(include, inc("SysSetting_meta"))
	}
	if v, ok := present(data, "cct_message"); ok {
		f, err := e.rows("Message", "meta/Message", "meta/sqlMessage", "cct_message", v)
		if err != nil {
			return err
		}
		loc, err := e.q("meta/sqlLocalizationMessage", "cct_message", v)
		if err != nil {
			return err
		}
		f.b.WriteString(union(loc, "meta/LocalizationPage", locHead, locSep, locTail))
		e.save("meta/Message.sql", f)
		include = append(include, inc("Message"))
	}
	if v, ok := present(data, "cct_lang"); ok {
		langs, err := e.q("meta/sqlDLang", "cct_lang", v)
		if err != nil {
			return err
		}
		streams := map[string]*sqlFile{}
		for _, row := range langs {
			id := raw(row["ck_id"])
			f := newSQL("Localization_" + id)
			f.b.WriteString(render("meta/Lang", row))
			streams[id] = f
			include = append(include, inc("Localization_"+id))
		}
		locs, err := e.q("meta/sqlLocalization", "cct_lang", v)
		if err != nil {
			return err
		}
		for _, row := range locs {
			id := raw(row["ck_d_lang"])
			f := streams[id]
			if f == nil {
				return fmt.Errorf("нет языка %s", id)
			}
			f.b.WriteString(render("meta/Localization", row))
		}
		for id, f := range streams {
			e.save("meta/Localization_"+id+".sql", f)
		}
	}
	runQ := false
	var qids []any
	if v, ok := present(data, "cct_query"); ok {
		runQ = true
		qids = append(qids, asList(v)...)
	}
	if v, ok := present(data, "cct_page"); ok {
		list, err := e.q("meta/sqlPage", "cct_page", v)
		if err != nil {
			return err
		}
		pages := map[string]*sqlFile{}
		for _, row := range list {
			id := raw(row["ck_id"])
			f := newSQL("Page_" + id)
			if is2(row["cr_type"]) {
				fmt.Fprintf(&f.b, "select pkg_patcher.p_remove_page('%s');\n", id)
			}
			fmt.Fprintf(&f.b, "delete from s_mt.t_page_attr where ck_page='%s';\n", id)
			f.b.WriteString(render("meta/Page", row))
			pages[id] = f
			includePage = append(includePage, inc("Page_"+id))
		}
		steps := []struct{ sql, spec string }{
			{"meta/sqlPageAttr", "meta/PageAttr"},
			{"meta/sqlPageAction", "meta/PageAction"},
			{"meta/sqlPageVariable", "meta/PageVariable"},
			{"meta/sqlObject", "meta/MObject"},
			{"meta/sqlObjectAttr", "meta/ObjectAttr"},
			{"meta/sqlPageObject", "meta/PageObject"},
			{"meta/sqlPageObjectAttr", "meta/PageObjectAttr"},
			{"meta/sqlPageObjectMaster", "meta/PageObjectMaster"},
		}
		for _, s := range steps {
			if err = e.onto(pages, s.sql, s.spec, "ck_page", "cct_page", v); err != nil {
				return err
			}
		}
		if err = e.pageLoc(pages, v); err != nil {
			return err
		}
		more, err := e.q("meta/sqlQueryPage", "cct_page", v)
		if err != nil {
			return err
		}
		runQ = true
		for _, row := range more {
			qids = append(qids, row["ck_query"])
		}
		for id, f := range pages {
			e.save("meta/page/Page_"+id+".sql", f)
		}
	}
	if runQ {
		if qids == nil {
			qids = []any{}
		}
		prov, err := e.q("meta/sqlProvider", "cct_query", qids)
		if err != nil {
			return err
		}
		for _, row := range prov {
			id := raw(row["ck_id"])
			f := newSQL("Provider_" + id)
			f.b.WriteString(render("meta/Provider", row))
			e.save("meta/query/Provider_"+id+".sql", f)
			includeQuery = append(includeQuery, inc("Provider_"+id))
		}
		qs, err := e.q("meta/sqlQuery", "cct_query", qids)
		if err != nil {
			return err
		}
		for _, row := range qs {
			id := raw(row["ck_id"])
			f := newSQL(id)
			f.b.WriteString(render("meta/Query", row))
			e.save("meta/query/"+id+".sql", f)
			includeQuery = append(includeQuery, inc(id))
		}
	}
	if len(includeQuery) > 0 {
		e.files["meta/query/query.xml"] = []byte(changeXML(includeQuery))
		include = append(include, "        <include file=\"query/query.xml\" relativeToChangelogFile=\"true\" />\n")
	}
	if len(includePage) > 0 {
		e.files["meta/page/page.xml"] = []byte(changeXML(includePage))
		include = append(include, "        <include file=\"page/page.xml\" relativeToChangelogFile=\"true\" />\n")
	}
	e.files["meta/meta.xml"] = []byte(changeXML(include))
	return nil
}

func (e *exp) user(data map[string]any) error {
	var include []string
	if v, ok := present(data, "cct_info"); ok {
		f, err := e.rows("Info", "user/Info", "user/sqlInfo", "cct_info", v)
		if err != nil {
			return err
		}
		rows, err := e.q("user/sqlInfoAccount", "cct_info", v)
		if err != nil {
			return err
		}
		f.b.WriteString(union(rows, "user/AccountInfo",
			"INSERT INTO s_at.t_account_info (ck_id, ck_account, ck_d_info, cv_value, ck_user, ct_change)\n    select t.ck_id, t.ck_account, t.ck_d_info, t.cv_value, t.ck_user, t.ct_change::timestamp from (\n",
			wideSep, ") as t \n join s_at.t_account ac\n on t.ck_account = ac.ck_id\non conflict on constraint cin_u_account_info_1 do update set ck_id = excluded.ck_id, ck_account = excluded.ck_account, ck_d_info = excluded.ck_d_info, cv_value = excluded.cv_value, ck_user = excluded.ck_user, ct_change = excluded.ct_change;\n"))
		e.save("user/Info.sql", f)
		include = append(include, inc("Info"))
	}
	if v, ok := present(data, "cct_action"); ok {
		f, err := e.rows("Action", "user/Action", "user/sqlAction", "cct_action", v)
		if err != nil {
			return err
		}
		rows, err := e.q("user/sqlActionRole", "cct_action", v)
		if err != nil {
			return err
		}
		f.b.WriteString(union(rows, "user/RoleAction",
			"INSERT INTO s_at.t_role_action (ck_id, ck_action, ck_role, ck_user, ct_change)\n    select t.ck_id, t.ck_action, t.ck_role, t.ck_user, t.ct_change::timestamp from (",
			wideSep, ") as t \n join s_at.t_role r\n on t.ck_role = r.ck_id\non conflict on constraint cin_u_role_action_1 do update set ck_id = excluded.ck_id, ck_action = excluded.ck_action, ck_role = excluded.ck_role, ck_user = excluded.ck_user, ct_change = excluded.ct_change;\n"))
		e.save("user/Action.sql", f)
		include = append(include, inc("Action"))
	}
	if v, ok := present(data, "cct_role"); ok {
		f, err := e.rows("Role", "user/Role", "user/sqlRole", "cct_role", v)
		if err != nil {
			return err
		}
		rows, err := e.q("user/sqlRoleAction", "cct_role", v)
		if err != nil {
			return err
		}
		f.b.WriteString(union(rows, "user/RoleAction",
			"INSERT INTO s_at.t_role_action (ck_id, ck_action, ck_role, ck_user, ct_change)\n    select t.ck_id, t.ck_action, t.ck_role, t.ck_user, t.ct_change::timestamp from (",
			wideSep, ") as t \n join s_at.t_action ac\n on t.ck_action = ac.ck_id\non conflict on constraint cin_u_role_action_1 do update set ck_id = excluded.ck_id, ck_action = excluded.ck_action, ck_role = excluded.ck_role, ck_user = excluded.ck_user, ct_change = excluded.ct_change;\n"))
		rows, err = e.q("user/sqlRoleAccount", "cct_role", v)
		if err != nil {
			return err
		}
		f.b.WriteString(union(rows, "user/AccountRole",
			"INSERT INTO s_at.t_account_role (ck_id, ck_role, ck_account, ck_user, ct_change)\n    select t.ck_id, t.ck_role, t.ck_account, t.ck_user, t.ct_change::timestamp from (\n",
			wideSep, ") as t \n join s_at.t_account ac\n on t.ck_account = ac.ck_id\non conflict on constraint cin_u_account_role_1 do update set ck_id = excluded.ck_id, ck_account = excluded.ck_account, ck_role = excluded.ck_role, ck_user = excluded.ck_user, ct_change = excluded.ct_change;\n"))
		e.save("user/Role.sql", f)
		include = append(include, inc("Role"))
	}
	if v, ok := present(data, "cct_account"); ok {
		f, err := e.rows("Account", "user/Account", "user/sqlAccount", "cct_account", v)
		if err != nil {
			return err
		}
		rows, err := e.q("user/sqlAccountRole", "cct_account", v)
		if err != nil {
			return err
		}
		f.b.WriteString(union(rows, "user/AccountRole",
			"INSERT INTO s_at.t_account_role (ck_id, ck_role, ck_account, ck_user, ct_change)\n    select t.ck_id, t.ck_role, t.ck_account, t.ck_user, t.ct_change::timestamp from (\n",
			wideSep, ") as t \n join s_at.t_role r\n on t.ck_role = r.ck_id\non conflict on constraint cin_u_account_role_1 do update set ck_id = excluded.ck_id, ck_account = excluded.ck_account, ck_role = excluded.ck_role, ck_user = excluded.ck_user, ct_change = excluded.ct_change;\n"))
		rows, err = e.q("user/sqlAccountInfo", "cct_account", v)
		if err != nil {
			return err
		}
		f.b.WriteString(union(rows, "user/AccountInfo",
			"INSERT INTO s_at.t_account_info (ck_id, ck_account, ck_d_info, cv_value, ck_user, ct_change)\n    select t.ck_id, t.ck_account, t.ck_d_info, t.cv_value, t.ck_user, t.ct_change::timestamp from (\n",
			wideSep, ") as t \n join s_at.t_d_info inf\n on t.ck_d_info = inf.ck_id\non conflict on constraint cin_u_account_info_1 do update set ck_id = excluded.ck_id, ck_account = excluded.ck_account, ck_d_info = excluded.ck_d_info, cv_value = excluded.cv_value, ck_user = excluded.ck_user, ct_change = excluded.ct_change;\n"))
		e.save("user/Account.sql", f)
		include = append(include, inc("Account"))
	}
	e.files["user/user.xml"] = []byte(changeXML(include))
	return nil
}

func (e *exp) integr(data map[string]any) error {
	var include []string
	if v, ok := present(data, "cct_interface"); ok {
		f, err := e.rows("Interface", "integr/Provider", "integr/sqlProvider", "cct_interface", v)
		if err != nil {
			return err
		}
		rows, err := e.q("integr/sqlInterface", "cct_interface", v)
		if err != nil {
			return err
		}
		for _, row := range rows {
			f.b.WriteString(render("integr/Interface", row))
		}
		e.save("integr/Interface.sql", f)
		include = append(include, inc("Interface"))
	}
	e.files["integr/integr.xml"] = []byte(changeXML(include))
	return nil
}

func (e *exp) report(data map[string]any) error {
	var include []string
	if v, ok := data["cct_report"].([]any); ok && len(v) > 0 {
		parts := []struct{ name, spec, sql string }{
			{"AData", "report/AData", "report/sqlAData"},
			{"DFormat", "report/DFormat", "report/sqlDFormat"},
			{"DSource", "report/DSource", "report/sqlDSource"},
			{"Source", "report/Source", "report/sqlSource"},
			{"Asset", "report/Asset", "report/sqlAsset"},
			{"Report", "report/Report", "report/sqlReport"},
			{"ReportFormat", "report/ReportFormat", "report/sqlReportFormat"},
			{"ReportAsset", "report/ReportAsset", "report/sqlReportAsset"},
			{"ReportQuery", "report/ReportQuery", "report/sqlReportQuery"},
		}
		for _, p := range parts {
			f, err := e.rows(p.name, p.spec, p.sql, "cct_report", v)
			if err != nil {
				return err
			}
			e.save("report/"+p.name+".sql", f)
			include = append(include, inc(p.name))
		}
	}
	e.files["report/report.xml"] = []byte(changeXML(include))
	return nil
}

func (e *exp) rows(name, spec, sql, param string, val any) (*sqlFile, error) {
	list, err := e.q(sql, param, val)
	if err != nil {
		return nil, err
	}
	f := newSQL(name)
	for _, row := range list {
		f.b.WriteString(render(spec, row))
	}
	return f, nil
}

func (e *exp) onto(pages map[string]*sqlFile, sql, spec, col, param string, val any) error {
	rows, err := e.q(sql, param, val)
	if err != nil {
		return err
	}
	for _, row := range rows {
		f := pages[raw(row[col])]
		if f == nil {
			continue
		}
		f.b.WriteString(render(spec, row))
	}
	return nil
}

func (e *exp) pageLoc(pages map[string]*sqlFile, val any) error {
	rows, err := e.q("meta/sqlLocalizationPage", "cct_page", val)
	if err != nil {
		return err
	}
	started := map[string]bool{}
	var order []string
	for _, row := range rows {
		id := raw(row["ck_page"])
		f := pages[id]
		if f == nil {
			continue
		}
		if started[id] {
			f.b.WriteString(locSep)
		} else {
			f.b.WriteString(locHead)
			started[id] = true
			order = append(order, id)
		}
		f.b.WriteString(render("meta/LocalizationPage", row))
	}
	for _, id := range order {
		pages[id].b.WriteString(locTail)
	}
	return nil
}

func (e *exp) save(path string, f *sqlFile) { e.files[path] = []byte(f.b.String()) }

func newSQL(name string) *sqlFile {
	f := &sqlFile{}
	f.b.WriteString("--liquibase formatted sql\n")
	fmt.Fprintf(&f.b, "--changeset patcher-core:%s_%d dbms:postgresql runOnChange:true splitStatements:false stripComments:false\n", name, time.Now().UnixMilli())
	return f
}

func union(rows []map[string]any, spec, head, sep, tail string) string {
	if len(rows) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(head)
	for i, row := range rows {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(render(spec, row))
	}
	b.WriteString(tail)
	return b.String()
}

func changeXML(include []string) string {
	return changeHead + strings.Join(include, "") + "\n</databaseChangeLog>"
}

func inc(name string) string {
	return "        <include file=\"" + name + ".sql\" relativeToChangelogFile=\"true\" />\n"
}

func addMD5(files map[string][]byte, prefix string) {
	var names []string
	for name := range files {
		if strings.HasPrefix(name, prefix) && !strings.HasSuffix(name, ".md5") {
			names = append(names, name)
		}
	}
	for _, name := range names {
		sum := md5.Sum(files[name])
		files[name+".md5"] = []byte(hex.EncodeToString(sum[:]))
	}
}

func render(key string, row map[string]any) string {
	sp := patchRow[key]
	args := make([]any, len(sp.cols))
	for i, c := range sp.cols {
		switch c.kind {
		case "s":
			args[i] = quote(row[c.name], c.def)
		case "t":
			args[i] = stamp(row[c.name])
		case "b":
			args[i] = binary(row[c.name])
		case "n":
			args[i] = orNum(row[c.name], c.def)
		case "l":
			args[i] = c.name
		default:
			args[i] = raw(row[c.name])
		}
	}
	return fmt.Sprintf(sp.tpl, args...)
}

func present(data map[string]any, key string) (any, bool) {
	v, ok := data[key]
	if !ok || empty(v) && !isSlice(v) {
		return nil, false
	}
	if s, ok := v.(string); ok && s == "" {
		return nil, false
	}
	if b, ok := v.(bool); ok && !b {
		return nil, false
	}
	if f, ok := v.(float64); ok && f == 0 {
		return nil, false
	}
	return v, true
}

func isSlice(v any) bool {
	_, ok := v.([]any)
	return ok
}

func asList(v any) []any {
	if s, ok := v.([]any); ok {
		return s
	}
	if v == nil {
		return nil
	}
	return []any{v}
}

func empty(v any) bool {
	if v == nil {
		return true
	}
	switch t := v.(type) {
	case string:
		return t == ""
	case []byte:
		return len(t) == 0
	case []any:
		return len(t) == 0
	}
	return false
}

func raw(v any) string {
	if v == nil {
		return "null"
	}
	switch t := v.(type) {
	case string:
		return t
	case []byte:
		return string(t)
	case float64:
		if t == math.Trunc(t) && !math.IsInf(t, 0) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case float32:
		return raw(float64(t))
	case int, int8, int16, int32, int64, uint, uint32, uint64:
		return fmt.Sprint(t)
	case bool:
		if t {
			return "true"
		}
		return "false"
	default:
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(t); err != nil {
			return "null"
		}
		return strings.TrimRight(buf.String(), "\n")
	}
}

func quote(v any, def string) string {
	if empty(v) {
		return def
	}
	s := raw(v)
	switch v.(type) {
	case map[string]any, []any:
		s = raw(v)
	}
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func stamp(v any) string {
	if empty(v) {
		return "null"
	}
	var t time.Time
	switch x := v.(type) {
	case time.Time:
		t = x
	case string:
		var err error
		for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05.999999-07", "2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
			t, err = time.Parse(layout, x)
			if err == nil {
				break
			}
		}
		if err != nil {
			return "'Invalid date'"
		}
	default:
		return "'Invalid date'"
	}
	return "'" + t.Format("2006-01-02T15:04:05.000-0700") + "'"
}

func binary(v any) string {
	var b []byte
	switch x := v.(type) {
	case []byte:
		b = x
	case string:
		b = []byte(x)
	default:
		return "null"
	}
	if len(b) == 0 {
		return "null"
	}
	return "DECODE('" + base64.StdEncoding.EncodeToString(b) + "', 'BASE64')"
}

func orNum(v any, def string) string {
	if v == nil {
		return def
	}
	switch t := v.(type) {
	case string:
		if t == "" {
			return def
		}
		return t
	case bool:
		if !t {
			return def
		}
		return "1"
	case float64:
		if t == 0 {
			return def
		}
		return raw(t)
	case int:
		if t == 0 {
			return def
		}
		return strconv.Itoa(t)
	case int32:
		if t == 0 {
			return def
		}
		return strconv.FormatInt(int64(t), 10)
	case int64:
		if t == 0 {
			return def
		}
		return strconv.FormatInt(t, 10)
	default:
		s := raw(v)
		if s == "" || s == "null" || s == "0" {
			return def
		}
		return s
	}
}

func is2(v any) bool {
	switch t := v.(type) {
	case string:
		return t == "2"
	case float64:
		return t == 2
	case int:
		return t == 2
	case int32:
		return t == 2
	case int64:
		return t == 2
	}
	return false
}
