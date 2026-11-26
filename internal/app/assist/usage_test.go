package assist_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
)

func TestUsageHelpSendsOnlyTotalsForTheSelectedPeriod(t *testing.T) {
	m := &reader{claims: []casework.Claim{{Text: "See the usage totals.", Refs: []int{1}}}}
	r := assist.Runtime{Usage: func(_ context.Context, from, to string) (budget.UsageReport, error) {
		if from != "2026-11-20" || to != "2026-11-22" {
			t.Fatal("the selected UTC range was lost")
		}
		return budget.UsageReport{From: from, To: to, Totals: budget.UsageTotals{Calls: 7, Failures: 2, ReportedInputTokens: 120, ReportedOutputTokens: 43, EstimatedInputTokens: 70, UnknownOutputCalls: 3}, Groups: []budget.UsageGroup{{Model: "tenant-secret"}}}, nil
	}}
	s := assist.NewLive(porttest.NewStore(), m, time.Now, r)
	if _, err := s.Ask(t.Context(), assist.Request{Section: "settings", Topic: "model-usage", UsageFrom: "2026-11-20", UsageTo: "2026-11-22", Question: "Which token totals are estimates?"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(m.brief.Document, "tenant-secret") {
		t.Fatal("private model identifier was sent outside the usage view")
	}
	for _, want := range []string{"2026-11-20", "2026-11-22", "7 model operations", "2 failed", "120 input", "43 output", "70 input", "3 calls lack output"} {
		if !strings.Contains(m.brief.Document, want) {
			t.Errorf("usage help lacks %s", want)
		}
	}
}
