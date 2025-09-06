
package pbft_test

import (
	"testing"
	"time"

	"pbfttoygrpc/internal/pbft"
	gx "pbfttoygrpc/internal/transport/grpc"
)

func TestHappyPathCommit(t *testing.T) {
	n := 4
	transport := gx.NewGRPCTransport(n, 50100)
	nodes := make([]*pbft.Node, 0, n)
	for i := 0; i < n; i++ {
		node := pbft.NewNode(i, n, transport)
		node.Run()
		nodes = append(nodes, node)
	}
	time.Sleep(250 * time.Millisecond)
	nodes[0].SubmitClientRequest("op:1")
	time.Sleep(2 * time.Second)
	for i, nd := range nodes {
		if len(nd.Applied()) == 0 {
			t.Fatalf("node %d did not apply op", i)
		}
	}
}
