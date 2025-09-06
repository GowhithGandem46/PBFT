
package pbft

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type MessageType int

const (
	PrePrepare MessageType = iota
	Prepare
	Commit
	ViewChange
)

type Message struct {
	Type   MessageType
	View   int
	Seq    int
	Digest string
	From   int
	Op     string
}

func DigestOf(op string, view, seq int) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%d|%d|%s", view, seq, op)))
	return hex.EncodeToString(h[:])
}

type entry struct {
	View   int
	Seq    int
	Digest string
	Op     string
	Prepared bool
	Committed bool
	PrepareVotes map[int]bool
	CommitVotes  map[int]bool
}
