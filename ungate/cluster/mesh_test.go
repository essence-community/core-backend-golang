package cluster

import (
	"testing"
	"time"

	"ungate/cluster/clusterv1"
)

func TestTwoNodesPush(t *testing.T) {
	dir := t.TempDir()
	certs := writeCerts(t, dir)
	portA := freePort(t)
	portB := freePort(t)
	got := make(chan string, 4)
	handle := func(query string, data []byte) ([]byte, error) {
		got <- query
		return []byte(`{"ok":true}`), nil
	}
	b, err := Start(Config{
		Enable: true, Node: "b", Port: portB, Cert: certs.cert, Key: certs.key, CA: certs.ca,
		Retry: 50 * time.Millisecond, Handle: handle,
		Servers: []Server{{Name: "a", Addr: "127.0.0.1", Port: portA}, {Name: "b", Addr: "127.0.0.1", Port: portB}},
	})
	if err != nil || b == nil {
		t.Fatalf("start b: %v", err)
	}
	t.Cleanup(b.Stop)
	a, err := Start(Config{
		Enable: true, Node: "a", Port: portA, Cert: certs.cert, Key: certs.key, CA: certs.ca,
		Retry: 50 * time.Millisecond, Handle: handle,
		Servers: []Server{{Name: "a", Addr: "127.0.0.1", Port: portA}, {Name: "b", Addr: "127.0.0.1", Port: portB}},
	})
	if err != nil || a == nil {
		t.Fatalf("start a: %v", err)
	}
	t.Cleanup(a.Stop)

	pong := waitCall(t, a, "b", "reloadProvider")
	if pong.GetStatus() != clusterv1.Status_Success {
		t.Fatalf("pong %v %s", pong.GetStatus(), pong.GetError())
	}
	select {
	case query := <-got:
		if query != "reloadProvider" {
			t.Fatalf("query %s", query)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("push did not arrive")
	}
	if a.Dialed("a") || b.Dialed("b") {
		t.Fatal("dialed own name")
	}
	if !a.Dialed("b") {
		t.Fatal("peer was not dialed")
	}
	if b.LastPeer() != "a" && a.LastPeer() != "b" {
		t.Fatalf("metadata node a=%s b=%s", a.LastPeer(), b.LastPeer())
	}

	b.Stop()
	b, err = Start(Config{
		Enable: true, Node: "b", Port: portB, Cert: certs.cert, Key: certs.key, CA: certs.ca,
		Retry: 50 * time.Millisecond, Handle: handle,
		Servers: []Server{{Name: "a", Addr: "127.0.0.1", Port: portA}},
	})
	if err != nil || b == nil {
		t.Fatalf("restart b: %v", err)
	}
	t.Cleanup(b.Stop)
	pong = waitCall(t, a, "b", "reloadProvider")
	if pong.GetStatus() != clusterv1.Status_Success {
		t.Fatalf("reconnect pong %v %s", pong.GetStatus(), pong.GetError())
	}
}

func waitCall(t *testing.T, n *Node, peer, query string) *clusterv1.PongResponse {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	var last error
	for time.Now().Before(deadline) {
		pong, err := n.Call(peer, query, nil)
		if err == nil {
			return pong
		}
		last = err
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("call %s: %v", peer, last)
	return nil
}
