package spend_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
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

func TestPrices(t *testing.T) {
	captureLog(t)
	p := spend.DefaultPrices()
	if got := p.Judge("jev"); got != (budget.Price{InputPerMTok: 42_000}) {
		t.Errorf("jev = %+v", got)
	}
	if got := p.Judge("liquid"); got != (budget.Price{InputPerMTok: 42_000}) {
		t.Errorf("liquid = %+v", got)
	}
	if got := p.Model("claude-opus-5-5"); got != (budget.Price{InputPerMTok: 4_000_000, OutputPerMTok: 20_000_000}) {
		t.Errorf("opus = %+v", got)
	}
	if got := p.Model("claude-sonnet-5-5"); got != (budget.Price{InputPerMTok: 2_000_000, OutputPerMTok: 10_000_000}) {
		t.Errorf("sonnet = %+v", got)
	}
	if got := p.Model("claude-unknown-9"); got != p.Model("claude-opus-5-5") {
		t.Errorf("an unknown model = %+v, want the dearest", got)
	}
	if got := p.Judge("other"); got != (budget.Price{InputPerMTok: 42_000}) {
		t.Errorf("an unknown judge = %+v, want the dearest judge", got)
	}
	mixed := spend.Prices{Models: map[string]budget.Price{"a": {InputPerMTok: 5, OutputPerMTok: 1}, "b": {InputPerMTok: 1, OutputPerMTok: 9}}}
	if got := mixed.Model("c"); got != (budget.Price{InputPerMTok: 5, OutputPerMTok: 9}) {
		t.Errorf("an unknown model among mixed prices = %+v, want the dearest of each", got)
	}
	if got := (spend.Prices{Judges: map[string]budget.Price{"j": {InputPerMTok: 3}}}).Model("m"); got != (budget.Price{InputPerMTok: 3}) {
		t.Errorf("an unknown model with no model prices = %+v, want the dearest of any", got)
	}
}

func TestAnUnknownPriceIsLoggedOnce(t *testing.T) {
	buf := captureLog(t)
	p := spend.DefaultPrices()
	name := fmt.Sprintf("claude-logged-once-%d", time.Now().UnixNano()) // the record of what was logged lasts the process
	for range 3 {
		p.Model(name)
	}
	p.Model("claude-opus-5-5")
	if n := strings.Count(buf.String(), name); n != 1 {
		t.Errorf("the unknown model was logged %d times, want once:\n%s", n, buf.String())
	}
	if strings.Contains(buf.String(), "claude-opus-5-5") {
		t.Errorf("a known model was logged:\n%s", buf.String())
	}
}

// captureLog sends the default logger to a buffer until the test ends.
func captureLog(t *testing.T) *safeBuffer {
	t.Helper()
	buf := &safeBuffer{}
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	return buf
}

type safeBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (s *safeBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *safeBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}
