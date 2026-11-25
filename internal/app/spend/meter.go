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
	date := budget.DateOf(m.clock())
	if err := m.load(ctx, date); err != nil {
		return nil, err
	}
	m.mu.Lock()
	d := m.days[date]
	err = budget.Day{Date: date, Cap: m.cap, Spent: d.spent}.Reserve(d.held, cost)
	if err == nil {
		d.held = d.held.Plus(cost)
	}
	m.forget(date)
	m.mu.Unlock()
	if err != nil {
		return nil, err
	}
	var once sync.Once
	return func(actual budget.Micros) {
		once.Do(func() { m.settle(ctx, date, cost, max(actual, 0)) })
	}, nil
}

// Today returns today's cap and what was spent on it, written to the store
// or not.
func (m *Meter) Today(ctx context.Context) (budget.Day, error) {
	date := budget.DateOf(m.clock())
	if err := m.load(ctx, date); err != nil {
		return budget.Day{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return budget.Day{Date: date, Cap: m.cap, Spent: m.days[date].spent}, nil
}

// load reads date's spending from the store, once, outside the lock. Two
// loads of one date may both read; the first to finish is kept. Nothing is
// spent on a date before it is loaded, so the one kept is complete.
func (m *Meter) load(ctx context.Context, date string) error {
	m.mu.Lock()
	_, ok := m.days[date]
	m.mu.Unlock()
	if ok {
		return nil
	}
	var spent budget.Micros
	err := m.uow.Read(ctx, func(r port.Repos) (err error) {
		spent, err = r.Budget().Day(ctx, date)
		return err
	})
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.days[date]; !ok {
		m.days[date] = &day{spent: spent}
	}
	return nil
}

// forget drops the days before today that nothing holds or waits on.
// m.mu is held.
func (m *Meter) forget(today string) {
	for date, d := range m.days {
		if date < today && d.held == 0 && d.pending == 0 {
			delete(m.days, date)
		}
	}
}

// settle counts actual on date, frees the hold of cost, and writes what is
// pending.
func (m *Meter) settle(ctx context.Context, date string, cost, actual budget.Micros) {
	m.mu.Lock()
	d := m.days[date]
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
	if err == nil {
		return
	}
	var total budget.Micros
	m.mu.Lock()
	for date, cost := range batch {
		total = total.Plus(cost)
		d, ok := m.days[date]
		if !ok { // cannot happen: a day with pending spending is kept
			d = &day{spent: cost}
			m.days[date] = d
		}
		d.pending = d.pending.Plus(cost)
	}
	m.mu.Unlock()
	slog.Default().ErrorContext(ctx, "record what the judges and the model cost; it counts against the cap and is written with the next call",
		"days", len(batch), "micros", int64(total), "error", err)
}
