package budget

import (
	"cmp"
	"slices"
	"time"
)

const RetentionDays = 90
const RecentCalls = 50

type TokenCount struct {
	Value  int64
	Source string
}

func (u Usage) Counts() (TokenCount, TokenCount) {
	count := func(value int64, observed TokenCount) TokenCount {
		if observed.Source != "" {
			return observed
		}
		if u.Estimated && value > 0 {
			return TokenCount{value, "estimated"}
		}
		if value > 0 {
			return TokenCount{value, "reported"}
		}
		return TokenCount{Source: "unknown"}
	}
	return count(u.InputTokens, u.InputObservation), count(u.OutputTokens, u.OutputObservation)
}

// Reported preserves the distinction between an explicit zero and a missing counter.
func Reported(input, output *int64) Usage {
	var u Usage
	if input != nil && *input >= 0 {
		u.InputTokens = *input
		if *input == 0 {
			u.InputObservation.Source = "reported"
		}
	}
	if output != nil && *output >= 0 {
		u.OutputTokens = *output
		if *output == 0 {
			u.OutputObservation.Source = "reported"
		}
	}
	return u
}

type CallKey struct{ Protocol, Model, Operation string }

type Call struct {
	// ID is generated once and updated in place across sends and settlement.
	ID string
	CallKey
	StartedAt                   time.Time
	DurationMS, HTTPAttempts    int64
	Outcome                     string
	Input, Output               TokenCount
	EstimatedCostMicros         int64
	CostComplete, DurationKnown bool
}
type UsageTotals struct {
	Calls, Failures, DurationMS, LatencySamples, HTTPAttempts, Retries                     int64
	ReportedInputTokens, ReportedOutputTokens, EstimatedInputTokens, EstimatedOutputTokens int64
	UnknownInputCalls, UnknownOutputCalls, EstimatedCostMicros, IncompleteCostCalls        int64
}

func (x *UsageTotals) Add(y UsageTotals) {
	x.IncompleteCostCalls += y.IncompleteCostCalls
	x.Calls += y.Calls
	x.LatencySamples += y.LatencySamples
	x.HTTPAttempts += y.HTTPAttempts
	x.Retries += y.Retries
	x.Failures += y.Failures
	x.DurationMS += y.DurationMS
	x.ReportedInputTokens = int64(Micros(x.ReportedInputTokens).Plus(Micros(y.ReportedInputTokens)))
	x.ReportedOutputTokens = int64(Micros(x.ReportedOutputTokens).Plus(Micros(y.ReportedOutputTokens)))
	x.EstimatedInputTokens = int64(Micros(x.EstimatedInputTokens).Plus(Micros(y.EstimatedInputTokens)))
	x.EstimatedOutputTokens = int64(Micros(x.EstimatedOutputTokens).Plus(Micros(y.EstimatedOutputTokens)))
	x.UnknownInputCalls += y.UnknownInputCalls
	x.UnknownOutputCalls += y.UnknownOutputCalls
	x.EstimatedCostMicros = int64(Micros(x.EstimatedCostMicros).Plus(Micros(y.EstimatedCostMicros)))
}

func (c Call) Totals() UsageTotals {
	t := UsageTotals{Calls: 1, HTTPAttempts: c.HTTPAttempts, Retries: max(0, c.HTTPAttempts-1), DurationMS: c.DurationMS, EstimatedCostMicros: c.EstimatedCostMicros}
	if c.DurationKnown {
		t.LatencySamples = 1
	}
	if !c.CostComplete {
		t.IncompleteCostCalls = 1
	}
	if c.Outcome != "success" && c.Outcome != "in-progress" {
		t.Failures = 1
	}
	switch c.Input.Source {
	case "reported":
		t.ReportedInputTokens = c.Input.Value
	case "estimated":
		t.EstimatedInputTokens = c.Input.Value
	default:
		t.UnknownInputCalls = 1
	}
	switch c.Output.Source {
	case "reported":
		t.ReportedOutputTokens = c.Output.Value
	case "estimated":
		t.EstimatedOutputTokens = c.Output.Value
	default:
		t.UnknownOutputCalls = 1
	}
	return t
}

type UsageGroup struct {
	CallKey
	Totals UsageTotals
}
type UsageReport struct {
	From, To string
	Totals   UsageTotals
	Groups   []UsageGroup
	Recent   []Call
}

// Observe consumes calls newest first. Totals include every selected call.
func (r *UsageReport) Observe(c Call, groups map[CallKey]UsageTotals) {
	t := groups[c.CallKey]
	t.Add(c.Totals())
	groups[c.CallKey] = t
	if len(r.Recent) < RecentCalls {
		r.Recent = append(r.Recent, c)
	}
}

func (r *UsageReport) Summarize(groups map[CallKey]UsageTotals) {
	for k, t := range groups {
		r.Groups = append(r.Groups, UsageGroup{CallKey: k, Totals: t})
	}
	slices.SortFunc(r.Groups, func(a, b UsageGroup) int {
		return cmp.Or(cmp.Compare(b.Totals.Calls, a.Totals.Calls), cmp.Compare(a.Protocol, b.Protocol), cmp.Compare(a.Model, b.Model), cmp.Compare(a.Operation, b.Operation))
	})
	for _, group := range r.Groups {
		r.Totals.Add(group.Totals)
	}
}
