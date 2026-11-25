package apptest

import (
	"sync"

	"github.com/egeominotti/ometsuke/internal/app/live"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Subscription is a live.Subscription a test drives by hand: Send delivers
// an entry, Drop ends it the way the hub does for a slow viewer. It is safe
// for concurrent use.
type Subscription struct {
	ch chan ledger.Entry

	mu      sync.Mutex
	dropped bool
	closed  bool // Close was called
	done    bool // ch is closed
}

// subscriptionBuffer is how many entries Send can hold before it blocks.
const subscriptionBuffer = 64

// NewSubscription returns an open subscription.
func NewSubscription() *Subscription {
	return &Subscription{ch: make(chan ledger.Entry, subscriptionBuffer)}
}

// C delivers the sent entries, then closes when the subscription ends.
func (s *Subscription) C() <-chan ledger.Entry { return s.ch }

// Dropped reports whether Drop ended the subscription.
func (s *Subscription) Dropped() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dropped
}

// Close ends the subscription without marking it dropped. It is safe to call
// more than once and after Drop.
func (s *Subscription) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.finishLocked()
}

// Closed reports whether Close was called.
func (s *Subscription) Closed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

// Send delivers e unless the subscription has ended. It panics when the
// buffer is full, which means the test sent more than it ever read.
func (s *Subscription) Send(e ledger.Entry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done {
		return
	}
	select {
	case s.ch <- e:
	default:
		panic("apptest: subscription buffer is full")
	}
}

// Drop marks the subscription dropped and closes its channel.
func (s *Subscription) Drop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done {
		return
	}
	s.dropped = true
	s.finishLocked()
}

func (s *Subscription) finishLocked() {
	if !s.done {
		s.done = true
		close(s.ch)
	}
}

var _ live.Subscription = (*Subscription)(nil)

// Feed is an app.Feed that hands out Sub. Use it through a pointer.
type Feed struct {
	Sub *Subscription
}

// Subscribe returns Sub.
func (f *Feed) Subscribe() live.Subscription { return f.Sub }
