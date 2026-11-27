package spend_test

import (
	"context"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/spend"
)

type panicReadStore struct {
	port.UnitOfWork
	entered chan struct{}
	release chan struct{}
	panics  bool
}

func (s *panicReadStore) Read(ctx context.Context, fn func(port.Repos) error) error {
	if s.panics {
		s.panics = false
		close(s.entered)
		<-s.release
		panic("store read exploded")
	}
	return s.UnitOfWork.Read(ctx, fn)
}

func TestLockDayPanicUnblocksWaiters(t *testing.T) {
	store := &panicReadStore{
		UnitOfWork: porttest.NewStore(),
		entered:    make(chan struct{}),
		release:    make(chan struct{}),
		panics:     true,
	}
	m := spend.NewMeter(store, 1_000, fixed(noon))
	panicked := make(chan any, 1)
	go func() {
		defer func() { panicked <- recover() }()
		_, _ = m.Today(t.Context())
	}()
	<-store.entered

	waiterErr := make(chan error, 1)
	go func() {
		_, err := m.Today(t.Context())
		waiterErr <- err
	}()
	time.Sleep(10 * time.Millisecond)
	close(store.release)

	if r := <-panicked; r == nil {
		t.Fatal("expected panic from first reader")
	}
	select {
	case err := <-waiterErr:
		if err != nil {
			t.Fatalf("second reader failed after first panic: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("coalesced waiter deadlocked after store.Read panic")
	}
}
