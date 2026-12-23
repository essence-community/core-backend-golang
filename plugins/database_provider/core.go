package main

import (
	"context"
	"encoding/json"
	"fmt"
	"share"
	"share/db"
	"share/plugin"

	"go.uber.org/zap"
)

const hashSQLPostgres = "select pkg_json_user.f_get_context('hash_user') as hash_user, " +
	"pkg_json_user.f_get_context('hash_user_action') as hash_user_action, " +
	"pkg_json_user.f_get_context('hash_user_department') as hash_user_department"

const hashSQLOracle = hashSQLPostgres + " from dual"

// allUsersStore читает всех пользователей сессионного хранилища.
type allUsersStore interface {
	LoadAllUsers() ([]map[string]any, bool)
}

// initTempTableSession заполняет временные таблицы авторизации, если хеши сессии устарели.
func (p *ProviderPlugin) initTempTableSession(ctx *plugin.Context, conn db.Connection) share.ProcessError {
	sql := hashSQLPostgres
	if conn.GetType() == db.OracleType {
		sql = hashSQLOracle
	}
	row, ok, err := conn.HandleSingleWithQuery(context.Background(), db.NewQuery(sql), db.OptionHandler{IsStream: false})
	if err != nil {
		return share.NewProcessError(500, err.Error())
	}
	if !ok {
		return share.NewProcessError(500, "Нет данных о сессии")
	}
	ctx.Logger.Debug("Hash session", zap.Any("hash", row))
	return p.updateSession(ctx, conn, row)
}

// updateSession сравнивает хеши и при необходимости вызывает pkg_json_user.
func (p *ProviderPlugin) updateSession(ctx *plugin.Context, conn db.Connection, row map[string]any) share.ProcessError {
	if ctx.SessionStore == nil {
		return share.NewProcessError(500, "Session store not found")
	}
	hashObj, _ := ctx.SessionStore.LoadCache("hash_user")
	updateUser := hashObj == nil
	updateUserAction := hashObj == nil
	updateUserDepartment := hashObj == nil
	if hashObj != nil {
		if hashText(hashObj["hash_user"]) != hashText(row["hash_user"]) {
			updateUser = true
			updateUserAction = true
			updateUserDepartment = true
		}
		if hashText(hashObj["hash_user_action"]) != hashText(row["hash_user_action"]) {
			updateUserAction = true
		}
		if hashText(hashObj["hash_user_department"]) != hashText(row["hash_user_department"]) {
			updateUserDepartment = true
		}
	}
	if !updateUser && !updateUserAction && !updateUserDepartment {
		return nil
	}
	store, ok := ctx.SessionStore.(allUsersStore)
	if !ok {
		return share.NewProcessError(500, "Session store cannot list users")
	}
	rows, loaded := store.LoadAllUsers()
	if !loaded {
		return share.NewProcessError(500, "Load users failed")
	}
	users, actions, departments, err := buildTempUsers(rows)
	if err != nil {
		return share.NewProcessError(500, err.Error())
	}
	type job struct {
		name string
		json string
		hash any
	}
	jobs := make([]job, 0, 3)
	if updateUser {
		raw, _ := json.Marshal(users)
		jobs = append(jobs, job{name: "f_modify_user", json: string(raw), hash: cacheHash(hashObj, "hash_user")})
	}
	if updateUserAction && len(actions) > 0 {
		raw, _ := json.Marshal(actions)
		jobs = append(jobs, job{name: "f_modify_user_action", json: string(raw), hash: cacheHash(hashObj, "hash_user_action")})
	}
	if updateUserDepartment && len(departments) > 0 {
		raw, _ := json.Marshal(departments)
		jobs = append(jobs, job{name: "f_modify_user_department", json: string(raw), hash: cacheHash(hashObj, "hash_user_department")})
	}
	for _, item := range jobs {
		if err := p.executePkgUser(ctx, conn, item.name, item.json, item.hash); err != nil {
			return err
		}
	}
	return nil
}

// oraclePkgUserSQL собирает PL/SQL вызов pkg_json_user как в CoreOracle.
func oraclePkgUserSQL(name string) string {
	return "begin\n:result := pkg_json_user." + name + "(pc_json => :json, pv_hash => :hash);\nend;"
}

// executePkgUser записывает JSON пользователей во временную таблицу.
func (p *ProviderPlugin) executePkgUser(ctx *plugin.Context, conn db.Connection, name, payload string, hash any) share.ProcessError {
	ctx.Logger.Debug("New session init", zap.String("func", name), zap.Any("hash", hash))
	sql := "select pkg_json_user." + name + "(:json, :hash) as result"
	query := db.NewQuery(sql)
	if conn.GetType() == db.OracleType {
		query.SetBody(oraclePkgUserSQL(name))
		(*query.GetOutput())["result"] = nil
	}
	(*query.GetInput())["json"] = payload
	(*query.GetInput())["hash"] = hash
	row, ok, err := conn.HandleSingleWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		return share.NewProcessError(500, err.Error())
	}
	if !ok {
		return share.NewProcessError(500, "Not return result "+name)
	}
	result, err := parsePkgResult(row["result"])
	if err != nil {
		return share.NewProcessError(500, err.Error())
	}
	if result["cv_error"] != nil {
		raw, _ := json.Marshal(result["cv_error"])
		return share.NewProcessError(500, string(raw))
	}
	return nil
}

// buildTempUsers собирает JSON пользователей, действий и подразделений как CorePG/CoreOracle.
func buildTempUsers(rows []map[string]any) (users []map[string]any, actions []map[string]any, departments []map[string]any, err error) {
	users = make([]map[string]any, 0, len(rows))
	actions = make([]map[string]any, 0)
	departments = make([]map[string]any, 0)
	for _, row := range rows {
		if row == nil {
			return nil, nil, nil, fmt.Errorf("Bad tt_users data")
		}
		item := cloneMap(row)
		for _, action := range asList(item["ca_actions"]) {
			actions = append(actions, map[string]any{"ck_user": item["ck_id"], "cn_action": action})
		}
		for _, dep := range asList(item["ca_department"]) {
			departments = append(departments, map[string]any{"ck_department": dep, "ck_user": item["ck_id"]})
		}
		delete(item, "ca_actions")
		delete(item, "ca_department")
		delete(item, "ck_dept")
		delete(item, "cv_timezone")
		users = append(users, item)
	}
	return users, actions, departments, nil
}

func cloneMap(src map[string]any) map[string]any {
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func asList(v any) []any {
	switch val := v.(type) {
	case []any:
		return val
	case string:
		if len(val) > 0 && val[0] == '[' {
			var arr []any
			if json.Unmarshal([]byte(val), &arr) == nil {
				return arr
			}
		}
	}
	return []any{}
}

func parsePkgResult(v any) (map[string]any, error) {
	switch val := v.(type) {
	case map[string]any:
		return val, nil
	case string:
		var obj map[string]any
		if err := json.Unmarshal([]byte(val), &obj); err != nil {
			return nil, err
		}
		return obj, nil
	case []byte:
		var obj map[string]any
		if err := json.Unmarshal(val, &obj); err != nil {
			return nil, err
		}
		return obj, nil
	default:
		return nil, fmt.Errorf("Not return result")
	}
}

func hashText(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

func cacheHash(hashObj map[string]any, key string) any {
	if hashObj == nil {
		return nil
	}
	return hashObj[key]
}
