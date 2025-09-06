
package pbft

import "time"

func (n *Node) primaryID(view int) int { return view % n.n }
func (n *Node) isPrimary() bool { return n.id == n.primaryID(n.view) }

func (n *Node) startViewTimer() {
	if n.stopTimer != nil { close(n.stopTimer) }
	n.stopTimer = make(chan struct{})
	current := n.view; ch := n.stopTimer
	go func() {
		select {
		case <-time.After(n.viewTimeout):
			n.view = (current + 1) % n.n
			n.seq = 0
			n.debug("VIEW TIMEOUT -> new view=%d (primary=%d)", n.view, n.primaryID(n.view))
			if n.isPrimary() && n.pendingOp != "" {
				n.seq++
				d := DigestOf(n.pendingOp, n.view, n.seq)
				n.broadcast(Message{Type: PrePrepare, View: n.view, Seq: n.seq, Digest: d, From: n.id, Op: n.pendingOp})
				n.startViewTimer()
			}
		case <-ch:
			return
		}
	}()
}
