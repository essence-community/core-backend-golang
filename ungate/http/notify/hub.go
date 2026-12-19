package notify

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"share"
	"share/plugin"
	"share/utils"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

const closeText = "Session not found, specified query requires authentication"

const closeCode = 4001

// Store — хранилище сессий контекста и секрет подписи параметра.
type Store struct {
	Sessions plugin.SessionStore
	Secret   []byte
}

type client struct {
	ws      *websocket.Conn
	write   sync.Mutex
	session *share.Session
	signed  string
	hash    string
	key     string
	store   plugin.SessionStore
}

// Hub хранит открытые WebSocket уведомлений.
type Hub struct {
	mu       sync.Mutex
	clients  map[string]map[string]*client
	stores   []Store
	check    time.Duration
	maskOn   time.Duration
	maskOff  time.Duration
	masked   bool
	checking sync.Once
	upgrader websocket.Upgrader
}

// Default — хаб процесса HTTP.
var Default = New()

// New создаёт хаб с боевыми интервалами.
func New() *Hub {
	return &Hub{
		clients: map[string]map[string]*client{},
		check:   30 * time.Second,
		maskOn:  10 * time.Millisecond,
		maskOff: 500 * time.Millisecond,
		upgrader: websocket.Upgrader{
			Subprotocols: []string{"notification"},
			CheckOrigin:  func(*http.Request) bool { return true },
		},
	}
}

// AddStore добавляет хранилище контекста маршрута.
func (h *Hub) AddStore(sessions plugin.SessionStore, secret []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.stores = append(h.stores, Store{Sessions: sessions, Secret: secret})
}

// Wrap отдаёт upgrade подпротокола notification хабу, остальное — next.
func (h *Hub) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if websocket.IsWebSocketUpgrade(r) && wantsNotify(r) {
			h.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func wantsNotify(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Sec-WebSocket-Protocol"), ",") {
		if strings.TrimSpace(part) == "notification" {
			return true
		}
	}
	return false
}

// ServeHTTP принимает WebSocket уведомлений.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("session")
	if raw == "" {
		http.Error(w, "session required", http.StatusBadRequest)
		return
	}
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	sess, store, signed, ok := h.lookup(raw)
	if !ok {
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(closeCode, closeText), time.Now().Add(time.Second))
		_ = conn.Close()
		zap.L().Debug("notification close", zap.String("reason", "session"))
		return
	}
	c := &client{ws: conn, session: sess, signed: signed, hash: newHash(), store: store}
	c.key = sess.Id + ":" + sess.Provider
	h.mu.Lock()
	bucket := h.clients[c.key]
	if bucket == nil {
		bucket = map[string]*client{}
		h.clients[c.key] = bucket
	}
	bucket[c.hash] = c
	h.mu.Unlock()
	zap.L().Info("notification connect", zap.String("user", sess.Id), zap.String("provider", sess.Provider))
	go h.read(c)
}

func (h *Hub) lookup(raw string) (*share.Session, plugin.SessionStore, string, bool) {
	idText, sign, found := strings.Cut(raw, ".")
	if !found {
		return nil, nil, "", false
	}
	id, err := uuid.Parse(idText)
	if err != nil {
		return nil, nil, "", false
	}
	h.mu.Lock()
	stores := append([]Store{}, h.stores...)
	h.mu.Unlock()
	for _, store := range stores {
		if store.Sessions == nil || !utils.ValidSession(id, sign, store.Secret) {
			continue
		}
		if sess, ok := store.Sessions.LoadSession(id); ok && sess != nil {
			return sess, store.Sessions, raw, true
		}
	}
	return nil, nil, "", false
}

func (h *Hub) read(c *client) {
	defer h.drop(c)
	for {
		if _, _, err := c.ws.ReadMessage(); err != nil {
			return
		}
	}
}

func (h *Hub) drop(c *client) {
	h.mu.Lock()
	if bucket := h.clients[c.key]; bucket != nil {
		delete(bucket, c.hash)
		if len(bucket) == 0 {
			delete(h.clients, c.key)
		}
	}
	h.mu.Unlock()
	_ = c.ws.Close()
}

// Send шлёт текст соединениям, которые подходят под фильтр. Пустые поля фильтр не сужают.
func (h *Hub) Send(ckUser, nameProvider, text string) {
	h.write(h.pick(ckUser, nameProvider), text)
}

// SendAll шлёт текст каждому открытому соединению.
func (h *Hub) SendAll(text string) {
	h.write(h.pick("", ""), text)
}

// Users возвращает идентификатор пользователя каждого соединения. Повтор соединения даёт повтор id.
func (h *Hub) Users(nameProvider string) []string {
	var out []string
	for _, c := range h.pick("", nameProvider) {
		out = append(out, c.session.Id)
	}
	return out
}

// UpdateUserInfo шлёт reloaduser выбранным соединениям, если пользователь есть в каталоге.
func (h *Hub) UpdateUserInfo(nameProvider, ckUser string) {
	for _, c := range h.pick(ckUser, nameProvider) {
		user, ok := c.store.LoadUser(c.session.Id, c.session.Provider)
		if !ok {
			continue
		}
		data := map[string]any{}
		for k, v := range c.session.Data {
			data[k] = v
		}
		for k, v := range user {
			data[k] = v
		}
		data["session"] = c.signed
		raw, err := json.Marshal([]map[string]any{{"data": data, "event": "reloaduser"}})
		if err != nil {
			continue
		}
		h.write([]*client{c}, string(raw))
	}
}

// StartCheck раз в интервал закрывает соединения, чья сессия больше не читается.
func (h *Hub) StartCheck() {
	h.checking.Do(func() {
		go func() {
			for {
				time.Sleep(h.check)
				h.Check()
			}
		}()
	})
}

// Check закрывает соединения без живой сессии.
func (h *Hub) Check() {
	for _, c := range h.pick("", "") {
		if _, ok := c.store.LoadSession(c.session.SessionId); ok {
			continue
		}
		_ = c.ws.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(closeCode, closeText), time.Now().Add(time.Second))
		h.drop(c)
		zap.L().Debug("notification close", zap.String("reason", "expire"))
	}
}

// SetMask меняет флаг технических работ и планирует событие mask.
func (h *Hub) SetMask(on bool) {
	h.mu.Lock()
	if h.masked == on {
		h.mu.Unlock()
		return
	}
	h.masked = on
	wait := h.maskOff
	action, msg := "unblock", "Технические работы завершены, можете продолжать работу"
	if on {
		wait = h.maskOn
		action, msg = "block", "Проводятся технические работы. Пожалуйста, подождите"
	}
	h.mu.Unlock()
	raw, _ := json.Marshal([]map[string]any{{
		"data":  map[string]any{"action": action, "msg": msg},
		"event": "mask",
	}})
	time.AfterFunc(wait, func() { h.SendAll(string(raw)) })
}

func (h *Hub) pick(ckUser, nameProvider string) []*client {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []*client
	for _, bucket := range h.clients {
		for _, c := range bucket {
			if ckUser != "" && c.session.Id != ckUser {
				continue
			}
			if nameProvider != "" && c.session.Provider != nameProvider {
				continue
			}
			out = append(out, c)
		}
	}
	return out
}

func (h *Hub) write(conns []*client, text string) {
	for _, c := range conns {
		c.write.Lock()
		err := c.ws.WriteMessage(websocket.TextMessage, []byte(text))
		c.write.Unlock()
		if err != nil {
			h.drop(c)
		}
	}
}

func newHash() string {
	var buf [6]byte
	_, _ = rand.Read(buf[:])
	return hex.EncodeToString(buf[:])
}
