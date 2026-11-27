package egress

import (
	"slices"
	"time"
)

// History retains a bounded sample per workload generation, newest by event time.
// Omitted counts older than the measured windows are explicitly uncertain.
type History struct {
	Attempts                                []Attempt
	Gaps                                    []Gap
	Evicted                                 uint64
	EvictedUntil, GapHistoryUntil, LastPoll time.Time
}

type Gap struct {
	From, Until time.Time
	Lost        uint64
}

func (h *History) AddGap(from, until time.Time, lost uint64) {
	if from.IsZero() {
		from = until
	}
	h.Gaps = append(h.Gaps, Gap{From: from, Until: until, Lost: lost})
	if len(h.Gaps) > MaxEvidence {
		drop := len(h.Gaps) - MaxEvidence
		for _, g := range h.Gaps[:drop] {
			if g.Until.After(h.GapHistoryUntil) {
				h.GapHistoryUntil = g.Until
			}
		}
		h.Gaps = slices.Clone(h.Gaps[drop:])
	}
}

func (h *History) Append(attempts []Attempt, now time.Time) {
	h.Attempts = append(h.Attempts, attempts...)
	slices.SortStableFunc(h.Attempts, func(a, b Attempt) int { return a.At.Compare(b.At) })
	start := max(0, len(h.Attempts)-MaxEvidence)
	before := now.Add(-MaxWindow)
	for start < len(h.Attempts) && h.Attempts[start].At.Before(before) {
		start++
	}
	for _, a := range h.Attempts[:start] {
		h.Evicted = Sum(h.Evicted, a.Count)
		if a.At.After(h.EvictedUntil) {
			h.EvictedUntil = a.At
		}
	}
	h.Attempts = slices.Clone(h.Attempts[start:])
}

func (h History) Summarize(p Profile, from, until time.Time) (Preview, []Destination) {
	out, ds := Summarize(p.Rules, h.Attempts, from, until)
	out.Evicted = h.Evicted
	out.Gaps = p.ObservedSince == nil || from.Before(*p.ObservedSince) || !from.After(h.EvictedUntil) || !from.After(h.GapHistoryUntil)
	for _, g := range h.Gaps {
		if !g.Until.Before(from) && g.From.Before(until) {
			out.Lost = Sum(out.Lost, g.Lost)
			out.Gaps = true
		}
	}
	return out, ds
}
