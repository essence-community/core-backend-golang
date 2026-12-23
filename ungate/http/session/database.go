package session

import (
	"context"
	"encoding/json"
	"share"
	"share/db"
	"share/plugin"
	"share/utils"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// logSessionError пишет ошибку БД-хранилища сессий.
func logSessionError(op string, err error) {
	zap.L().Error(op, zap.Error(err))
}

type Session struct {
	session    *share.Session
	lastAccess int64
}

type DataBaseStore struct {
	sync.RWMutex
	session      map[uuid.UUID]*Session
	dataSource   db.DataSource
	maxTTL       int64
	sessionTable string
	userTable    string
	cacheTable   string
}

type PGDataBaseStore struct {
	*DataBaseStore
}

// DeleteSession implements plugin.SessionStore.
func (i *DataBaseStore) DeleteSession(sessionId uuid.UUID) bool {
	query := db.NewQuery(`
-- DELETE session
UPDATE ` + i.sessionTable + `
SET cl_delete=1
WHERE ck_id=:id
	`)
	input := (*query.GetInput())
	input["id"] = sessionId.String()
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("delete session", err)
		i.Lock()
		defer i.Unlock()
		delete(i.session, sessionId)
		return false
	}
	res.AsyncReadResult()
	i.Lock()
	defer i.Unlock()
	delete(i.session, sessionId)
	return true
}

// CreateSession implements plugin.SessionStore.
func (i *PGDataBaseStore) CreateSession(id string, provider string, duration time.Duration, login string, action []string, data map[string]any) (session *share.Session, ok bool) {
	sess := share.NewSession()
	sess.Id = id
	sess.Provider = provider
	sess.Data = data
	sess.IsNew = true
	sess.Login = login
	sess.Action = action
	sess.Expire = time.Now().Add(duration)
	sess.Duration = duration
	if i.SaveSession(&sess) {
		return &sess, true
	}
	return nil, false
}

// CreateSession implements plugin.SessionStore.
func (i *DataBaseStore) CreateSession(id string, provider string, duration time.Duration, login string, action []string, data map[string]any) (session *share.Session, ok bool) {
	sess := share.NewSession()
	sess.Id = id
	sess.Provider = provider
	sess.Data = data
	sess.IsNew = true
	sess.Login = login
	sess.Action = action
	sess.Expire = time.Now().Add(duration)
	sess.Duration = duration
	if i.SaveSession(&sess) {
		return &sess, true
	}
	return nil, false
}

// DeleteCache implements plugin.SessionStore.
func (i *DataBaseStore) DeleteCache(id string) bool {
	query := db.NewQuery(`
-- DELETE cache
DELETE FROM ` + i.cacheTable + `
WHERE ck_id=:id
	`)
	input := (*query.GetInput())
	input["id"] = id
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("delete cache", err)
		return false
	}
	res.AsyncReadResult()
	return true
}

// DeleteUser implements plugin.SessionStore.
func (i *DataBaseStore) DeleteUser(id string, provider string) bool {
	query := db.NewQuery(`
-- DELETE cache
DELETE FROM ` + i.userTable + `
WHERE ck_id=:id
	`)
	input := (*query.GetInput())
	input["id"] = id + ":" + provider
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("delete user", err)
		return false
	}
	res.AsyncReadResult()
	return true
}

// IsExpire implements plugin.SessionStore.
func (i *DataBaseStore) IsExpire(sessionId uuid.UUID) bool {
	i.RLock()
	if sess, ok := i.session[sessionId]; ok {
		i.RUnlock()
		return time.Now().After(sess.session.Expire)
	}
	i.RUnlock()
	query := db.NewQuery(`
-- SELECT Expire session
SELECT t.ct_expire as expire
FROM ` + i.sessionTable + ` t where t.ck_id = :id
	`)
	input := (*query.GetInput())
	input["id"] = sessionId.String()
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("is expire", err)
		return false
	}
	isExpire := true
	val, ok := res.GetFirst()
	if ok {
		if obj, ok := val["expire"]; ok {
			if expire, ok := obj.(time.Time); ok && time.Now().After(expire) {
				isExpire = true
			} else {
				isExpire = false
			}
		}
	}
	return isExpire
}

// IsExpires implements plugin.SessionStore.
func (i *DataBaseStore) IsExpires(sessionIds []uuid.UUID) uuid.UUIDs {
	res := make(uuid.UUIDs, 0)
	for _, sess := range sessionIds {
		if i.IsExpire(sess) {
			res = append(res, sess)
		}
	}
	return res
}

