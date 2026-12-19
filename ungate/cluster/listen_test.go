package cluster

import (
	"context"
	"strconv"
	"testing"
	"time"

	"ungate/cluster/clusterv1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func TestListenRequiresCA(t *testing.T) {
	dir := t.TempDir()
	certs := writeCerts(t, dir)
	port := freePort(t)
	node, err := Start(Config{
		Enable: true,
		Node:   "a",
		Port:   port,
		Cert:   certs.cert,
		Key:    certs.key,
	})
	if err != nil {
		t.Fatal(err)
	}
	if node != nil || node.Listening() {
		t.Fatal("listener started without ca")
	}
	node, err = Start(Config{Enable: true, Node: "a", Cert: certs.cert, Key: certs.key, CA: certs.ca})
	if err != nil {
		t.Fatal(err)
	}
	if node != nil {
		t.Fatal("listener started without port")
	}
}

func TestForeignCertRejected(t *testing.T) {
	goodDir := t.TempDir()
	badDir := t.TempDir()
	good := writeCerts(t, goodDir)
	bad := writeCerts(t, badDir)
	port := freePort(t)
	node, err := Start(Config{Enable: true, Node: "a", Port: port, Cert: good.cert, Key: good.key, CA: good.ca})
	if err != nil {
		t.Fatal(err)
	}
	if node == nil || !node.Listening() {
		t.Fatal("listener")
	}
	t.Cleanup(node.Stop)

	tlsCfg, err := clientTLS(bad.cert, bad.key, bad.ca)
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
	cli := clusterv1.NewClusterClient(conn)
	stream, err := cli.Push(ctx)
	if err == nil {
		_, err = stream.Recv()
	}
	if err == nil {
		t.Fatal("foreign cert accepted")
	}

	okTLS, err := clientTLS(good.cert, good.key, good.ca)
	if err != nil {
		t.Fatal(err)
	}
	okConn, err := grpc.NewClient("127.0.0.1:"+strconv.Itoa(port), grpc.WithTransportCredentials(credentials.NewTLS(okTLS)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = okConn.Close() })
	okCtx, okCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer okCancel()
	okStream, err := clusterv1.NewClusterClient(okConn).Push(okCtx)
	if err != nil {
		t.Fatal(err)
	}
	if err := okStream.Send(&clusterv1.NotifyRequest{Query: "ping", RequestId: "1"}); err != nil {
		t.Fatal(err)
	}
}
