package main

import (
	"share"
	"share/error_gate"
	"share/plugin"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSoapRows(t *testing.T) {
	rows, err := soapRows([]byte(`<item><key>cn_user</key><value>15</value></item>`))
	if err != nil || len(rows) != 1 || rows[0]["cn_user"] != "15" {
		t.Fatalf("%v %v", rows, err)
	}
}

func TestCrm(t *testing.T) {
	cfg := share.NewConfig()
	cfg.Set("urlWSDL", "http://crm/ws")
	cfg.Set("queryAuth", "authUser")
	cfg.Set("queryMetaUsers", "users")
	cfg.Set("queryUsersActions", "actions")
	cfg.Set("queryUsersDepartments", "deps")
	cfg.Set("queryGetCrmUrl", "GetCrmUrl")
	cfg.Set("queryToken", "token")
	cfg.Set("urlCrmTemplate", "https://crm/{cv_host}/{cv_path}")
	cfg.Set("nsiGateUrl", "http://nsi")
	cfg.Set("audit", "1")
	cfg.Set("system", "7")
	pl, err := NewProviderPlugin("crm_ws_auth", cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := pl.(*ProviderPlugin)
	p.call = func(query string, params map[string]any) ([]map[string]any, error) {
		switch query {
		case "authUser":
			if params["cv_login"] == "ann" {
				return []map[string]any{{"cn_user": "15"}}, nil
			}
			return nil, nil
		case "users":
			return []map[string]any{{"ck_id": "15", "cv_login": "ann"}}, nil
		case "actions":
			return []map[string]any{{"ck_user": "15", "cv_actions": "3,4"}}, nil
		case "deps":
			return []map[string]any{{"ck_user": "15", "cv_departments": "a"}}, nil
		case "token":
			if params["cn_user"] == "15" {
				return []map[string]any{{"cv_host": "h", "cv_path": "p", "cv_token": "tok"}}, nil
			}
			return nil, nil
		case "down":
			return nil, errNo("net")
		default:
			return nil, errNo("net")
		}
	}
	p.get = func(rawURL string) (map[string]any, int, error) {
		if rawURL == "http://nsi/GetUrlDocReqList?" {
			return map[string]any{"nm_url": "https://nsi/[token]/list"}, 200, nil
		}
		return nil, 0, errNo("net")
	}
	store := &memStore{}
	if err = p.InitSessionStore(store); err != nil {
		t.Fatal(err)
	}
	if len(store.users) != 1 || store.users[0]["ca_actions"].([]any)[0] != 3 {
		t.Fatalf("catalog %#v", store.users)
	}

	ctx := newCtx(store)
	ctx.Action = plugin.AuthAction
	(*ctx.Query.GetInput())["cv_login"] = "ann"
	sess, perr := p.ProcessAuth(&ctx)
	if perr != nil || sess.Id != "15" || sess.Duration != time.Hour {
		t.Fatalf("auth %+v %v", sess, perr)
	}
	p.authQ = "down"
	if _, perr = p.ProcessAuth(&ctx); perr != error_gate.AUTH_CALL_REMOTE {
		t.Fatalf("remote %v", perr)
	}
	p.authQ = "authUser"

	ctx.Session = sess
	ctx.QueryName = "getcrmurl"
	res, perr := p.ProcessSingle(&ctx)
	if perr != nil {
		t.Fatal(perr)
	}
	row := (<-res.Result).(map[string]any)
	if row["cv_url"] != "https://crm/h/p" || row["cv_error"] != "" {
		t.Fatalf("crm %#v", row)
	}
	ctx.QueryName = "geturlfornsi"
	res, perr = p.ProcessSingle(&ctx)
	if perr != nil {
		t.Fatal(perr)
	}
	row = (<-res.Result).(map[string]any)
	if row["cv_url"] != "https://nsi/tok/list" {
		t.Fatalf("nsi %#v", row)
	}
	ctx.QueryName = "other"
	if _, perr = p.ProcessSingle(&ctx); perr != error_gate.NOTFOUND_QUERY {
		t.Fatalf("missing %v", perr)
	}
}

type errNo string

func (e errNo) Error() string { return string(e) }

type memStore struct{ users []map[string]any }

func (m *memStore) CreateSession(id, provider string, duration time.Duration, login string, action []string, data map[string]any) (*share.Session, bool) {
	s := share.NewSession()
	s.Id, s.Provider, s.Login, s.Action, s.Data, s.Duration = id, provider, login, action, data, duration
	return &s, true
}
func (m *memStore) LoadSession(uuid.UUID) (*share.Session, bool) { return nil, false }
func (m *memStore) SaveSession(*share.Session) bool              { return true }
func (m *memStore) DeleteSession(uuid.UUID) bool                 { return true }
func (m *memStore) IsExpire(uuid.UUID) bool                      { return false }
func (m *memStore) IsExpires([]uuid.UUID) uuid.UUIDs             { return nil }
func (m *memStore) SaveUser(id, _, login string, data map[string]any) bool {
	data["ck_id"] = id
	data["cv_login"] = login
	m.users = append(m.users, data)
	return true
}
func (m *memStore) DeleteUser(string, string) bool                 { return true }
func (m *memStore) LoadUser(string, string) (map[string]any, bool) { return nil, false }
func (m *memStore) LoadUsers(string) ([]map[string]any, bool)      { return m.users, true }
func (m *memStore) SaveCache(string, map[string]any) bool          { return true }
func (m *memStore) DeleteCache(string) bool                        { return true }
func (m *memStore) LoadCache(string) (map[string]any, bool)        { return nil, false }

func newCtx(store *memStore) plugin.Context {
	ctx := plugin.NewContext()
	ctx.SessionStore = store
	return ctx
}