// LoadCache implements plugin.SessionStore.
func (i *DataBaseStore) LoadCache(id string) (v map[string]any, ok bool) {
	query := db.NewQuery(`
-- SELECT cache
SELECT t.cct_data as data
FROM ` + i.cacheTable + ` t where t.ck_id = :id 
	`)
	input := (*query.GetInput())
	input["id"] = id
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("load cache", err)
		return nil, false
	}
	val, ok := res.GetFirst()

	if ok {
		if obj, okk := val["data"]; okk {
			switch value := obj.(type) {
			case map[string]any:
				v = value
				ok = true
			case string:
				err := json.Unmarshal([]byte(value), &v)
				if err != nil {
					logSessionError("load cache", err)
					v = nil
					ok = false
				} else {
					ok = true
				}
			case []byte:
				err := json.Unmarshal(value, &v)
				if err != nil {
					logSessionError("load cache", err)
					v = nil
					ok = false
				} else {
					ok = true
				}
			}
		}
	}

	return v, ok
}

// LoadSession implements plugin.SessionStore.
func (i *DataBaseStore) LoadSession(sessionId uuid.UUID) (session *share.Session, ok bool) {
	i.RLock()
	sess, ok := i.session[sessionId]
	i.RUnlock()
	if ok {
		session = sess.session
		if time.Now().After(session.Expire) {
			go i.DeleteSession(sessionId)
			ok = false
			session = nil
			return
		}
		sess.lastAccess = time.Now().Unix()
		session.IsNew = false
		return
	}
	query := db.NewQuery(`
-- SELECT session
SELECT t.cct_data as data, t.ct_expire as expire
FROM ` + i.sessionTable + ` t where t.ck_id = :id and t.cl_delete = 0 and t.ct_expire > now()
	`)
	input := (*query.GetInput())
	input["id"] = sessionId.String()
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("load session", err)
		return nil, false
	}
	val, exist := res.GetFirst()
	if exist {
		var sess share.Session
		if obj, okk := val["data"]; okk {
			switch value := obj.(type) {
			case string:
				err := json.Unmarshal([]byte(value), &sess)
				if err != nil {
					logSessionError("load session", err)
					ok = false
				} else {
					session = &sess
					ok = true
				}
			case []byte:
				err := json.Unmarshal(value, &sess)
				if err != nil {
					logSessionError("load session", err)
					ok = false
				} else {
					session = &sess
					ok = true
				}
			}
		}
		if obj, okk := val["expire"]; okk && session != nil {
			switch value := obj.(type) {
			case time.Time:
				session.Expire = value
			}
		}
	}
	if session != nil {
		session.IsNew = false
		session.SessionId = sessionId
		i.Lock()
		i.session[session.SessionId] = &Session{
			session:    session,
			lastAccess: time.Now().Unix(),
		}
		i.Unlock()
	}
	return
}

// LoadUser implements plugin.SessionStore.
func (i *DataBaseStore) LoadUser(id string, provider string) (v map[string]any, ok bool) {
	query := db.NewQuery(`
-- SELECT user
SELECT t.cct_data as data
FROM ` + i.userTable + ` t where t.ck_id = :id and t.ck_d_provider = :provider
	`)
	input := (*query.GetInput())
	input["id"] = id + ":" + provider
	input["provider"] = provider
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("load user", err)
		return nil, false
	}
	for val := range res.Result {
		if obj, okk := val["data"]; okk {
			switch value := obj.(type) {
			case map[string]any:
				v = value
				ok = true
			case string:
				err := json.Unmarshal([]byte(value), &v)
				if err != nil {
					logSessionError("load user", err)
					v = nil
					ok = false
				} else {
					ok = true
				}
			case []byte:
				err := json.Unmarshal(value, &v)
				if err != nil {
					logSessionError("load user", err)
					v = nil
					ok = false
				} else {
					ok = true
				}
			}
		}
	}
	return
}

// LoadUsers implements plugin.SessionStore.
func (i *DataBaseStore) LoadUsers(provider string) (arr []map[string]any, ok bool) {
	ok = true
	arr = make([]map[string]any, 0)
	query := db.NewQuery(`
-- SELECT user
SELECT t.cct_data as data
FROM ` + i.userTable + ` t where t.ck_d_provider = :provider
	`)
	input := (*query.GetInput())
	input["provider"] = provider
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("load users", err)
		return arr, false
	}

	for val := range res.Result {
		if obj, okk := val["data"]; okk {
			switch value := obj.(type) {
			case map[string]any:
				arr = append(arr, value)
			case string:
				var v map[string]any
				err = json.Unmarshal([]byte(value), &v)
				if err == nil {
					arr = append(arr, v)
				} else {
					logSessionError("load users", err)
				}
			case []byte:
				var v map[string]any
				err = json.Unmarshal(value, &v)
				if err == nil {
					arr = append(arr, v)
				} else {
					logSessionError("load users", err)
				}
			}
		}
	}
	return
}

