package httpapi

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

func usageTotals(t budget.UsageTotals) apitypes.ModelUsageTotals {
	return apitypes.ModelUsageTotals{
		Calls: t.Calls, LatencySamples: t.LatencySamples, Failures: t.Failures, DurationMs: t.DurationMS,
		HTTPAttempts: t.HTTPAttempts, Retries: t.Retries,
		ReportedInputTokens: t.ReportedInputTokens, ReportedOutputTokens: t.ReportedOutputTokens,
		EstimatedInputTokens: t.EstimatedInputTokens, EstimatedOutputTokens: t.EstimatedOutputTokens,
		UnknownInputCalls: t.UnknownInputCalls, UnknownOutputCalls: t.UnknownOutputCalls,
		EstimatedCostMicros: t.EstimatedCostMicros, IncompleteCostCalls: t.IncompleteCostCalls,
	}
}

func (s *server) GetModelUsage(ctx context.Context, q apitypes.GetModelUsageRequestObject) (apitypes.GetModelUsageResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids reading global model usage"); err != nil {
		return nil, err
	}
	if s.usage == nil {
		return nil, notBuilt()
	}
	var from, to string
	if q.Params.From != nil {
		from = *q.Params.From
	}
	if q.Params.To != nil {
		to = *q.Params.To
	}
	var filter budget.CallKey
	if q.Params.Protocol != nil {
		filter.Protocol = *q.Params.Protocol
	}
	if q.Params.Model != nil {
		filter.Model = *q.Params.Model
	}
	if q.Params.Operation != nil {
		filter.Operation = *q.Params.Operation
	}
	r, err := s.usage.FilteredUsage(ctx, from, to, filter)
	if err != nil {
		return nil, err
	}
	out := apitypes.GetModelUsage200JSONResponse{From: r.From, To: r.To, RetentionDays: budget.RetentionDays, Totals: usageTotals(r.Totals), Groups: []apitypes.ModelUsageGroup{}, Recent: []apitypes.ModelUsageAttempt{}}
	for _, g := range r.Groups {
		out.Groups = append(out.Groups, apitypes.ModelUsageGroup{Protocol: g.Protocol, Model: g.Model, Operation: g.Operation, Totals: usageTotals(g.Totals)})
	}
	for _, c := range r.Recent {
		out.Recent = append(out.Recent, apitypes.ModelUsageAttempt{
			StartedAt: c.StartedAt, DurationKnown: c.DurationKnown, DurationMs: c.DurationMS, HTTPAttempts: c.HTTPAttempts, Retries: max(0, c.HTTPAttempts-1),
			Protocol: c.Protocol, Model: c.Model, Operation: c.Operation, Outcome: c.Outcome,
			InputTokens: c.Input.Value, InputSource: apitypes.TokenSource(c.Input.Source),
			OutputTokens: c.Output.Value, OutputSource: apitypes.TokenSource(c.Output.Source),
			EstimatedCostMicros: c.EstimatedCostMicros, CostComplete: c.CostComplete,
		})
	}
	return out, nil
}
