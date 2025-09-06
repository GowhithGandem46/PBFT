
package pbft

import (
	"log"
	"os"
	"time"
)

// Transport abstracts how nodes send/receive messages (gRPC implementation provided).
type Transport interface {
	Broadcast(from int, msg Message)
	Unicast(from, to int, msg Message)
	Register(id int, handler func(Message))
}

type Node struct {
	id, n, f int
	view, seq int

	logger *log.Logger
	log    map[int]*entry

	applied   []string
	pendingOp string

	transport Transport
	onCommit  func(seq int)

	viewTimeout time.Duration
	stopTimer   chan struct{}
}

func NewNode(id, n int, t Transport) *Node {
	nd := &Node{
		id: id, n: n, f: (n-1)/3,
		logger: log.New(os.Stdout, "", log.LstdFlags|log.Lmicroseconds),
		log: map[int]*entry{},
		transport: t,
		viewTimeout: 1500 * time.Millisecond,
	}
	t.Register(id, nd.onMessage)
	return nd
}

func (n *Node) onMessage(msg Message) {
	switch msg.Type {
	case PrePrepare:
		if msg.Op != "" && !n.isPrimary() {
			// Non-primaries accept PRE-PREPARE from primary, then broadcast PREPARE
			ent := n.getOrCreateEntry(msg.Seq, msg.Digest, msg.Op)
			_ = ent
			n.broadcast(Message{Type: Prepare, View: msg.View, Seq: msg.Seq, Digest: msg.Digest, From: n.id})
		}
	case Prepare:
		ent := n.getOrCreateEntry(msg.Seq, msg.Digest, n.pendingOp)
		n.notePrepare(ent, msg.From)
	case Commit:
		ent := n.getOrCreateEntry(msg.Seq, msg.Digest, n.pendingOp)
		n.noteCommit(ent, msg.From)
	case ViewChange:
		// handled via timer in view.go (toy)
	}
}

func (n *Node) Run() {
	// noop: message handling is callback-driven
}

func (n *Node) SubmitClientRequest(op string) {
	n.pendingOp = op
	if n.isPrimary() {
		n.seq++
		d := DigestOf(op, n.view, n.seq)
		n.broadcast(Message{Type: PrePrepare, View: n.view, Seq: n.seq, Digest: d, From: n.id, Op: op})
		n.startViewTimer()
		return
	}
	p := n.primaryID(n.view)
	n.unicast(p, Message{Type: PrePrepare, View: n.view, From: n.id, Op: op})
}

func (n *Node) broadcast(m Message) { n.transport.Broadcast(n.id, m) }
func (n *Node) unicast(to int, m Message) { n.transport.Unicast(n.id, to, m) }

func (n *Node) apply(op string) { n.applied = append(n.applied, op) }

func (n *Node) debug(format string, args ...interface{}) {
	if n.logger != nil { n.logger.Printf("node=%d: "+format, append([]interface{}{}, args...)...) }
}

func (n *Node) Applied() []string { return append([]string(nil), n.applied...) }
