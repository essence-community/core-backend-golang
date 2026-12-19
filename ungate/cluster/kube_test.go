package cluster

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestKubeWithoutHost(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	t.Setenv("KUBERNETES_SERVICE_PORT", "")

	dir := t.TempDir()
	certs := writeCerts(t, dir)
	port := freePort(t)
	node, err := Start(Config{
		Enable: true, Node: "a", Port: port, Cert: certs.cert, Key: certs.key, CA: certs.ca,
		Servers: []Server{{Name: "b", Addr: "", Port: port}},
	})
	if err != nil || node == nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(node.Stop)
	time.Sleep(50 * time.Millisecond)
	if hits.Load() != 0 {
		t.Fatalf("api calls %d", hits.Load())
	}
	foundSelf, foundPeer := false, false
	for _, item := range node.Servers() {
		if item.Name == "a" && item.Addr == "127.0.0.1" && item.Port == port {
			foundSelf = true
		}
		if item.Name == "b" && item.Addr == "127.0.0.1" {
			foundPeer = true
		}
	}
	if !foundSelf || !foundPeer {
		t.Fatalf("servers %+v", node.Servers())
	}
}

func TestKubeDiscovery(t *testing.T) {
	t.Setenv("KUBERNETES_OPERATION_SLEEP", "")
	if PollInterval() != 5*time.Second {
		t.Fatalf("interval %s", PollInterval())
	}
	var hits atomic.Int32
	var listMode atomic.Int32
	listMode.Store(1)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/namespaces/default/pods/a", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"metadata": map[string]any{"name": "a", "labels": map[string]string{"app": "gate"}},
			"status":   map[string]any{"podIP": "10.0.0.1"},
		})
	})
	mux.HandleFunc("/api/v1/namespaces/default/pods", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch listMode.Load() {
		case 0:
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
		case 2:
			w.WriteHeader(http.StatusForbidden)
		case 4:
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{
				{"metadata": map[string]any{"name": "a"}, "status": map[string]any{"podIP": "10.0.0.1"}},
			}})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{
				{"metadata": map[string]any{"name": "a"}, "status": map[string]any{"podIP": "10.0.0.1"}},
				{"metadata": map[string]any{"name": "b"}, "status": map[string]any{"podIP": "10.0.0.2"}},
			}})
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	host, portAPI := splitHost(t, srv.URL)
	token := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(token, []byte("tok"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KUBERNETES_SERVICE_HOST", host)
	t.Setenv("KUBERNETES_SERVICE_PORT", portAPI)
	t.Setenv("KUBERNETES_MASTER_PROTOCOL", "http")
	t.Setenv("KUBERNETES_NAMESPACE", "default")
	t.Setenv("KUBERNETES_LABELS", "")
	t.Setenv("SA_TOKEN_FILE", token)
	t.Setenv("KUBERNETES_OPERATION_SLEEP", "40")

	dir := t.TempDir()
	certs := writeCerts(t, dir)
	port := freePort(t)
	node, err := Start(Config{Enable: true, Node: "a", Port: port, Cert: certs.cert, Key: certs.key, CA: certs.ca, Retry: 20 * time.Millisecond})
	if err != nil || node == nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(node.Stop)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if hasServer(node, "b", "10.0.0.2") && hasServer(node, "a", "10.0.0.1") && node.Dialed("b") {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !hasServer(node, "b", "10.0.0.2") || !node.Dialed("b") {
		t.Fatalf("peer %+v dialed %v", node.Servers(), node.Dialed("b"))
	}

	listMode.Store(0)
	time.Sleep(120 * time.Millisecond)
	if !hasServer(node, "b", "10.0.0.2") {
		t.Fatal("empty list cleared servers")
	}

	listMode.Store(1)
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if hasServer(node, "b", "10.0.0.2") {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	listMode.Store(4)
	deadline = time.Now().Add(2 * time.Second)
	gone := false
	for time.Now().Before(deadline) {
		if !hasServer(node, "b", "10.0.0.2") && hasServer(node, "a", "10.0.0.1") {
			gone = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !gone {
		t.Fatalf("peer stayed %+v", node.Servers())
	}

	listMode.Store(2)
	time.Sleep(80 * time.Millisecond)
	before := hits.Load()
	time.Sleep(150 * time.Millisecond)
	if hits.Load() != before {
		t.Fatalf("poll continued after 4xx: %d -> %d", before, hits.Load())
	}
}

func TestKubeOwnPod4xx(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/namespaces/default/pods/a", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	host, portAPI := splitHost(t, srv.URL)
	token := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(token, []byte("tok"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KUBERNETES_SERVICE_HOST", host)
	t.Setenv("KUBERNETES_SERVICE_PORT", portAPI)
	t.Setenv("KUBERNETES_MASTER_PROTOCOL", "http")
	t.Setenv("SA_TOKEN_FILE", token)
	t.Setenv("KUBERNETES_LABELS", "app=gate")
	t.Setenv("KUBERNETES_OPERATION_SLEEP", "40")

	dir := t.TempDir()
	certs := writeCerts(t, dir)
	port := freePort(t)
	node, err := Start(Config{Enable: true, Node: "a", Port: port, Addr: "10.9.9.9", Cert: certs.cert, Key: certs.key, CA: certs.ca})
	if err != nil || node == nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(node.Stop)
	time.Sleep(80 * time.Millisecond)
	if !hasServer(node, "a", "10.9.9.9") {
		t.Fatalf("self %+v", node.Servers())
	}
}

func TestKubeNetworkRetry(t *testing.T) {
	var hits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/namespaces/default/pods/a", func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			hj, ok := w.(http.Hijacker)
			if !ok {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			conn, _, err := hj.Hijack()
			if err != nil {
				return
			}
			_ = conn.Close()
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"metadata": map[string]any{"name": "a"},
			"status":   map[string]any{"podIP": "10.0.0.8"},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	host, portAPI := splitHost(t, srv.URL)
	token := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(token, []byte("tok"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KUBERNETES_SERVICE_HOST", host)
	t.Setenv("KUBERNETES_SERVICE_PORT", portAPI)
	t.Setenv("KUBERNETES_MASTER_PROTOCOL", "http")
	t.Setenv("SA_TOKEN_FILE", token)
	t.Setenv("KUBERNETES_LABELS", "")
	t.Setenv("KUBERNETES_OPERATION_SLEEP", "40")

	dir := t.TempDir()
	certs := writeCerts(t, dir)
	port := freePort(t)
	node, err := Start(Config{Enable: true, Node: "a", Port: port, Cert: certs.cert, Key: certs.key, CA: certs.ca})
	if err != nil || node == nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(node.Stop)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if hasServer(node, "a", "10.0.0.8") {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("retry missed %+v hits %d", node.Servers(), hits.Load())
}

func hasServer(n *Node, name, addr string) bool {
	for _, item := range n.Servers() {
		if item.Name == name && item.Addr == addr {
			return true
		}
	}
	return false
}

func splitHost(t *testing.T, raw string) (string, string) {
	t.Helper()
	u, err := http.NewRequest(http.MethodGet, raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	return u.URL.Hostname(), u.URL.Port()
}
