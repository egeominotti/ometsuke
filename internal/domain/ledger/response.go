package ledger

import (
	"crypto/sha256"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/domain/defense"
)

type ResponseDraft struct {
	Name, Text string
}

// SocketResponse prepares a local draft from the two observations. The operator
// reviews and loads its text through the normal schema and monitor-mode checks.
func (s ThreatSignal) SocketResponse() *ResponseDraft {
	if s.Kind != SignalTemporaryTCP || len(s.Entries) != 2 {
		return nil
	}
	hash := sha256.Sum256([]byte(s.Target))
	name := fmt.Sprintf("protect-connect-%x", hash[:8])
	text, err := defense.SocketPolicy(name, s.Target, false)
	if err != nil {
		return nil
	}
	return &ResponseDraft{Name: name, Text: text}
}
