package cluster

import (
	"encoding/json"
	"fmt"
	"share"
	"time"
	"ungate/http/ctrl"
	"ungate/http/notify"
	uplugin "ungate/plugin"

	"github.com/google/uuid"
)

var (
	liveNode    *Node
	lookupStore = ctrl.StoreByContext
)

// Bind запоминает узел процесса для команд списка серверов.
func Bind(n *Node) {
	liveNode = n
}

// Broadcast шлёт уже известную команду остальным узлам. Нет узла — выход без ошибки.
func Broadcast(query string, data []byte) error {
	if liveNode == nil {
		return nil
	}
	self := liveNode.cfg.Node
	var first error
	for _, srv := range liveNode.Servers() {
		if srv.Name == "" || srv.Name == self {
			continue
		}
		if _, err := liveNode.Call(srv.Name, query, data); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// Execute исполняет команду кластера. Неизвестное имя — ошибка.
func Execute(query string, data []byte) ([]byte, error) {
	var body map[string]any
	if len(data) > 0 {
		if err := json.Unmarshal(data, &body); err != nil {
			return nil, err
		}
	}
	if body == nil {
		body = map[string]any{}
	}
	mgr := uplugin.GetPluginManager()
	switch query {
	case "reloadProvider", "destroyProvider":
		return nil, mgr.DropProvider(asString(body["nameContext"]), asString(body["name"]))
	case "reloadAllProvider", "destroyAllProvider":
		return nil, mgr.DropContextProviders(asString(body["nameContext"]))
	case "reloadContext":
		return nil, mgr.ReloadContext(asString(body["name"]))
	case "reloadAllContext":
		return nil, mgr.ReloadAllContexts()
	case "sendNotification":
		notify.Default.Send(asString(body["ckUser"]), asString(body["nameProvider"]), asString(body["text"]))
		return nil, nil
	case "sendNotificationAll":
		notify.Default.SendAll(asString(body["text"]))
		return nil, nil
	case "setMask":
		notify.Default.SetMask(asBool(body["mask"]))
		return nil, nil
	case "getWsUsers":
		raw, err := json.Marshal(map[string]any{"users": notify.Default.Users(asString(body["nameProvider"]))})
		return raw, err
	case "saveSessCtl":
		return nil, saveSessCtl(body)
	case "saveServer":
		saveServer(body)
		return nil, nil
	case "savePropertyEntity":
		return nil, saveProperty(body)
	default:
		return nil, fmt.Errorf("unknown command %s", query)
	}
}

func saveSessCtl(body map[string]any) error {
	store := lookupStore(asString(body["context"]))
	if store == nil {
		return nil
	}
	entity, _ := body["entity"].(map[string]any)
	if entity == nil {
		entity = map[string]any{}
	}
	switch asString(body["table"]) {
	case "t_session":
		return saveSessionEntity(store, entity)
	case "t_user":
		id := asString(entity["id"])
		if id == "" {
			id = uuid.NewString()
		}
		data, _ := entity["data"].(map[string]any)
		if data == nil {
			data = entity
		}
		store.SaveUser(id, asString(entity["provider"]), asString(entity["login"]), data)
		return nil
	case "t_cache":
		id := asString(entity["id"])
		if id == "" {
			id = uuid.NewString()
		}
		data, _ := entity["data"].(map[string]any)
		if data == nil {
			data = entity
		}
		store.SaveCache(id, data)
		return nil
	default:
		return nil
	}
}

func saveSessionEntity(store interface {
	LoadSession(uuid.UUID) (*share.Session, bool)
	SaveSession(*share.Session) bool
}, entity map[string]any) error {
	sid := asString(entity["session_id"])
	if sid == "" {
		sid = asString(entity["id"])
	}
	id, err := uuid.Parse(sid)
	if err != nil {
		id = uuid.New()
	}
	sess, ok := store.LoadSession(id)
	if !ok || sess == nil {
		created := share.NewSession()
		created.SessionId = id
		created.Duration = time.Hour
		sess = &created
	}
	if v := asString(entity["id"]); v != "" && v != sid {
		sess.Id = v
	}
	if v := asString(entity["login"]); v != "" {
		sess.Login = v
	}
	if v := asString(entity["provider"]); v != "" {
		sess.Provider = v
	}
	if data, ok := entity["data"].(map[string]any); ok {
		sess.Data = data
	}
	if sess.Duration <= 0 {
		sess.Duration = time.Hour
	}
	sess.Expire = time.Now().Add(sess.Duration)
	store.SaveSession(sess)
	return nil
}

func saveServer(body map[string]any) {
	if liveNode == nil {
		return
	}
	name := asString(body["name"])
	if name == "" {
		name = asString(body["id"])
	}
	addr := asString(body["addr"])
	if addr == "" {
		addr = asString(body["ip"])
	}
	port := asInt(body["port"])
	liveNode.Upsert(Server{Name: name, Addr: addr, Port: port})
}

func saveProperty(body map[string]any) error {
	table := asString(body["table"])
	entity, _ := body["entity"].(map[string]any)
	if entity == nil {
		entity = body
	}
	switch table {
	case "t_servers":
		saveServer(entity)
		return nil
	case "t_context":
		name := asString(entity["name"])
		if name == "" {
			name = asString(body["name"])
		}
		return uplugin.GetPluginManager().ReloadContext(name)
	default:
		return nil
	}
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case fmt.Stringer:
		return t.String()
	default:
		return ""
	}
}

func asBool(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "true" || t == "1"
	default:
		return false
	}
}

func asInt(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case json.Number:
		n, _ := t.Int64()
		return int(n)
	default:
		return 0
	}
}