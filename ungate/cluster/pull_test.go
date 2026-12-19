package cluster

import (
	"context"
	"strconv"
	"testing"
	"time"

	"ungate/cluster/clusterv1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
)

func TestPullKeepsStreamAndDelivers(t *testing.T) {
	dir := t.TempDir()
	certs := writeCerts(t, dir)
	port := freePort(t)
	node, err := Start(Config{Enable: true, Node: "a", Port: port, Cert: certs.cert, Key: certs.key, CA: certs.ca})
	if err != nil || node == nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(node.Stop)

	tlsCfg, err := clientTLS(certs.cert, certs.key, certs.ca)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := grpc.NewClient("127.0.0.1:"+strconv.Itoa(port), grpc.WithTransportCredentials(credentials.NewTLS(tlsCfg)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ctx = metadata.AppendToOutgoingContext(ctx, "node", "b")
	stream, err := clusterv1.NewClusterClient(conn).Pull(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := stream.Send(&clusterv1.PingRequest{RequestId: "1"}); err != nil {
		t.Fatal(err)
	}
	type got struct {
		resp *clusterv1.NotifyResponse
		err  error
	}
	done := make(chan got, 1)
	go func() {
		resp, err := stream.Recv()
		done <- got{resp: resp, err: err}
	}()
	select {
	case item := <-done:
		t.Fatalf("empty pull closed: %v", item.err)
	case <-time.After(200 * time.Millisecond):
	}

	node.offer("b", "setMask", []byte(`{"mask":true}`))
	select {
	case item := <-done:
		if item.err != nil {
			t.Fatal(item.err)
		}
		if item.resp.GetQuery() != "setMask" || string(item.resp.GetData()) != `{"mask":true}` {
			t.Fatalf("notify %+v", item.resp)
		}
		if item.resp.GetStatus() != clusterv1.Status_Success {
			t.Fatalf("status %v", item.resp.GetStatus())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("queued command missing")
	}
}
