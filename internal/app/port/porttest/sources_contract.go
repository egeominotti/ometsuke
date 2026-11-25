package porttest

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// RunEventSourceContract checks that src, a source that yields want and then
// ends, satisfies port.EventSource: it yields its entries in source order,
// stops when the consumer stops, and returns once the context ends without
// yielding anything more. want needs at least two entries. Every subtest
// calls Events again, so src must be replayable.
func RunEventSourceContract(t *testing.T, src port.EventSource, want []ledger.Entry) {
	t.Helper()
	if len(want) < 2 {
		t.Fatal("RunEventSourceContract needs at least two entries")
	}
	t.Run("YieldsInSourceOrder", func(t *testing.T) {
		var got []ledger.Entry
		finishes(t, func() {
			for e, err := range src.Events(context.Background()) {
				if err != nil {
					t.Errorf("Events yielded %v", err)
					return
				}
				got = append(got, e)
			}
		})
		if !slices.Equal(ids(got), ids(want)) {
			t.Errorf("Events = %v, want %v", ids(got), ids(want))
		}
	})
	t.Run("StopsWhenTheConsumerStops", func(t *testing.T) {
		n := 0
		finishes(t, func() {
			for range src.Events(context.Background()) {
				n++
				break // a source that yields again panics here
			}
		})
		if n != 1 {
			t.Errorf("the loop body ran %d times, want 1", n)
		}
	})
	t.Run("ReturnsWhenTheContextEnds", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		n := 0
		finishes(t, func() {
			for _, err := range src.Events(ctx) {
				if err != nil {
					t.Errorf("Events yielded %v after the context ended", err)
				}
				n++
				cancel()
			}
		})
		if n != 1 {
			t.Errorf("Events yielded %d entries, want 1: none after the context ended", n)
		}
	})
}

// finishes runs consume and fails the test if it does not return within 5 s.
func finishes(t *testing.T, consume func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		consume()
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Events did not return within 5 s")
	}
}
