// Package live fans new ledger entries out to live viewers without ever
// blocking ingest.
package live

import (
	"sync"
	"sync/atomic"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Subscription is one viewer's feed of new entries.
type Subscription interface {
	// C delivers entries in publish order. It is closed when the subscription
	// ends, after the entries it already holds.
	C() <-chan ledger.Entry
	// Dropped reports whether the hub ended the subscription because the
	// viewer fell behind. It is true by the time C is closed for that reason.
	Dropped() bool
	// Close ends the subscription without marking it dropped. It is safe to
	// call more than once and after a drop.
	Close()
}

// Hub fans published entries out to its subscribers. A subscriber whose
// buffer is full is dropped rather than waited for. It is safe for
// concurrent use.
type Hub struct {
	buffer int

	mu   sync.Mutex
	subs map[*subscription]struct{}
}

var _ port.Publisher = (*Hub)(nil)

// NewHub returns a hub whose subscribers each buffer up to buffer entries.
// A buffer below 1 is treated as 1.
func NewHub(buffer int) *Hub {
	return &Hub{buffer: max(buffer, 1), subs: make(map[*subscription]struct{})}
}

const maxHubSubscribers = 256

// Subscribe registers a new subscriber. If the subscriber cap is reached, a
// closed dropped subscription is returned so unbounded SSE clients cannot
// exhaust memory or stall Publish.
func (h *Hub) Subscribe() Subscription {
	s := &subscription{hub: h, ch: make(chan ledger.Entry, h.buffer)}
	h.mu.Lock()
	if len(h.subs) >= maxHubSubscribers {
		h.mu.Unlock()
		s.dropped.Store(true)
		close(s.ch)
		return s
	}
	h.subs[s] = struct{}{}
	h.mu.Unlock()
	return s
}

// Publish offers e to every subscriber and never blocks. A subscriber whose
// buffer is full is removed, marked dropped and has its channel closed.
func (h *Hub) Publish(e ledger.Entry) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.subs {
		select {
		case s.ch <- e:
		default:
			s.dropped.Store(true)
			h.removeLocked(s)
		}
	}
}

// removeLocked unregisters s and closes its channel. It does nothing when s
// is no longer registered, so a channel is never closed twice. The caller
// holds h.mu.
func (h *Hub) removeLocked(s *subscription) {
	if _, ok := h.subs[s]; !ok {
		return
	}
	delete(h.subs, s)
	close(s.ch)
}

type subscription struct {
	hub     *Hub
	ch      chan ledger.Entry
	dropped atomic.Bool
}

func (s *subscription) C() <-chan ledger.Entry { return s.ch }

func (s *subscription) Dropped() bool { return s.dropped.Load() }

func (s *subscription) Close() {
	s.hub.mu.Lock()
	defer s.hub.mu.Unlock()
	s.hub.removeLocked(s)
}
