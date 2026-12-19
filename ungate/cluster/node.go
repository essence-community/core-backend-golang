package cluster

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"ungate/cluster/clusterv1"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
)

// Node — слушатель и исходящая сетка кластера этого процесса.
type Node struct {
	cfg      Config
	mu       sync.Mutex
	grpc     *grpc.Server
	lis      net.Listener
	handle   func(query string, data []byte) ([]byte, error)
	servers  map[string]Server
	loops    map[string]context.CancelFunc
	links    map[string]*link
	queues   map[string]chan queued
	dialed   map[string]bool
	lastPeer string
	ctx      context.Context
	cancel   context.CancelFunc
	clusterv1.UnimplementedClusterServer
}

type link struct {
	conn    *grpc.ClientConn
	push    clusterv1.Cluster_PushClient
	sendMu  sync.Mutex
	waitMu  sync.Mutex
	waiters map[string]chan *clusterv1.PongResponse
	cancel  context.CancelFunc
}

type queued struct {
	query string
	id    string
	data  []byte
}

// Start открывает mTLS-слушатель и дозвон к соседям. Выключенный или неполный конфиг не стартует и не ошибка.
func Start(cfg Config) (*Node, error) {
	if !cfg.ready() {
		return nil, nil
	}
	tlsCfg, err := serverTLS(cfg.Cert, cfg.Key, cfg.CA)
	if err != nil {
		return nil, err
	}
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		return nil, fmt.Errorf("listen cluster: %w", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	n := &Node{
		cfg:     cfg,
		lis:     lis,
		handle:  cfg.Handle,
		servers: map[string]Server{},
		loops:   map[string]context.CancelFunc{},
		links:   map[string]*link{},
		queues:  map[string]chan queued{},
		dialed:  map[string]bool{},
		ctx:     ctx,
		cancel:  cancel,
	}
	srv := grpc.NewServer(grpc.Creds(credentials.NewTLS(tlsCfg)))
	n.grpc = srv
	clusterv1.RegisterClusterServer(srv, n)
	go func() {
		if err := srv.Serve(lis); err != nil && n.Listening() {
			zap.L().Error("cluster serve", zap.Error(err))
		}
	}()
	n.remember(Server{Name: cfg.Node, Addr: cfg.selfAddr(), Port: cfg.Port})
	for _, srv := range cfg.Servers {
		n.remember(srv)
	}
	n.syncLoops()
	go n.watchKube(n.ctx)
	zap.L().Info("cluster listen", zap.Int("port", cfg.Port), zap.String("node", cfg.Node))
	return n, nil
}

// Listening сообщает, что слушатель открыт.
func (n *Node) Listening() bool {
	if n == nil {
		return false
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.lis != nil
}

// Dialed сообщает, открывался ли дозвон к имени.
func (n *Node) Dialed(name string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.dialed[name]
}

// LastPeer — имя узла из метаданных последнего входящего потока.
func (n *Node) LastPeer() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.lastPeer
}

// Servers возвращает текущий список узлов.
func (n *Node) Servers() []Server {
	n.mu.Lock()
	defer n.mu.Unlock()
	out := make([]Server, 0, len(n.servers))
	for _, srv := range n.servers {
		out = append(out, srv)
	}
	return out
}

// Stop закрывает потоки и слушатель.
func (n *Node) Stop() {
	if n == nil {
		return
	}
	n.cancel()
	n.mu.Lock()
	for _, stop := range n.loops {
		stop()
	}
	n.loops = map[string]context.CancelFunc{}
	for _, ln := range n.links {
		ln.close()
	}
	n.links = map[string]*link{}
	srv := n.grpc
	n.grpc = nil
	n.lis = nil
	n.mu.Unlock()
	if srv != nil {
		srv.Stop()
	}
}

func (n *Node) remember(srv Server) {
	if srv.Name == "" {
		return
	}
	if srv.Addr == "" {
		srv.Addr = "127.0.0.1"
	}
	if srv.Port == 0 {
		srv.Port = n.cfg.Port
	}
	n.mu.Lock()
	n.servers[srv.Name] = srv
	n.mu.Unlock()
}

// Upsert записывает узел и открывает дозвон, если это не своё имя.
func (n *Node) Upsert(srv Server) {
	n.remember(srv)
	n.syncLoops()
}

// Replace заменяет список узлов. Пустой список не меняет текущий.
func (n *Node) Replace(list []Server) {
	if len(list) == 0 {
		return
	}
	next := map[string]Server{}
	for _, srv := range list {
		if srv.Name == "" {
			continue
		}
		if srv.Addr == "" {
			srv.Addr = "127.0.0.1"
		}
		if srv.Port == 0 {
			srv.Port = n.cfg.Port
		}
		next[srv.Name] = srv
	}
	if len(next) == 0 {
		return
	}
	n.mu.Lock()
	n.servers = next
	n.mu.Unlock()
	n.syncLoops()
}

func (n *Node) syncLoops() {
	n.mu.Lock()
	defer n.mu.Unlock()
	for name, stop := range n.loops {
		if _, ok := n.servers[name]; !ok || name == n.cfg.Node {
			stop()
			delete(n.loops, name)
			if ln := n.links[name]; ln != nil {
				ln.close()
				delete(n.links, name)
			}
		}
	}
	for name := range n.servers {
		if name == n.cfg.Node {
			continue
		}
		if _, ok := n.loops[name]; ok {
			continue
		}
		ctx, cancel := context.WithCancel(n.ctx)
		n.loops[name] = cancel
		go n.dialLoop(ctx, name)
	}
}

func (n *Node) dialLoop(ctx context.Context, name string) {
	for {
		if ctx.Err() != nil {
			return
		}
		n.mu.Lock()
		_, listed := n.servers[name]
		n.mu.Unlock()
		if !listed || name == n.cfg.Node {
			return
		}
		n.mu.Lock()
		n.dialed[name] = true
		srv := n.servers[name]
		n.mu.Unlock()
		if err := n.session(ctx, srv); err != nil && ctx.Err() == nil {
			zap.L().Debug("cluster peer", zap.String("node", name), zap.Error(err))
		}
		timer := time.NewTimer(n.cfg.retry())
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (n *Node) session(ctx context.Context, srv Server) error {
	tlsCfg, err := clientTLS(n.cfg.Cert, n.cfg.Key, n.cfg.CA)
	if err != nil {
		return err
	}
	addr := net.JoinHostPort(srv.Addr, fmt.Sprintf("%d", srv.Port))
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(credentials.NewTLS(tlsCfg)))
	if err != nil {
		return err
	}
	sessCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer conn.Close()
	out := metadata.AppendToOutgoingContext(sessCtx, "node", n.cfg.Node)
	cli := clusterv1.NewClusterClient(conn)
	push, err := cli.Push(out)
	if err != nil {
		return err
	}
	pull, err := cli.Pull(out)
	if err != nil {
		return err
	}
	ln := &link{conn: conn, push: push, waiters: map[string]chan *clusterv1.PongResponse{}, cancel: cancel}
	n.mu.Lock()
	if prev := n.links[srv.Name]; prev != nil {
		prev.close()
	}
	n.links[srv.Name] = ln
	n.mu.Unlock()
	errCh := make(chan error, 2)
	go func() { errCh <- n.readPong(ln) }()
	go func() { errCh <- n.readPull(sessCtx, pull) }()
	select {
	case <-sessCtx.Done():
		err = sessCtx.Err()
	case err = <-errCh:
	}
	n.mu.Lock()
	if n.links[srv.Name] == ln {
		delete(n.links, srv.Name)
	}
	n.mu.Unlock()
	ln.close()
	return err
}

func (ln *link) close() {
	if ln.cancel != nil {
		ln.cancel()
	}
	if ln.conn != nil {
		_ = ln.conn.Close()
	}
}

func (n *Node) readPong(ln *link) error {
	for {
		pong, err := ln.push.Recv()
		if err != nil {
			return err
		}
		ln.waitMu.Lock()
		ch := ln.waiters[pong.GetRequestId()]
		delete(ln.waiters, pong.GetRequestId())
		ln.waitMu.Unlock()
		if ch != nil {
			ch <- pong
		}
	}
}

func (n *Node) readPull(ctx context.Context, pull clusterv1.Cluster_PullClient) error {
	for {
		if err := pull.Send(&clusterv1.PingRequest{RequestId: uuid.NewString()}); err != nil {
			return err
		}
		resp, err := pull.Recv()
		if err != nil {
			return err
		}
		if n.handle == nil {
			continue
		}
		if _, err := n.handle(resp.GetQuery(), resp.GetData()); err != nil {
			zap.L().Error("cluster pull command", zap.String("query", resp.GetQuery()), zap.Error(err))
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
}

// Call шлёт команду соседу по исходящему Push и ждёт Pong.
func (n *Node) Call(peer, query string, data []byte) (*clusterv1.PongResponse, error) {
	n.mu.Lock()
	ln := n.links[peer]
	n.mu.Unlock()
	if ln == nil || ln.push == nil {
		n.offer(peer, query, data)
		return nil, fmt.Errorf("cluster push %s is not open", peer)
	}
	id := uuid.NewString()
	ch := make(chan *clusterv1.PongResponse, 1)
	ln.waitMu.Lock()
	ln.waiters[id] = ch
	ln.waitMu.Unlock()
	ln.sendMu.Lock()
	err := ln.push.Send(&clusterv1.NotifyRequest{Query: query, RequestId: id, Data: data})
	ln.sendMu.Unlock()
	if err != nil {
		ln.waitMu.Lock()
		delete(ln.waiters, id)
		ln.waitMu.Unlock()
		return nil, err
	}
	select {
	case pong := <-ch:
		return pong, nil
	case <-n.ctx.Done():
		return nil, n.ctx.Err()
	case <-time.After(5 * time.Second):
		return nil, fmt.Errorf("cluster pong timeout")
	}
}

func (n *Node) offer(peer, query string, data []byte) {
	n.queue(peer) <- queued{query: query, id: uuid.NewString(), data: data}
}

func (n *Node) queue(peer string) chan queued {
	n.mu.Lock()
	defer n.mu.Unlock()
	ch := n.queues[peer]
	if ch == nil {
		ch = make(chan queued, 16)
		n.queues[peer] = ch
	}
	return ch
}

func peerName(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	vals := md.Get("node")
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}

func (n *Node) notePeer(name string) {
	if name == "" {
		return
	}
	n.mu.Lock()
	n.lastPeer = name
	n.mu.Unlock()
}
