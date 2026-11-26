package spend

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// StartCall times one admitted provider operation, including the provider's retry policy.
// The caller finishes it exactly once after validating the reply. No free text enters the record.
func (m *Meter) StartCall(ctx context.Context, key budget.CallKey, price budget.Price) (context.Context, func(budget.Usage, error)) {
	start := m.clock()
	key.Model = disclosure.ModelLabel(key.Model)
	initial := budget.Call{
		ID: rand.Text(), CallKey: key, StartedAt: start.UTC(), Outcome: "in-progress",
		Input: budget.TokenCount{Source: "unknown"}, Output: budget.TokenCount{Source: "unknown"},
	}
	m.persistCall(ctx, initial)
	traced, attempts := port.CountProviderAttempts(ctx, func(n int64) {
		c := initial
		c.HTTPAttempts = n
		m.persistCall(ctx, c)
	})
	return traced, func(u budget.Usage, failure error) {
		c := initial
		c.HTTPAttempts = attempts()
		c.DurationKnown = true
		c.DurationMS = max(0, m.clock().Sub(start).Milliseconds())
		if failure != nil && ctx.Err() != nil {
			failure = ctx.Err()
		}
		c.Outcome = callOutcome(failure)
		c.Input, c.Output = u.Counts()
		c.EstimatedCostMicros = int64(price.Cost(budget.Usage{InputTokens: c.Input.Value, OutputTokens: c.Output.Value}))
		c.CostComplete = c.HTTPAttempts <= 1 && (c.Input.Source != "unknown" || price.InputPerMTok == 0) &&
			(c.Output.Source != "unknown" || price.OutputPerMTok == 0)
		m.persistCall(ctx, c)
	}
}

func (m *Meter) persistCall(ctx context.Context, c budget.Call) {
	write, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
	defer cancel()
	if err := m.uow.Do(write, func(r port.Repos) error { return r.Budget().RecordCall(write, c) }); err != nil {
		slog.Error("could not persist provider usage", "err", err)
	}
}

// RecoverCalls is run once under the data-directory lock, before any new workers.
func (m *Meter) RecoverCalls(ctx context.Context) error {
	return m.uow.Do(ctx, func(r port.Repos) error {
		if err := r.Budget().InterruptCalls(ctx); err != nil {
			return err
		}
		return r.Budget().PruneCalls(ctx, oldestCall(m.clock()))
	})
}

func callOutcome(err error) string {
	switch {
	case err == nil:
		return "success"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, port.ErrDeclined):
		return "declined"
	case errors.Is(err, errs.ErrInvalid), errors.Is(err, port.ErrInvalidResponse):
		return "invalid-response"
	default:
		return "upstream-error"
	}
}

func oldestCall(now time.Time) time.Time {
	return now.UTC().Truncate(24*time.Hour).AddDate(0, 0, 1-budget.RetentionDays)
}

func (m *Meter) PruneCalls(ctx context.Context) error {
	return m.uow.Do(ctx, func(r port.Repos) error { return r.Budget().PruneCalls(ctx, oldestCall(m.clock())) })
}

// RunRetention also prunes an idle console after midnight UTC.
func (m *Meter) RunRetention(ctx context.Context) {
	for ctx.Err() == nil {
		now := m.clock().UTC()
		next := now.Truncate(24 * time.Hour).Add(24 * time.Hour)
		timer := time.NewTimer(next.Sub(now))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		if err := m.PruneCalls(ctx); err != nil && ctx.Err() == nil {
			slog.Error("could not expire provider usage", "err", err)
		}
	}
}

func (m *Meter) ModelUsage(ctx context.Context, from, to string) (budget.UsageReport, error) {
	return m.FilteredUsage(ctx, from, to, budget.CallKey{})
}
func (m *Meter) FilteredUsage(ctx context.Context, from, to string, filter budget.CallKey) (budget.UsageReport, error) {
	var report budget.UsageReport
	now := m.clock().UTC()
	if to == "" {
		to = budget.DateOf(now)
	}
	end, err := time.Parse(time.DateOnly, to)
	if err != nil {
		return report, errs.Invalid("Invalid date range", "Use YYYY-MM-DD in UTC.")
	}
	if from == "" {
		from = budget.DateOf(end.AddDate(0, 0, -6))
	}
	start, err := time.Parse(time.DateOnly, from)
	if err != nil || start.After(end) || start.Before(oldestCall(now)) || end.After(now) {
		return report, errs.Invalid("Invalid date range", "Choose an inclusive UTC date range within the last 90 days.")
	}
	err = m.uow.Read(ctx, func(r port.Repos) (err error) {
		report, err = r.Budget().Calls(ctx, start, end.AddDate(0, 0, 1), filter)
		return err
	})
	report.From, report.To = from, to
	return report, err
}