// LoadAllUsers возвращает данные всех пользователей хранилища.
func (i *DataBaseStore) LoadAllUsers() (arr []map[string]any, ok bool) {
	ok = true
	arr = make([]map[string]any, 0)
	query := db.NewQuery(`
-- SELECT user
SELECT t.cct_data as data
FROM ` + i.userTable + ` t
	`)
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("load all users", err)
		return arr, false
	}
	for val := range res.Result {
		if obj, okk := val["data"]; okk {
			switch value := obj.(type) {
			case map[string]any:
				arr = append(arr, value)
			case string:
				var v map[string]any
				err = json.Unmarshal([]byte(value), &v)
				if err == nil {
					arr = append(arr, v)
				} else {
					logSessionError("load all users", err)
				}
			case []byte:
				var v map[string]any
				err = json.Unmarshal(value, &v)
				if err == nil {
					arr = append(arr, v)
				} else {
					logSessionError("load all users", err)
				}
			}
		}
	}
	return
}

// ListUsers возвращает пользователей хранилища.
func (i *DataBaseStore) ListUsers() []map[string]any {
	query := db.NewQuery(`
-- SELECT user
SELECT t.ck_id as id, t.ck_d_provider as provider, t.cv_login as login, t.cct_data as data
FROM ` + i.userTable + ` t
	`)
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("list users", err)
		return nil
	}
	arr := make([]map[string]any, 0)
	for val := range res.Result {
		provider := asText(val["provider"])
		id := asText(val["id"])
		if provider != "" && strings.HasSuffix(id, ":"+provider) {
			id = strings.TrimSuffix(id, ":"+provider)
		}
		row := map[string]any{
			"ck_id":         id,
			"ck_d_provider": provider,
			"cv_login":      asText(val["login"]),
		}
		data := decodeMap(val["data"])
		for k, v := range data {
			row["data_"+k] = v
		}
		arr = append(arr, row)
	}
	return arr
}

// ListSessions возвращает живые сессии хранилища.
func (i *DataBaseStore) ListSessions() []map[string]any {
	query := db.NewQuery(`
-- SELECT session
SELECT t.ck_id as id, t.cct_data as data
FROM ` + i.sessionTable + ` t where t.cl_delete = 0 and t.ct_expire > now()
	`)
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("list sessions", err)
		return i.cachedSessions()
	}
	arr := make([]map[string]any, 0)
	for val := range res.Result {
		var sess share.Session
		switch value := val["data"].(type) {
		case string:
			if err = json.Unmarshal([]byte(value), &sess); err != nil {
				logSessionError("list sessions", err)
			}
		case []byte:
			if err = json.Unmarshal(value, &sess); err != nil {
				logSessionError("list sessions", err)
			}
		case map[string]any:
			raw, err := json.Marshal(value)
			if err != nil {
				logSessionError("list sessions", err)
			} else if err = json.Unmarshal(raw, &sess); err != nil {
				logSessionError("list sessions", err)
			}
		}
		if sid := asText(val["id"]); sid != "" {
			if id, err := uuid.Parse(sid); err == nil {
				sess.SessionId = id
			} else {
				logSessionError("list sessions", err)
			}
		}
		arr = append(arr, sessionRow(&sess))
	}
	return arr
}

func (i *DataBaseStore) cachedSessions() []map[string]any {
	i.RLock()
	defer i.RUnlock()
	arr := make([]map[string]any, 0, len(i.session))
	now := time.Now()
	for _, sess := range i.session {
		if sess == nil || sess.session == nil || now.After(sess.session.Expire) {
			continue
		}
		arr = append(arr, sessionRow(sess.session))
	}
	return arr
}

func decodeMap(v any) map[string]any {
	switch value := v.(type) {
	case map[string]any:
		return value
	case string:
		var obj map[string]any
		if err := json.Unmarshal([]byte(value), &obj); err == nil {
			return obj
		} else {
			logSessionError("decode map", err)
		}
	case []byte:
		var obj map[string]any
		if err := json.Unmarshal(value, &obj); err == nil {
			return obj
		} else {
			logSessionError("decode map", err)
		}
	}
	return nil
}

