package porttest

import (
	"sync"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Recorder is a Publisher that remembers what it was given. It is safe for
// concurrent use.
type Recorder struct {
	mu      sync.Mutex
	entries []ledger.Entry
}

// Publish records e.
func (r *Recorder) Publish(e ledger.Entry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries = append(r.entries, e)
}

// Entries returns a copy of the published entries in order.
func (r *Recorder) Entries() []ledger.Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]ledger.Entry(nil), r.entries...)
}
