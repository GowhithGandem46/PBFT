
package pbft

import "fmt"

func (n *Node) quorumSize() int { return 2*n.f + 1 }

func (n *Node) getOrCreateEntry(seq int, digest, op string) *entry {
	ent, ok := n.log[seq]
	if !ok {
		ent = &entry{View: n.view, Seq: seq, Digest: digest, Op: op,
			PrepareVotes: map[int]bool{}, CommitVotes: map[int]bool{}}
		n.log[seq] = ent
	}
	if ent.Op == "" && op != "" { ent.Op = op }
	return ent
}

func (n *Node) notePrepare(ent *entry, from int) {
	ent.PrepareVotes[from] = true
	if !ent.Prepared && len(ent.PrepareVotes) >= n.quorumSize() {
		ent.Prepared = true
		n.debug("PREPARE quorum=%d/%d for digest=%s seq=%d view=%d",
			len(ent.PrepareVotes), n.quorumSize(), short(ent.Digest), ent.Seq, ent.View)
		n.broadcast(Message{Type: Commit, View: ent.View, Seq: ent.Seq, Digest: ent.Digest, From: n.id})
	}
}

func (n *Node) noteCommit(ent *entry, from int) {
	ent.CommitVotes[from] = true
	if !ent.Committed && len(ent.CommitVotes) >= n.quorumSize() {
		ent.Committed = true
		n.apply(ent.Op)
		n.debug("COMMIT quorum=%d/%d  seq=%d view=%d  -> applied %q",
			len(ent.CommitVotes), n.quorumSize(), ent.Seq, ent.View, ent.Op)
		if n.onCommit != nil { n.onCommit(ent.Seq) }
	}
}

func short(s string) string { if len(s)<6 {return s}; return s[:6] }