func asText(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// SaveSession implements plugin.SessionStore.
func (i *PGDataBaseStore) SaveSession(sess *share.Session) bool {
	var err error
	query := db.NewQuery(`
-- INSERT session
INSERT INTO ` + i.sessionTable + `
(ck_user, ck_id, cct_data, ct_expire, cl_delete, ct_create, ct_change)
VALUES(999999, :id, :data, :expire, 0, now(), now())
ON CONFLICT (ck_id)
DO UPDATE 
SET ck_user=EXCLUDED.ck_user, cct_data=EXCLUDED.cct_data, ct_expire=EXCLUDED.ct_expire, ct_change=EXCLUDED.ct_change
	`)
	input := (*query.GetInput())
	input["id"] = sess.SessionId.String()
	input["expire"] = sess.Expire
	input["data"], err = json.Marshal(sess)
	if err != nil {
		logSessionError("save session", err)
		return false
	}
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("save session", err)
		return false
	}
	res.AsyncReadResult()
	i.Lock()
	defer i.Unlock()
	i.session[sess.SessionId] = &Session{
		session:    sess,
		lastAccess: time.Now().Unix(),
	}
	return true
}

// SaveCache implements plugin.SessionStore.
func (i *PGDataBaseStore) SaveCache(id string, data map[string]any) bool {
	var err error
	query := db.NewQuery(`
-- INSERT cache
INSERT INTO ` + i.cacheTable + `
(ck_user, ck_id, cct_data, ct_create, ct_change)
VALUES(999999, :id, :data, now(), now())
ON CONFLICT (ck_id)
/* or you may use [DO NOTHING;] */
DO UPDATE 
SET cct_data=EXCLUDED.cct_data, ct_change=EXCLUDED.ct_change
	`)
	input := (*query.GetInput())
	input["id"] = id
	input["data"], err = json.Marshal(data)
	if err != nil {
		logSessionError("save cache", err)
		return false
	}
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("save cache", err)
		return false
	}
	res.AsyncReadResult()
	return true
}

// SaveUser implements plugin.SessionStore.
func (i *PGDataBaseStore) SaveUser(id string, provider string, login string, data map[string]any) bool {
	var err error
	query := db.NewQuery(`
-- INSERT user
INSERT INTO ` + i.userTable + `
(ck_user, ck_id, ck_d_provider, cct_data, cv_login, ct_create, ct_change)
VALUES(999999, :id, :provider, :data, :login, now(), now())
ON CONFLICT (ck_id)
/* or you may use [DO NOTHING;] */
DO UPDATE 
SET ck_d_provider=EXCLUDED.ck_d_provider, cct_data=EXCLUDED.cct_data, cv_login=EXCLUDED.cv_login, ct_change=EXCLUDED.ct_change
	`)
	input := (*query.GetInput())
	input["id"] = id + ":" + provider
	input["provider"] = provider
	input["data"], err = json.Marshal(data)
	if err != nil {
		logSessionError("save user", err)
		return false
	}
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("save user", err)
		return false
	}
	res.AsyncReadResult()
	return true
}

// SaveSession implements plugin.SessionStore.
func (i *DataBaseStore) SaveSession(sess *share.Session) bool {
	var err error
	query := db.NewQuery(`
-- MERGE session
MERGE INTO ` + i.sessionTable + ` AS tgt
USING (
	SELECT '999999' as ck_user, :id as ck_id, :data as cct_data, :expire as ct_expire, :dt_create as ct_create, :dt_change as ct_change from dual
) AS src
ON (tgt.ck_id=src.ck_id)
WHEN MATCHED
THEN UPDATE SET
tgt.cct_data=src.cct_data, tgt.ct_expire=src.ct_expire, tgt.ct_change=src.ct_change
WHEN NOT MATCHED
THEN INSERT (ck_user, ck_id, cct_data, ct_expire, ct_create, ct_change)
VALUES (src.ck_user, src.ck_id, src.cct_data, src.ct_expire, src.ct_create, src.ct_change)
	`)
	input := (*query.GetInput())
	input["id"] = sess.SessionId.String()
	input["expire"] = sess.Expire
	input["dt_create"] = time.Now()
	input["dt_change"] = time.Now()
	input["data"], err = json.Marshal(sess)
	if err != nil {
		logSessionError("save session", err)
		return false
	}
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("save session", err)
		return false
	}
	res.AsyncReadResult()
	i.Lock()
	defer i.Unlock()
	i.session[sess.SessionId] = &Session{
		session:    sess,
		lastAccess: time.Now().Unix(),
	}
	return true
}

