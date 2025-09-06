
package main

import (
	"fmt"
	"time"

	"pbfttoygrpc/internal/pbft"
	gx "pbfttoygrpc/internal/transport/grpc"
)

func main() {
	n := 4
	transport := gx.NewGRPCTransport(n, 50050)

	nodes := make([]*pbft.Node, 0, n)
	for i := 0; i < n; i++ {
		node := pbft.NewNode(i, n, transport)
		node.Run()
		nodes = append(nodes, node)
	}

	// let servers boot
	time.Sleep(250 * time.Millisecond)

	// submit a client op via a non-primary node (3 forwards to primary 0)
	nodes[3].SubmitClientRequest("transfer:alice->bob:5")

	// wait for commit
	time.Sleep(2 * time.Second)

	ok := true
	for i, nd := range nodes {
		if len(nd.Applied()) == 0 {
			fmt.Printf("node %d has not applied the command\n", i)
			ok = false
		}
	}
	if ok { fmt.Println("ALL NODES DECIDED seq=1") }
}
