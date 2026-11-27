// Package spend keeps the judges and the language model within the daily
// cap: a call reserves what it may cost before it is made, and records
// what it really cost when it is done.
package spend

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

// writeTimeout bounds one write of what was spent. A write runs after the
// call it pays for, so it does not end with that call's context.
const writeTimeout = 10 * time.Second

// day is what the Meter knows of one UTC day.
type day struct {
	loading chan struct{} // closed when the initial store read finishes
	users   int           // open reservations (including zero-cost holds) and writes in progress
	spent   budget.Micros // read from the store once, plus every settle since
	held    budget.Micros // what open reservations hold
	pending budget.Micros // settled but not yet written to the store
}

// Meter holds reservations against today's cap. It reads each day's
// spending from the store once, keeps it in memory, and decides every
// reservation under one lock that is never held across a write: a slow or
// failing store never holds up a Reserve. Holds live in memory and vanish
// with the process. It is safe for concurrent use.
type Meter struct {
	uow   port.UnitOfWork
	cap   budget.Micros
	clock func() time.Time

	mu   sync.Mutex
	days map[string]*day // the dates read so far
}

// NewMeter returns a Meter of cap micros a day. A cap of 0 refuses every
// reservation. clock tells the time; its UTC date is the day.
func NewMeter(uow port.UnitOfWork, cap budget.Micros, clock func() time.Time) *Meter {
	return &Meter{uow: uow, cap: cap, clock: clock, days: map[string]*day{}}
}

// SetCap changes the limit on new reservations. Existing holds still count
// against the new limit and settle at their actual cost.
func (m *Meter) SetCap(cap budget.Micros) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cap = cap
}

// Reserve holds cost against today's cap, or fails with
// errs.ErrBudgetExhausted (errs.ErrInvalid for a negative cost). settle
// records what was really spent, on the day of the reservation, and frees
// the hold; it must be called once, and later calls do nothing.
//
// settle counts actual at once and then writes it to the store, outside the
// lock, together with anything an earlier write failed to record. A write
// that fails is logged and tried again by the next settle; what is still
// unwritten when the process stops is lost to the store, so after a
// restart the day may read as less spent than it was. settle writes in a
// Do of its own, so it must not be called inside a Do.
func (m *Meter) Reserve(ctx context.Context, cost budget.Micros) (settle func(actual budget.Micros), err error) {
	now := m.clock().UTC()
	date := budget.DateOf(now)
	d, err := m.lockDay(ctx, date)
	if err != nil {
		return nil, err
	}
	defer m.mu.Unlock()
	m.forget(budget.DateOf(now.AddDate(0, 0, -1)))
	if err := (budget.Day{Date: date, Cap: m.cap, Spent: d.spent}).Reserve(d.held, cost); err != nil {
		return nil, err
	}
	d.held = d.held.Plus(cost)
	d.users++
	var once sync.Once
	return func(actual budget.Micros) {
		once.Do(func() { m.settle(ctx, date, cost, max(actual, 0)) })
	}, nil
}

// Today returns today's cap and what was spent on it, written to the store
// or not.
func (m *Meter) Today(ctx context.Context) (budget.Day, error) {
	now := m.clock().UTC()
	date := budget.DateOf(now)
	d, err := m.lockDay(ctx, date)
	if err != nil {
		return budget.Day{}, err
	}
	defer m.mu.Unlock()
	m.forget(budget.DateOf(now.AddDate(0, 0, -1)))
	return budget.Day{Date: date, Cap: m.cap, Spent: d.spent}, nil
}

// lockDay returns date with m.mu held. Readers of a new date share one
// store read outside the lock. A waiter checks the map again since a later
// reservation could have evicted the date while it was waking up.
func (m *Meter) lockDay(ctx context.Context, date string) (*day, error) {
	for {
		m.mu.Lock()
		d := m.days[date]
		if d == nil {
			d = &day{loading: make(chan struct{})}
			m.days[date] = d
			m.mu.Unlock()
			done := false
			defer func() {
				if done {
					return
				}
				m.mu.Lock()
				close(d.loading)
				d.loading = nil
				delete(m.days, date)
				m.mu.Unlock()
			}()
			var spent budget.Micros
			err := m.uow.Read(ctx, func(r port.Repos) (err error) {
				spent, err = r.Budget().Day(ctx, date)
				return err
			})
			m.mu.Lock()
			close(d.loading)
			d.loading = nil
			done = true
			if err != nil {
				delete(m.days, date)
				m.mu.Unlock()
				return nil, err
			}
			d.spent = spent
			return d, nil
		}
		if d.loading == nil {
			return d, nil
		}
		ready := d.loading
		m.mu.Unlock()
		select {
		case <-ready:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// forget drops idle days older than yesterday. m.mu is held.
func (m *Meter) forget(yesterday string) {
	for date, d := range m.days {
		if date < yesterday && d.loading == nil && d.users == 0 && d.pending == 0 {
			delete(m.days, date)
		}
	}
}

// settle counts actual on date, frees the hold of cost, and writes what is
// pending.
func (m *Meter) settle(ctx context.Context, date string, cost, actual budget.Micros) {
	m.mu.Lock()
	d := m.days[date]
	d.users--
	d.held -= cost
	d.spent = d.spent.Plus(actual)
	d.pending = d.pending.Plus(actual)
	m.mu.Unlock()
	m.write(ctx)
}

// write takes everything pending and writes it to the store in one Do;
// what fails to be written is pending again, for the next settle.
func (m *Meter) write(ctx context.Context) {
	m.mu.Lock()
	batch := map[string]budget.Micros{}
	for date, d := range m.days {
		if d.pending > 0 {
			d.users++
			batch[date], d.pending = d.pending, 0
		}
	}
	m.mu.Unlock()
	if len(batch) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
	defer cancel()
	err := m.uow.Do(ctx, func(r port.Repos) error {
		for date, cost := range batch {
			if err := r.Budget().Add(ctx, date, cost); err != nil {
				return err
			}
		}
		return nil
	})
	var total budget.Micros
	m.mu.Lock()
	for date, cost := range batch {
		d := m.days[date]
		d.users--
		if err != nil {
			total = total.Plus(cost)
			d.pending = d.pending.Plus(cost)
		}
	}
	m.mu.Unlock()
	if err == nil {
		return
	}
	slog.Default().ErrorContext(ctx, "record what the judges and the model cost; it counts against the cap and is written with the next call",
		"days", len(batch), "micros", int64(total), "error", err)
}
