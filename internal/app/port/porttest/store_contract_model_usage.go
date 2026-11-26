package porttest

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

func modelUsageLifecycle(t *testing.T, u port.UnitOfWork) {
	at := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	key := budget.CallKey{Protocol: "openai-chat", Model: "sample", Operation: "section-question"}
	call := budget.Call{ID: "pending", CallKey: key, StartedAt: at, Outcome: "in-progress", Input: budget.TokenCount{Source: "unknown"}, Output: budget.TokenCount{Source: "unknown"}}
	write := func(c budget.Call) {
		t.Helper()
		do(t, u, func(ctx context.Context, r port.Repos) error { return r.Budget().RecordCall(ctx, c) })
	}
	write(call)
	completed := call
	completed.ID = "completed"
	completed.StartedAt = at.Add(time.Second)
	completed.Outcome, completed.DurationKnown = "success", true
	write(completed)
	// Retries update the initial row. Its provenance and start are immutable.
	call.StartedAt, call.Model, call.HTTPAttempts = at.Add(time.Hour), "changed", 2
	write(call)
	do(t, u, func(ctx context.Context, r port.Repos) error { return r.Budget().InterruptCalls(ctx) })
	err := u.Read(t.Context(), func(r port.Repos) error {
		report, err := r.Budget().Calls(t.Context(), at, at.Add(time.Minute), key)
		if err == nil && (len(report.Recent) != 2 || report.Recent[0].Outcome != "success" || report.Recent[1].Outcome != "interrupted" ||
			report.Totals.Failures != 1 || report.Totals.HTTPAttempts != 2 || report.Totals.Retries != 1 || report.Totals.LatencySamples != 1) {
			t.Errorf("recovery or call identity changed: %+v", report)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func modelUsageRange(t *testing.T, u port.UnitOfWork) {
	at := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	k := budget.CallKey{Protocol: "jev", Model: "sample", Operation: "judgment"}
	err := u.Do(t.Context(), func(r port.Repos) error {
		for i := range 54 {
			c := budget.Call{ID: strconv.Itoa(i), DurationKnown: true, CallKey: k, StartedAt: at.Add(time.Duration(i-1) * time.Minute), HTTPAttempts: 2, DurationMS: 5, Outcome: "success", Input: budget.TokenCount{Value: 7, Source: "reported"}, Output: budget.TokenCount{Source: "unknown"}, EstimatedCostMicros: 1, CostComplete: true}
			if i == 2 {
				c.Model = "other"
			}
			if i == 3 {
				c.Outcome = "invalid-response"
			}
			if err := r.Budget().RecordCall(t.Context(), c); err != nil {
				return err
			}
		}
		return r.Budget().PruneCalls(t.Context(), at)
	})
	if err != nil {
		t.Fatal(err)
	}
	err = u.Read(t.Context(), func(r port.Repos) error {
		report, err := r.Budget().Calls(t.Context(), at.Add(-time.Hour), at.Add(time.Hour), k)
		if err != nil {
			return err
		}
		want := budget.UsageTotals{Calls: 52, LatencySamples: 52, Failures: 1, HTTPAttempts: 104, Retries: 52, DurationMS: 260, ReportedInputTokens: 364, UnknownOutputCalls: 52, EstimatedCostMicros: 52}
		if report.Totals != want || len(report.Groups) != 1 || report.Groups[0].Totals != want || len(report.Recent) != 50 || !report.Recent[0].StartedAt.Equal(at.Add(52*time.Minute)) {
			t.Errorf("incorrect filtered totals, retention or recent order: totals %+v, groups %d, recent %d", report.Totals, len(report.Groups), len(report.Recent))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := u.Read(t.Context(), func(r port.Repos) error { return r.Budget().PruneCalls(t.Context(), at.Add(time.Hour)) }); err == nil {
		t.Fatal("read-only transaction pruned calls")
	}
}
