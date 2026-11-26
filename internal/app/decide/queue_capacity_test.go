package decide

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestPublishDropsWhenConsumerIsParked(t *testing.T) {
	s := &Service{entries: make(chan ledger.EntryID, 1), slots: make(chan struct{}, 1)}
	s.Publish(ledger.Entry{ID: "first"})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 100 {
			s.Publish(ledger.Entry{ID: "overflow"})
		}
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("a publisher waited for a consumer on a full queue")
	}
	if got := s.dropped.Load(); got != 100 {
		t.Fatalf("dropped %d of 100 publications", got)
	}
	if len(s.slots) != 1 || <-s.entries != "first" {
		t.Fatal("overflow changed the admitted entry")
	}
}
