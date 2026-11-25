package spend_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

var noon = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)

func fixed(t time.Time) func() time.Time { return func() time.Time { return t } }

func reserve(t *testing.T, m *spend.Meter, cost budget.Micros) func(budget.Micros) {
	t.Helper()
	settle, err := m.Reserve(context.Background(), cost)
	if err != nil {
		t.Fatalf("Reserve(%d) = %v", cost, err)
	}
	return settle
}

func today(t *testing.T, m *spend.Meter) budget.Day {
	t.Helper()
	d, err := m.Today(context.Background())
	if err != nil {
		t.Fatalf("Today: %v", err)
	}
	return d
}

func TestTwoReservationsOverTheCap(t *testing.T) {
	m := spend.NewMeter(porttest.NewStore(), 1_000, fixed(noon))
	reserve(t, m, 600)
	if _, err := m.Reserve(context.Background(), 401); !errors.Is(err, errs.ErrBudgetExhausted) {
		t.Errorf("a second reservation over the cap = %v, want errs.ErrBudgetExhausted", err)
	}
	reserve(t, m, 400) // exactly the cap
}

func TestSettleWithLessFreesTheDifference(t *testing.T) {
	m := spend.NewMeter(porttest.NewStore(), 1_000, fixed(noon))
	settle := reserve(t, m, 800)
	settle(300)
	settle(900) // a second call does nothing
	if d := today(t, m); d != (budget.Day{Date: "2026-11-25", Cap: 1_000, Spent: 300}) {
		t.Errorf("Today = %+v, want 300 spent", d)
	}
	reserve(t, m, 700)
	if _, err := m.Reserve(context.Background(), 1); !errors.Is(err, errs.ErrBudgetExhausted) {
		t.Errorf("Reserve past the cap after a settle = %v, want errs.ErrBudgetExhausted", err)
	}
}

func TestSpendingIsPerUTCDay(t *testing.T) {
	var now atomic.Pointer[time.Time]
	late := time.Date(2026, 11, 25, 23, 59, 59, 0, time.UTC)
	now.Store(&late)
	m := spend.NewMeter(porttest.NewStore(), 1_000, func() time.Time { return *now.Load() })
	reserve(t, m, 1_000)(1_000)
	early := time.Date(2026, 11, 26, 0, 0, 1, 0, time.UTC)
	now.Store(&early)
	if d := today(t, m); d.Date != "2026-11-26" || d.Spent != 0 {
		t.Errorf("Today after midnight = %+v, want a new day with nothing spent", d)
	}
	reserve(t, m, 1_000)
}

func TestSettleRecordsOnTheDayOfTheReservation(t *testing.T) {
	var now atomic.Pointer[time.Time]
	late := time.Date(2026, 11, 25, 23, 59, 59, 0, time.UTC)
	now.Store(&late)
	store := porttest.NewStore()
	m := spend.NewMeter(store, 1_000, func() time.Time { return *now.Load() })
	settle := reserve(t, m, 500)
	early := time.Date(2026, 11, 26, 0, 0, 1, 0, time.UTC)
	now.Store(&early)
	settle(400)
	if got := spent(t, store, "2026-11-25"); got != 400 {
		t.Errorf("spent on the reservation's day = %d, want 400", got)
	}
	if d := today(t, m); d.Spent != 0 {
		t.Errorf("the next day = %+v, want nothing spent", d)
	}
}

func TestCapOfZeroRefuses(t *testing.T) {
	m := spend.NewMeter(porttest.NewStore(), 0, fixed(noon))
	for _, cost := range []budget.Micros{0, 1} {
		if _, err := m.Reserve(context.Background(), cost); !errors.Is(err, errs.ErrBudgetExhausted) {
			t.Errorf("Reserve(%d) with a cap of 0 = %v, want errs.ErrBudgetExhausted", cost, err)
		}
	}
	if d := today(t, m); d.Percent() != 0 {
		t.Errorf("Percent with a cap of 0 = %d, want 0", d.Percent())
	}
}

// failing is a store whose Do always fails.
type failing struct{ port.UnitOfWork }

func (failing) Do(context.Context, func(port.Repos) error) error { return errors.New("disk full") }

func TestASettleThatCannotBeRecordedStillCounts(t *testing.T) {
	log := captureLog(t)
	m := spend.NewMeter(failing{porttest.NewStore()}, 1_000, fixed(noon))
	reserve(t, m, 600)(600)
	if !strings.Contains(log.String(), "disk full") || !strings.Contains(log.String(), "micros=600") {
		t.Errorf("the failed record was not logged:\n%s", log.String())
	}
	if _, err := m.Reserve(context.Background(), 401); !errors.Is(err, errs.ErrBudgetExhausted) {
		t.Errorf("Reserve after an unrecorded settle = %v, want errs.ErrBudgetExhausted", err)
	}
}

