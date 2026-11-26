package spend_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/spend"
)

func TestZeroCostReservationSurvivesDayEviction(t *testing.T) {
	now := noon
	store := porttest.NewStore()
	m := spend.NewMeter(store, 100, func() time.Time { return now })
	settle := reserve(t, m, 0)
	now = now.AddDate(0, 0, 3)
	reserve(t, m, 1)(1)
	settle(5)
	if got := spent(t, store, "2026-11-25"); got != 5 {
		t.Fatalf("settled %d; want 5", got)
	}
}

func TestYesterdayStaysAvailable(t *testing.T) {
	now := noon
	store := counting{porttest.NewStore(), new(atomic.Int64)}
	m := spend.NewMeter(store, 100, func() time.Time { return now })
	reserve(t, m, 1)(1)
	now = now.AddDate(0, 0, 1)
	reserve(t, m, 1)(1)
	now = noon // a clock read by a caller just before midnight
	if got := today(t, m).Spent; got != 1 || store.reads.Load() != 2 {
		t.Fatalf("yesterday spent %d, store reads %d; want 1 and 2", got, store.reads.Load())
	}
}

func TestConcurrentDayChanges(t *testing.T) {
	var ticks atomic.Uint64
	m := spend.NewMeter(porttest.NewStore(), 100000, func() time.Time { return noon.AddDate(0, 0, int(ticks.Add(1)%4)) })
	var workers sync.WaitGroup
	for range 16 {
		workers.Go(func() {
			for range 200 {
				settle, err := m.Reserve(t.Context(), 1)
				if err != nil {
					t.Error(err)
					return
				}
				settle(1)
				if _, err = m.Today(t.Context()); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	workers.Wait()
}

func TestAnInFlightWriteKeepsItsDay(t *testing.T) {
	var date atomic.Pointer[time.Time]
	date.Store(&noon)
	store := porttest.NewStore()
	blocked := slow{UnitOfWork: store, entered: make(chan struct{}, 1), release: make(chan struct{})}
	m := spend.NewMeter(blocked, 100, func() time.Time { return *date.Load() })
	settle := reserve(t, m, 80)
	done := make(chan struct{})
	go func() { defer close(done); settle(80) }()
	<-blocked.entered
	defer func() { close(blocked.release); <-done }()
	later := noon.AddDate(0, 0, 3)
	date.Store(&later)
	reserve(t, m, 0)(0)
	date.Store(&noon)
	if got := today(t, m).Spent; got != 80 {
		t.Fatalf("spent during the pending write = %d, want 80", got)
	}
}

func TestIdleMeterEvictsOldDays(t *testing.T) {
	now := noon
	store := counting{porttest.NewStore(), new(atomic.Int64)}
	m := spend.NewMeter(store, 100, func() time.Time { return now })
	today(t, m)
	now = noon.AddDate(0, 0, 3)
	today(t, m)
	now = noon
	today(t, m)
	if reads := store.reads.Load(); reads != 3 {
		t.Fatalf("old day was still cached after three days; store reads=%d", reads)
	}
}
