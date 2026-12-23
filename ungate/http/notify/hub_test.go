package notify

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"share"
	"share/plugin"
	"share/utils"
	"strings"
	"testing"
	"time"
	"ungate/http/session"

	"github.com/gorilla/websocket"
)

func TestConnect(t *testing.T) {
	hub, store, secret, srv := startHub(t)
	sess := saveSession(store, "ann", "ad", time.Hour, nil)
	signed := sess.SessionId.String() + "." + utils.CreateSign(sess.SessionId, secret)

	conn := dial(t, srv.URL, signed)
	defer conn.Close()
	waitUsers(t, hub, "", 1)

	bad := dial(t, srv.URL, sess.SessionId.String()+"."+utils.CreateSign(sess.SessionId, []byte("other")))
	_, _, err := bad.ReadMessage()
	if !closed(err, closeCode) {
		t.Fatalf("bad sign %v", err)
	}
	_ = bad.Close()

	missing := dial(t, srv.URL, "11111111-1111-1111-1111-111111111111."+utils.CreateSign(sess.SessionId, secret))
	_, _, err = missing.ReadMessage()
	if !closed(err, closeCode) {
		t.Fatalf("missing %v", err)
	}
	_ = missing.Close()

	_, resp, err := websocket.DefaultDialer.Dial(wsURL(srv.URL, ""), http.Header{"Sec-WebSocket-Protocol": []string{"notification"}})
	if err == nil || (resp != nil && resp.StatusCode == http.StatusSwitchingProtocols) {
		t.Fatal("empty session accepted")
	}

	second := dial(t, srv.URL, signed)
	defer second.Close()
	waitUsers(t, hub, "", 2)
	hub.Send("ann", "ad", "both")
	if got := readText(t, conn); got != "both" {
		t.Fatal(got)
	}
	if got := readText(t, second); got != "both" {
		t.Fatal(got)
	}
	_ = second.Close()
	waitUsers(t, hub, "", 1)
	hub.Send("ann", "ad", "left")
	if got := readText(t, conn); got != "left" {
		t.Fatal(got)
	}
}

func TestSend(t *testing.T) {
	hub, store, secret, srv := startHub(t)
	a := saveSession(store, "ann", "ad", time.Hour, nil)
	b := saveSession(store, "bob", "pko", time.Hour, nil)
	ca := dial(t, srv.URL, sign(a, secret))
	cb := dial(t, srv.URL, sign(b, secret))
	defer ca.Close()
	defer cb.Close()
	waitUsers(t, hub, "", 2)

	hub.Send("ann", "ad", "only-ann")
	if got := readText(t, ca); got != "only-ann" {
		t.Fatal(got)
	}
	hub.Send("bob", "pko", "only-bob")
	if got := readText(t, cb); got != "only-bob" {
		t.Fatal(got)
	}

	hub.SendAll("all")
	if readText(t, ca) != "all" || readText(t, cb) != "all" {
		t.Fatal("all")
	}

	users := hub.Users("ad")
	if len(users) != 1 || users[0] != "ann" {
		t.Fatalf("users %v", users)
	}
	dup := dial(t, srv.URL, sign(a, secret))
	defer dup.Close()
	waitUsers(t, hub, "ad", 2)
}

func TestReloadAndExpire(t *testing.T) {
	hub, store, secret, srv := startHub(t)
	hub.check = 20 * time.Millisecond
	hub.StartCheck()
	sess := saveSession(store, "ann", "ad", time.Hour, map[string]any{"cv_name": "session"})
	store.SaveUser("ann", "ad", "ann", map[string]any{"cv_name": "catalog", "ck_id": "ann"})
	conn := dial(t, srv.URL, sign(sess, secret))
	defer conn.Close()
	waitUsers(t, hub, "", 1)

	hub.UpdateUserInfo("ad", "ann")
	var payload []map[string]any
	if err := json.Unmarshal([]byte(readText(t, conn)), &payload); err != nil {
		t.Fatal(err)
	}
	data := payload[0]["data"].(map[string]any)
	if payload[0]["event"] != "reloaduser" || data["cv_name"] != "catalog" || data["session"] != sign(sess, secret) {
		t.Fatalf("%v", payload)
	}

	store.DeleteSession(sess.SessionId)
	_, _, err := conn.ReadMessage()
	if !closed(err, closeCode) {
		t.Fatalf("expire %v", err)
	}
}

func TestMaskAndWrap(t *testing.T) {
	hub, store, secret, _ := startHub(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/plain", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	srv := httptest.NewServer(hub.Wrap(mux))
	t.Cleanup(srv.Close)
	resp, err := http.Get(srv.URL + "/plain")
	if err != nil || resp.StatusCode != 200 {
		t.Fatal(err)
	}
	_ = resp.Body.Close()

	sess := saveSession(store, "ann", "ad", time.Hour, nil)
	conn := dial(t, srv.URL, sign(sess, secret))
	defer conn.Close()
	waitUsers(t, hub, "", 1)

	start := time.Now()
	hub.SetMask(true)
	msg := readJSON(t, conn)
	if time.Since(start) < 10*time.Millisecond || msg["event"] != "mask" || msg["data"].(map[string]any)["action"] != "block" {
		t.Fatalf("%v", msg)
	}

	hub.SetMask(true)
	hub.SendAll("probe")
	if got := readText(t, conn); got != "probe" {
		t.Fatal(got)
	}

	start = time.Now()
	hub.SetMask(false)
	msg = readJSON(t, conn)
	if time.Since(start) < 500*time.Millisecond || msg["data"].(map[string]any)["action"] != "unblock" {
		t.Fatalf("%v", msg)
	}
}

func startHub(t *testing.T) (*Hub, plugin.SessionStore, []byte, *httptest.Server) {
	t.Helper()
	hub := New()
	store := session.NewInMemoryStore()
	secret := []byte("secret")
	hub.AddStore(store, secret)
	srv := httptest.NewServer(http.HandlerFunc(hub.ServeHTTP))
	t.Cleanup(srv.Close)
	return hub, store, secret, srv
}

func saveSession(store plugin.SessionStore, id, provider string, d time.Duration, data map[string]any) *share.Session {
	if data == nil {
		data = map[string]any{}
	}
	sess, _ := store.CreateSession(id, provider, d, "", nil, data)
	store.SaveSession(sess)
	return sess
}

func sign(sess *share.Session, secret []byte) string {
	return sess.SessionId.String() + "." + utils.CreateSign(sess.SessionId, secret)
}

func dial(t *testing.T, base, session string) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.DefaultDialer.Dial(wsURL(base, session), http.Header{"Sec-WebSocket-Protocol": []string{"notification"}})
	if err != nil {
		t.Fatal(err)
	}
	return conn
}

func wsURL(base, session string) string {
	u := "ws" + strings.TrimPrefix(base, "http") + "/"
	if session != "" {
		u += "?session=" + session
	}
	return u
}

func readText(t *testing.T, conn *websocket.Conn) string {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, raw, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func readJSON(t *testing.T, conn *websocket.Conn) map[string]any {
	t.Helper()
	var payload []map[string]any
	if err := json.Unmarshal([]byte(readText(t, conn)), &payload); err != nil || len(payload) != 1 {
		t.Fatal(err, payload)
	}
	return payload[0]
}

func closed(err error, code int) bool {
	ce, ok := err.(*websocket.CloseError)
	return ok && ce.Code == code && ce.Text == closeText
}

func waitUsers(t *testing.T, hub *Hub, provider string, n int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if len(hub.Users(provider)) == n {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("users %d want %d", len(hub.Users(provider)), n)
}
