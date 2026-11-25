package live_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/live"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func entries(t *testing.T, n int) []ledger.Entry {
	t.Helper()
	base := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	out := make([]ledger.Entry, n)
	for i := range out {
		out[i] = porttest.MakeEntry(t, porttest.Spec{
			Kind:   ledger.KindExec,
			Exec:   ledger.ExecID(fmt.Sprintf("exec-%d", i)),
			Binary: "/bin/true",
			At:     base.Add(time.Duration(i) * time.Second),
		})
	}
	return out
}

func recv(t *testing.T, ch <-chan ledger.Entry) (ledger.Entry, bool) {
	t.Helper()
	select {
	case e, ok := <-ch:
		return e, ok
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for the channel")
		return ledger.Entry{}, false
	}
}

func TestSubscribersReceiveInOrder(t *testing.T) {
	h := live.NewHub(8)
	a, b := h.Subscribe(), h.Subscribe()
	es := entries(t, 3)
	for _, e := range es {
		h.Publish(e)
	}
	for name, sub := range map[string]live.Subscription{"a": a, "b": b} {
		for i, want := range es {
			got, ok := recv(t, sub.C())
			if !ok || got.ID != want.ID {
				t.Fatalf("%s entry %d: got %v ok=%v, want %v", name, i, got.ID, ok, want.ID)
			}
		}
	}
}

func TestOverflowDropsOnlySlowSubscriber(t *testing.T) {
	h := live.NewHub(2)
	slow, fast := h.Subscribe(), h.Subscribe()
	es := entries(t, 3)

	// B drains in a goroutine; the test waits for each entry to reach B before
	// publishing the next, so B never overflows however the scheduler runs.
	seen := make(chan ledger.Entry)
	go func() {
		defer close(seen)
		for e := range fast.C() {
			seen <- e
		}
	}()

	for i, e := range es {
		start := time.Now()
		h.Publish(e)
		if d := time.Since(start); d > time.Second {
			t.Fatalf("Publish blocked for %v", d)
		}
		select {
		case got, ok := <-seen:
			if !ok || got.ID != e.ID {
				t.Fatalf("fast entry %d: got %v ok=%v, want %v", i, got.ID, ok, e.ID)
			}
		case <-time.After(time.Second):
			t.Fatalf("fast subscriber did not receive entry %d", i)
		}
	}

	for i := 0; i < 2; i++ {
		e, ok := recv(t, slow.C())
		if !ok || e.ID != es[i].ID {
			t.Fatalf("slow entry %d: got %v ok=%v", i, e.ID, ok)
		}
	}
	if _, ok := recv(t, slow.C()); ok {
		t.Fatal("slow channel should be closed after its buffered entries")
	}
	if !slow.Dropped() {
		t.Fatal("slow subscriber should be marked dropped")
	}

	if fast.Dropped() {
		t.Fatal("fast subscriber must not be dropped")
	}
}

func TestCloseStopsDelivery(t *testing.T) {
	h := live.NewHub(2)
	sub := h.Subscribe()
	sub.Close()
	h.Publish(entries(t, 1)[0])
	if _, ok := recv(t, sub.C()); ok {
		t.Fatal("channel should be closed")
	}
	if sub.Dropped() {
		t.Fatal("a closed subscription is not dropped")
	}
}

func TestCloseIsSafeAfterDropAndTwice(t *testing.T) {
	h := live.NewHub(1)
	sub := h.Subscribe()
	for _, e := range entries(t, 2) {
		h.Publish(e)
	}
	if !sub.Dropped() {
		t.Fatal("subscriber should be dropped after overflow")
	}
	sub.Close()
	sub.Close()
	h.Publish(entries(t, 1)[0])

	other := h.Subscribe()
	other.Close()
	other.Close()
	if other.Dropped() {
		t.Fatal("closed subscription must not become dropped")
	}
}

func TestBufferBelowOneIsOne(t *testing.T) {
	h := live.NewHub(0)
	sub := h.Subscribe()
	h.Publish(entries(t, 1)[0])
	if _, ok := recv(t, sub.C()); !ok || sub.Dropped() {
		t.Fatal("a buffer of 0 should behave as 1")
	}
}