// SaveCache implements plugin.SessionStore.
func (i *DataBaseStore) SaveCache(id string, data map[string]any) bool {
	var err error
	query := db.NewQuery(`
-- MERGE cache
MERGE INTO ` + i.cacheTable + ` AS tgt
USING (
	SELECT '999999' as ck_user, :id as ck_id, :data as cct_data, :dt_create as ct_create, :dt_change as ct_change from dual
) AS src
ON (tgt.ck_id=src.ck_id)
WHEN MATCHED
THEN UPDATE SET
tgt.cct_data=src.cct_data, tgt.ct_change=src.ct_change
WHEN NOT MATCHED
THEN INSERT (ck_user, ck_id, cct_data, ct_create, ct_change)
VALUES (src.ck_user, src.ck_id, src.cct_data, src.ct_create, src.ct_change)
	`)
	input := (*query.GetInput())
	input["id"] = id
	input["dt_create"] = time.Now()
	input["dt_change"] = time.Now()
	input["data"], err = json.Marshal(data)
	if err != nil {
		logSessionError("save cache", err)
		return false
	}
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("save cache", err)
		return false
	}
	res.AsyncReadResult()
	return true
}

// SaveUser implements plugin.SessionStore.
func (i *DataBaseStore) SaveUser(id string, provider string, login string, data map[string]any) bool {
	var err error
	query := db.NewQuery(`
-- MERGE user
MERGE INTO ` + i.userTable + ` AS tgt
USING (
	SELECT '999999' as ck_user, :id as ck_id, :provider as ck_d_provider, :data as cct_data, :login as cv_login, :dt_create as ct_create, :dt_change as ct_change FROM dual
) AS src
ON (tgt.ck_id=src.ck_id and tgt.ck_d_provider=src.ck_d_provider)
WHEN MATCHED
THEN UPDATE SET
tgt.cct_data=src.cct_data, tgt.cv_login=src.cv_login, tgt.ct_change=src.ct_change
WHEN NOT MATCHED
THEN INSERT (ck_user, ck_id, ck_d_provider, cct_data, cv_login, ct_create, ct_change)
VALUES (src.ck_user, src.ck_id, src.ck_d_provider, src.cct_data, src.cv_login, src.ct_create, src.ct_change)
	`)
	input := (*query.GetInput())
	input["id"] = id + ":" + provider
	input["provider"] = provider
	input["dt_create"] = time.Now()
	input["dt_change"] = time.Now()
	input["data"], err = json.Marshal(data)
	if err != nil {
		logSessionError("save user", err)
		return false
	}
	res, err := i.dataSource.HandleResultWithQuery(context.Background(), query, db.OptionHandler{IsStream: false})
	if err != nil {
		logSessionError("save user", err)
		return false
	}
	res.AsyncReadResult()
	return true
}

func NewDataBaseStore(param *share.Config) (res plugin.SessionStore, err error) {
	var ds db.DataSource
	dsname, _ := param.GetString("db.dataSource")
	ds, err = db.GetDataSourceManager().GetDataSource(dsname)
	if err != nil {
		logSessionError("session datasource", err)
		return
	}
	dbs := &DataBaseStore{
		session:      make(map[uuid.UUID]*Session),
		maxTTL:       int64(time.Minute * 30),
		sessionTable: "t_session",
		cacheTable:   "t_cache",
		userTable:    "t_user",
		dataSource:   ds,
	}
	if ds.GetType() == db.PostgresType {
		res = &PGDataBaseStore{
			DataBaseStore: dbs,
		}
	} else {
		res = dbs
	}

	if maxTTL, ok := param.GetString("maxTTL"); ok {
		dbs.maxTTL = int64(utils.ParseDuration(maxTTL, time.Minute*30))
	}

	go func() {
		wait := time.Second * 5
		for now := range time.Tick(wait) {
			needDelete := make(uuid.UUIDs, 0)
			dbs.RLock()
			for k, s := range dbs.session {
				if now.After(s.session.Expire) || now.Unix()-s.lastAccess > int64(dbs.maxTTL) {
					needDelete = append(needDelete, k)
				}
			}
			dbs.RUnlock()
			if len(needDelete) > 0 {
				dbs.Lock()
				for _, k := range needDelete {
					delete(dbs.session, k)
				}
				dbs.Unlock()
			}
		}
	}()

	return
}
