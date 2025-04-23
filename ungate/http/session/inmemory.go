package session

import (
	"share"
	"share/plugin"
	"sync"
	"time"

	"github.com/google/uuid"
)

type User struct {
	Provider string
	Id       string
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
func (i *InMemoryStore) CreateSession(id string, provider string, duration time.Duration, data map[string]any) (session *share.Session, ok bool) {
	i.Lock()
	defer i.Unlock()
	sess := share.NewSession()
	sess.Id = id
	sess.Provider = provider
	sess.Data = data
	sess.IsNew = true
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
