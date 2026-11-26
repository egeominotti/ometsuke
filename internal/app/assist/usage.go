package assist

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

// Usage context exposes aggregates. Provider destinations, configured model
// names and individual requests stay in the local usage report.
func usageFacts(ctx context.Context, read func(context.Context, string, string) (budget.UsageReport, error), q Request) ([]fact, error) {
	report, err := read(ctx, q.UsageFrom, q.UsageTo)
	if err != nil {
		return nil, err
	}
	v := report.Totals
	return []fact{
		reading("From %s through %s UTC, Ometsuke recorded %d model operations; %d failed.", report.From, report.To, v.Calls, v.Failures),
		reading("Providers reported %d input tokens and %d output tokens. Estimated counts are %d input and %d output tokens.", v.ReportedInputTokens, v.ReportedOutputTokens, v.EstimatedInputTokens, v.EstimatedOutputTokens),
		reading("%d calls lack input counts and %d calls lack output counts. The local cost estimate is %d millionths of a US dollar.", v.UnknownInputCalls, v.UnknownOutputCalls, v.EstimatedCostMicros),
	}, nil
}
