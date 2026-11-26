package spend_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

func TestTelemetryPersistsTheStartAndEachAttemptBeforeTheProviderReturns(t *testing.T) {
	store := porttest.NewStore()
	m := spend.NewMeter(store, 1_000_000, fixed(noon))
	key := budget.CallKey{Protocol: "openai-chat", Model: "model", Operation: "section-question"}
	ctx, finish := m.StartCall(t.Context(), key, budget.Price{InputPerMTok: 100})
	check := func(outcome string, attempts int64) {
		t.Helper()
		report, err := m.ModelUsage(t.Context(), "", "")
		if err != nil || len(report.Recent) != 1 || report.Recent[0].Outcome != outcome || report.Recent[0].HTTPAttempts != attempts {
			t.Fatalf("expected a single durable %s operation with %d attempts, got %+v (%v)", outcome, attempts, report, err)
		}
	}
	check("in-progress", 0)
	port.ProviderHTTPAttempt(ctx)
	check("in-progress", 1)
	port.ProviderHTTPAttempt(ctx)
	check("in-progress", 2)
	finish(budget.Usage{InputTokens: 4}, nil)
	check("success", 2)
}

func TestRecoveryMarksAnUnfinishedOperationInterruptedWithoutRetrying(t *testing.T) {
	store := porttest.NewStore()
	m := spend.NewMeter(store, 1_000_000, fixed(noon))
	ctx, _ := m.StartCall(t.Context(), budget.CallKey{Protocol: "liquid", Model: "example", Operation: "judgment"}, budget.Price{InputPerMTok: 42_000})
	port.ProviderHTTPAttempt(ctx)
	restarted := spend.NewMeter(store, 1_000_000, fixed(noon))
	if err := restarted.RecoverCalls(t.Context()); err != nil {
		t.Fatal(err)
	}
	report, err := restarted.ModelUsage(t.Context(), "", "")
	if err != nil || len(report.Recent) != 1 || report.Recent[0].Outcome != "interrupted" || report.Totals.Failures != 1 || report.Totals.HTTPAttempts != 1 || report.Totals.LatencySamples != 0 || report.Totals.UnknownInputCalls != 1 || report.Totals.IncompleteCostCalls != 1 {
		t.Fatalf("recovered incomplete call: %+v %v", report, err)
	}
}
