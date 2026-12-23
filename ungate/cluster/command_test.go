package cluster

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"share/plugin"
	"share/utils"
	"ungate/cluster/clusterv1"
	"ungate/http/notify"
	"ungate/http/session"
)

func TestExecuteDropAndUnknown(t *testing.T) {
	if _, err := Execute("destroyProvider", []byte(`{"nameContext":"gate","name":"missing"}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := Execute("nope", nil); err == nil {
		t.Fatal("unknown command")
	}

	dir := t.TempDir()
	certs := writeCerts(t, dir)
	port := freePort(t)
	node, err := Start(Config{Enable: true, Node: "a", Port: port, Cert: certs.cert, Key: certs.key, CA: certs.ca, Handle: Execute})
	if err != nil || node == nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(node.Stop)
	pong := pushOnce(t, certs, port, "nope", nil)
	if pong.GetStatus() != clusterv1.Status_Error || pong.GetRequestId() != "req-1" {
		t.Fatalf("pong %+v", pong)
	}
}

func TestSaveSessionMemory(t *testing.T) {
	store := session.NewInMemoryStore()
	prev := lookupStore
	lookupStore = func(context string) plugin.SessionStore {
		if context == "gate" {
			return store
		}
		return nil
	}
	t.Cleanup(func() { lookupStore = prev })

	id := uuid.New()
	payload, _ := json.Marshal(map[string]any{
		"context": "gate",
		"table":   "t_session",
		"entity": map[string]any{
			"session_id": id.String(),
			"id":         "ann",
			"provider":   "ad",
			"login":      "ann",
		},
	})
	if _, err := Execute("saveSessCtl", payload); err != nil {
		t.Fatal(err)
	}
	sess, ok := store.LoadSession(id)
	if !ok || sess.Id != "ann" {
		t.Fatalf("session %+v %v", sess, ok)
	}
	missing, _ := json.Marshal(map[string]any{
		"context": "other",
		"table":   "t_session",
		"entity":  map[string]any{"session_id": uuid.NewString(), "id": "bob"},
	})
	if _, err := Execute("saveSessCtl", missing); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.LoadSession(id); !ok {
		t.Fatal("other context wrote store")
	}
}

func TestGetWsUsers(t *testing.T) {
	store := session.NewInMemoryStore()
	secret := []byte("secret")
	notify.Default.AddStore(store, secret)
	sess, _ := store.CreateSession("ann", "ad", time.Hour, "", nil, nil)
	store.SaveSession(sess)
	signed := sess.SessionId.String() + "." + utils.CreateSign(sess.SessionId, secret)
	srv := httptest.NewServer(http.HandlerFunc(notify.Default.ServeHTTP))
	t.Cleanup(srv.Close)
	u := "ws" + strings.TrimPrefix(srv.URL, "http") + "/?session=" + signed
	conn, _, err := websocket.DefaultDialer.Dial(u, http.Header{"Sec-WebSocket-Protocol": []string{"notification"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if len(notify.Default.Users("ad")) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	raw, err := Execute("getWsUsers", []byte(`{"nameProvider":"ad"}`))
	if err != nil {
		t.Fatal(err)
	}
	var body struct {
		Users []string `json:"users"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, id := range body.Users {
		if id == "ann" {
			found = true
		}
	}
	if !found {
		t.Fatalf("users %v", body.Users)
	}
}

func pushOnce(t *testing.T, certs testCerts, port int, query string, data []byte) *clusterv1.PongResponse {
	t.Helper()
	tlsCfg, err := clientTLS(certs.cert, certs.key, certs.ca)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := grpc.NewClient("127.0.0.1:"+strconv.Itoa(port), grpc.WithTransportCredentials(credentials.NewTLS(tlsCfg)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	stream, err := clusterv1.NewClusterClient(conn).Push(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := stream.Send(&clusterv1.NotifyRequest{Query: query, RequestId: "req-1", Data: data}); err != nil {
		t.Fatal(err)
	}
	pong, err := stream.Recv()
	if err != nil {
		t.Fatal(err)
	}
	return pong
}
