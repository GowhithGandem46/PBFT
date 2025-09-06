
package grpcx

import (
	"context"
	"fmt"
	"net"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "pbfttoygrpc/proto"
	"pbfttoygrpc/internal/pbft"
)

type handlerFunc func(pbft.Message)

type server struct {
	pb.UnimplementedPBFTServer
	handler handlerFunc
}

func (s *server) SendPrePrepare(ctx context.Context, m *pb.PhaseMsg) (*pb.Empty, error) {
	s.handler(pbft.Message{Type: pbft.PrePrepare, View: int(m.View), Seq: int(m.Seq), Digest: m.Digest, From: int(m.From), Op: m.Op})
	return &pb.Empty{}, nil
}
func (s *server) SendPrepare(ctx context.Context, m *pb.PhaseMsg) (*pb.Empty, error) {
	s.handler(pbft.Message{Type: pbft.Prepare, View: int(m.View), Seq: int(m.Seq), Digest: m.Digest, From: int(m.From)})
	return &pb.Empty{}, nil
}
func (s *server) SendCommit(ctx context.Context, m *pb.PhaseMsg) (*pb.Empty, error) {
	s.handler(pbft.Message{Type: pbft.Commit, View: int(m.View), Seq: int(m.Seq), Digest: m.Digest, From: int(m.From)})
	return &pb.Empty{}, nil
}

// GRPCTransport implements pbft.Transport over gRPC.
type GRPCTransport struct {
	n int

	clientsMu sync.RWMutex
	clients   map[int]pb.PBFTClient

	ports map[int]int // node id -> port
}

func NewGRPCTransport(n int, basePort int) *GRPCTransport {
	ports := map[int]int{}
	for i := 0; i < n; i++ { ports[i] = basePort + i }
	return &GRPCTransport{n: n, clients: map[int]pb.PBFTClient{}, ports: ports}
}

func (t *GRPCTransport) Register(id int, handler func(pbft.Message)) {
	// Start server for node id
	go func() {
		lis, err := net.Listen("tcp", fmt.Sprintf(":%d", t.ports[id]))
		if err != nil { panic(err) }
		g := grpc.NewServer()
		pb.RegisterPBFTServer(g, &server{handler: handler})
		if err := g.Serve(lis); err != nil { panic(err) }
	}()
}

func (t *GRPCTransport) client(to int) pb.PBFTClient {
	t.clientsMu.RLock()
	c, ok := t.clients[to]
	t.clientsMu.RUnlock()
	if ok { return c }

	t.clientsMu.Lock(); defer t.clientsMu.Unlock()
	if c2, ok2 := t.clients[to]; ok2 { return c2 }
	conn, err := grpc.Dial(fmt.Sprintf("127.0.0.1:%d", t.ports[to]), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil { panic(err) }
	cli := pb.NewPBFTClient(conn)
	t.clients[to] = cli
	return cli
}

func (t *GRPCTransport) Broadcast(from int, msg pbft.Message) {
	for id := 0; id < t.n; id++ {
		if id == from { continue }
		t.Unicast(from, id, msg)
	}
}

func (t *GRPCTransport) Unicast(from, to int, msg pbft.Message) {
	cli := t.client(to)
	m := &pb.PhaseMsg{View: int32(msg.View), Seq: int32(msg.Seq), Digest: msg.Digest, From: int32(from), Op: msg.Op}
	switch msg.Type {
	case pbft.PrePrepare:
		_, _ = cli.SendPrePrepare(context.Background(), m)
	case pbft.Prepare:
		_, _ = cli.SendPrepare(context.Background(), m)
	case pbft.Commit:
		_, _ = cli.SendCommit(context.Background(), m)
	}
}
