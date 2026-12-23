package session

import (
	"fmt"
	"share"
	"share/plugin"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type User struct {
	Provider string
	Id       string
	Login    string
	Data     map[string]any
}

type InMemoryStore struct {
	sync.RWMutex
	sync.Once
	session map[uuid.UUID]*share.Session
	users   map[string]User
	cache   map[string]map[string]any
}

// SaveSession implements plugin.SessionStore.
func (i *InMemoryStore) SaveSession(sess *share.Session) bool {
	i.Lock()
	defer i.Unlock()
	i.session[sess.SessionId] = sess
	return true
}

// DeleteSession implements plugin.SessionStore.
func (i *InMemoryStore) DeleteSession(sessionId uuid.UUID) bool {
	i.Lock()
	defer i.Unlock()
	delete(i.session, sessionId)
	return true
}

// CreateSession implements plugin.SessionStore.
func (i *InMemoryStore) CreateSession(id string, provider string, duration time.Duration, login string, action []string, data map[string]any) (session *share.Session, ok bool) {
	i.Lock()
	defer i.Unlock()
	sess := share.NewSession()
	sess.Id = id
	sess.Provider = provider
	sess.Data = data
	sess.IsNew = true
	sess.Action = action
	sess.Login = login
	sess.Expire = time.Now().Add(duration)
	sess.Duration = duration
	i.session[sess.SessionId] = &sess
	return &sess, true
}

// DeleteCache implements plugin.SessionStore.
func (i *InMemoryStore) DeleteCache(id string) bool {
	i.Lock()
	defer i.Unlock()
	delete(i.cache, id)
	return true
}

// DeleteUser implements plugin.SessionStore.
func (i *InMemoryStore) DeleteUser(id string, provider string) bool {
	i.Lock()
	defer i.Unlock()
	delete(i.users, id+"_"+provider)
	return true
}

// IsExpire implements plugin.SessionStore.
func (i *InMemoryStore) IsExpire(sessionId uuid.UUID) bool {
	i.RLock()
	defer i.RUnlock()
	if sess, ok := i.session[sessionId]; ok {
		return time.Now().After(sess.Expire)
	}
	return true
}

// IsExpires implements plugin.SessionStore.
func (i *InMemoryStore) IsExpires(sessionIds []uuid.UUID) uuid.UUIDs {
	res := make(uuid.UUIDs, 0)
	for _, sess := range sessionIds {
		if i.IsExpire(sess) {
			res = append(res, sess)
		}
	}
	return res
}

// LoadCache implements plugin.SessionStore.
func (i *InMemoryStore) LoadCache(id string) (v map[string]any, ok bool) {
	i.RLock()
	defer i.RUnlock()
	v, ok = i.cache[id]
	return
}

// LoadSession implements plugin.SessionStore.
func (i *InMemoryStore) LoadSession(sessionId uuid.UUID) (session *share.Session, ok bool) {
	i.RLock()
	defer i.RUnlock()
	session, ok = i.session[sessionId]
	if !ok {
		return
	}
	if time.Now().After(session.Expire) {
		go i.DeleteSession(sessionId)
		ok = false
		session = nil
		return
	}
	session.IsNew = false
	return
}

// LoadUser implements plugin.SessionStore.
func (i *InMemoryStore) LoadUser(id string, provider string) (val map[string]any, ok bool) {
	i.RLock()
	defer i.RUnlock()
	ok = false
	if v, o := i.users[id+"_"+provider]; o {
		val = v.Data
		ok = true
	}

	return
}

// LoadUsers implements plugin.SessionStore.
func (i *InMemoryStore) LoadUsers(provider string) (res []map[string]any, ok bool) {
	i.RLock()
	defer i.RUnlock()
	ok = true
	res = make([]map[string]any, 0)
	for _, val := range i.users {
		if val.Provider == provider {
			res = append(res, val.Data)
		}
	}
	return
}

// LoadAllUsers возвращает данные всех пользователей хранилища.
func (i *InMemoryStore) LoadAllUsers() (res []map[string]any, ok bool) {
	i.RLock()
	defer i.RUnlock()
	ok = true
	res = make([]map[string]any, 0, len(i.users))
	for _, val := range i.users {
		res = append(res, val.Data)
	}
	return
}

// ListUsers возвращает пользователей хранилища с идентификатором, провайдером и логином.
func (i *InMemoryStore) ListUsers() []map[string]any {
	i.RLock()
	defer i.RUnlock()
	res := make([]map[string]any, 0, len(i.users))
	for _, val := range i.users {
		row := map[string]any{
			"ck_id":         val.Id,
			"ck_d_provider": val.Provider,
			"cv_login":      val.Login,
		}
		for k, v := range val.Data {
			row["data_"+k] = v
		}
		if val.Data != nil {
			if actions, ok := val.Data["ca_actions"].([]any); ok {
				row["cv_actions"] = joinAny(actions)
			}
			if deps, ok := val.Data["ca_department"].([]any); ok {
				row["cv_departments"] = joinAny(deps)
			}
		}
		res = append(res, row)
	}
	return res
}

// ListSessions возвращает открытые сессии хранилища.
func (i *InMemoryStore) ListSessions() []map[string]any {
	i.RLock()
	defer i.RUnlock()
	res := make([]map[string]any, 0, len(i.session))
	now := time.Now()
	for _, sess := range i.session {
		if sess == nil || now.After(sess.Expire) {
			continue
		}
		res = append(res, sessionRow(sess))
	}
	return res
}

func sessionRow(sess *share.Session) map[string]any {
	row := map[string]any{
		"id":         sess.Id,
		"login":      sess.Login,
		"provider":   sess.Provider,
		"session_id": sess.SessionId.String(),
	}
	for k, v := range sess.Data {
		row[k] = v
	}
	return row
}

func joinAny(items []any) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		parts = append(parts, stringify(item))
	}
	return strings.Join(parts, ", ")
}

func stringify(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

// SaveCache implements plugin.SessionStore.
func (i *InMemoryStore) SaveCache(id string, data map[string]any) bool {
	i.Lock()
	defer i.Unlock()
	i.cache[id] = data
	return true
}

// SaveUser implements plugin.SessionStore.
func (i *InMemoryStore) SaveUser(id string, provider string, login string, data map[string]any) bool {
	i.Lock()
	defer i.Unlock()
	i.users[id+"_"+provider] = User{
		Id:       id,
		Provider: provider,
		Login:    login,
		Data:     data,
	}
	return true
}

func NewInMemoryStore() plugin.SessionStore {
	res := InMemoryStore{
		session: make(map[uuid.UUID]*share.Session),
		users:   make(map[string]User),
		cache:   make(map[string]map[string]any),
	}

	go func() {
		wait := time.Second * 5
		for now := range time.Tick(wait) {
			needDelete := make(uuid.UUIDs, 0)
			res.RLock()
			for k, s := range res.session {
				if now.After(s.Expire) {
					needDelete = append(needDelete, k)
				}
			}
			res.RUnlock()
			if len(needDelete) > 0 {
				res.Lock()
				for _, k := range needDelete {
					delete(res.session, k)
				}
				res.Unlock()
			}
		}
	}()

	return &res
}
