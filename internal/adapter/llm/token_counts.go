package llm

import (
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

func negative[T ~int32 | ~int64](counts ...*T) bool {
	for _, n := range counts {
		if n != nil && *n < 0 {
			return true
		}
	}
	return false
}

// The int32 provider counters fit in int64 even when cache or reasoning tokens are added.
func sumCounts(counts ...*int32) *int64 {
	var total int64
	var found bool
	for _, n := range counts {
		if n != nil {
			found = true
			total += int64(*n)
		}
	}
	if !found {
		return nil
	}
	return &total
}

// The daily budget allows for missing usage on each side independently.
// Telemetry keeps partial reports and estimates visible text when all usage is missing.
func accountMissingTokens(usage budget.Usage, promptBytes int, text string) budget.Usage {
	input, output := usage.Counts()
	if input.Source != "unknown" && output.Source != "unknown" {
		return usage
	}
	missingBoth := input.Source == "unknown" && output.Source == "unknown"
	usage.Estimated = true
	usage.InputObservation, usage.OutputObservation = input, output
	if input.Source == "unknown" {
		usage.InputTokens = budget.Estimate(promptBytes).InputTokens
		if missingBoth {
			usage.InputObservation = budget.TokenCount{Value: usage.InputTokens, Source: "estimated"}
		}
	}
	if output.Source == "unknown" {
		usage.OutputTokens = port.ModelMaxOutputTokens
		if missingBoth && text != "" {
			usage.OutputObservation = budget.TokenCount{Value: budget.Estimate(len(text)).InputTokens, Source: "estimated"}
		}
	}
	return usage
}
