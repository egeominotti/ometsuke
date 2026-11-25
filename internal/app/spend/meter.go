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

// settleTimeout bounds how long a settle waits to record its cost. A settle
// runs after the call it pays for, so it does not end with that call's
// context.
const settleTimeout = 10 * time.Second

// Meter holds reservations against today's cap. Holds live in memory and
// vanish with the process; what was spent is kept in the store, per UTC
// day. It is safe for concurrent use.
type Meter struct {
	uow   port.UnitOfWork
	cap   budget.Micros
	clock func() time.Time

	mu sync.Mutex
	// held is, per date, what open reservations hold plus what settled
	// calls spent that the store could not record: both count against the
	// cap until the process ends.
	held map[string]budget.Micros
}

// NewMeter returns a Meter of cap micros a day. A cap of 0 refuses every
// reservation. clock tells the time; its UTC date is the day.
func NewMeter(uow port.UnitOfWork, cap budget.Micros, clock func() time.Time) *Meter {
	return &Meter{uow: uow, cap: cap, clock: clock, held: map[string]budget.Micros{}}
}

// Reserve holds cost against today's cap, or fails with
// errs.ErrBudgetExhausted (errs.ErrInvalid for a negative cost). settle
// records what was really spent, on the day of the reservation, and frees
// the hold; it must be called once, and later calls do nothing. A settle
// that cannot record keeps the amount held, so the cap still holds until
// the process ends, and logs it. Neither Reserve nor settle may be called
// inside a Do: settle writes in a Do of its own while it holds the Meter,
// so a Reserve inside a Do would wait for it, and it for that Do.
func (m *Meter) Reserve(ctx context.Context, cost budget.Micros) (settle func(actual budget.Micros), err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	day, err := m.day(ctx)
	if err != nil {
		return nil, err
	}
	if err := day.Reserve(m.held[day.Date], cost); err != nil {
		return nil, err
	}
	m.held[day.Date] += cost
	var once sync.Once
	return func(actual budget.Micros) {
		once.Do(func() { m.settle(ctx, day.Date, cost, max(actual, 0)) })
	}, nil
}

// settle records actual on date and frees the hold of cost, both while it
// holds the Meter, so that no Reserve sees the cost twice or not at all.
func (m *Meter) settle(ctx context.Context, date string, cost, actual budget.Micros) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer cancel()
	m.mu.Lock()
	defer m.mu.Unlock()
	err := m.uow.Do(ctx, func(r port.Repos) error { return r.Budget().Add(ctx, date, actual) })
	m.held[date] -= cost
	if err != nil {
		m.held[date] += actual
		slog.Default().ErrorContext(ctx, "record what a call cost; it counts against the cap until Ometsuke stops",
			"date", date, "micros", int64(actual), "error", err)
	}
	if m.held[date] == 0 {
		delete(m.held, date)
	}
}

// Today returns today's cap and what was recorded as spent on it.
func (m *Meter) Today(ctx context.Context) (budget.Day, error) {
	return m.day(ctx)
}

// day reads what was spent today inside a Read.
func (m *Meter) day(ctx context.Context) (budget.Day, error) {
	d := budget.Day{Date: budget.DateOf(m.clock()), Cap: m.cap}
	err := m.uow.Read(ctx, func(r port.Repos) (err error) {
		d.Spent, err = r.Budget().Day(ctx, d.Date)
		return err
	})
	if err != nil {
		return budget.Day{}, err
	}
	return d, nil
}