func TestReservationsInParallelNeverPassTheCap(t *testing.T) {
	store := porttest.NewStore()
	m := spend.NewMeter(store, 100, fixed(noon))
	var granted atomic.Int64
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if settle, err := m.Reserve(context.Background(), 7); err == nil {
				granted.Add(1)
				settle(7)
			}
		})
	}
	wg.Wait()
	if g := granted.Load(); g != 14 {
		t.Errorf("granted %d reservations of 7 under a cap of 100, want 14", g)
	}
	if got := spent(t, store, "2026-11-25"); got != 98 {
		t.Errorf("spent = %d, want 98", got)
	}
}

func spent(t *testing.T, u port.UnitOfWork, date string) budget.Micros {
	t.Helper()
	ctx := context.Background()
	var s budget.Micros
	if err := u.Read(ctx, func(r port.Repos) (err error) { s, err = r.Budget().Day(ctx, date); return err }); err != nil {
		t.Fatalf("Day: %v", err)
	}
	return s
}

// slow is a store whose Do waits until release is closed.
type slow struct {
	port.UnitOfWork
	entered chan struct{}
	release chan struct{}
}

func (s slow) Do(ctx context.Context, fn func(port.Repos) error) error {
	s.entered <- struct{}{}
	<-s.release
	return s.UnitOfWork.Do(ctx, fn)
}

func TestReserveIsNotBlockedByASlowWrite(t *testing.T) {
	store := porttest.NewStore()
	s := slow{UnitOfWork: store, entered: make(chan struct{}, 1), release: make(chan struct{})}
	m := spend.NewMeter(s, 1_000, fixed(noon))
	settle := reserve(t, m, 500)
	done := make(chan struct{})
	go func() { settle(300); close(done) }()
	<-s.entered // the write is in progress and held up
	got := make(chan error, 1)
	go func() { _, err := m.Reserve(context.Background(), 700); got <- err }()
	select {
	case err := <-got:
		if err != nil {
			t.Errorf("Reserve while a write is held up = %v, want room for 700", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Reserve waited for a write in progress")
	}
	if d := today(t, m); d.Spent != 300 {
		t.Errorf("Today while the write is held up = %+v, want 300 spent", d)
	}
	close(s.release)
	<-done
	if got := spent(t, store, "2026-11-25"); got != 300 {
		t.Errorf("recorded = %d, want 300", got)
	}
}

// flaky is a store whose first Do fails.
type flaky struct {
	port.UnitOfWork
	failed *atomic.Bool
}

func (f flaky) Do(ctx context.Context, fn func(port.Repos) error) error {
	if f.failed.CompareAndSwap(false, true) {
		return errors.New("disk full")
	}
	return f.UnitOfWork.Do(ctx, fn)
}

func TestAFailedRecordIsWrittenByTheNextSettle(t *testing.T) {
	captureLog(t)
	store := porttest.NewStore()
	m := spend.NewMeter(flaky{store, new(atomic.Bool)}, 1_000, fixed(noon))
	reserve(t, m, 600)(600)
	if got := spent(t, store, "2026-11-25"); got != 0 {
		t.Fatalf("recorded after a failed write = %d, want 0", got)
	}
	reserve(t, m, 100)(100)
	if got := spent(t, store, "2026-11-25"); got != 700 {
		t.Errorf("recorded after the next settle = %d, want the 600 that failed and the 100", got)
	}
	if d := today(t, m); d.Spent != 700 {
		t.Errorf("Today = %+v, want 700 spent", d)
	}
}

// counting is a store that counts its Reads.
type counting struct {
	port.UnitOfWork
	reads *atomic.Int64
}

func (c counting) Read(ctx context.Context, fn func(port.Repos) error) error {
	c.reads.Add(1)
	return c.UnitOfWork.Read(ctx, fn)
}

func TestTheStoreIsReadOncePerDay(t *testing.T) {
	c := counting{porttest.NewStore(), new(atomic.Int64)}
	m := spend.NewMeter(c, 1_000, fixed(noon))
	for range 5 {
		reserve(t, m, 10)(10)
	}
	today(t, m)
	if n := c.reads.Load(); n != 1 {
		t.Errorf("the store was read %d times for one day, want once", n)
	}
}
