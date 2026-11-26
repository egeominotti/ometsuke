package porttest

import (
	"context"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"time"
)

func (r evaluationRepo) GraphReadings(_ context.Context, graph string, revision int, step string, since time.Time) (port.GraphReadings, error) {
	var v port.GraphReadings
	for _, e := range r.d.evals {
		if e.Graph == graph && e.Revision == revision && !e.At.Before(since) {
			v.Reached++
		}
	}
	for _, j := range r.d.judgments {
		if j.Graph != graph || j.Revision != revision || j.Step != step || j.At.Before(since) {
			continue
		}
		switch j.Answer {
		case decision.No:
			v.No++
		case decision.Uncertain:
			v.Uncertain++
		case decision.Yes:
			v.Yes++
			e := r.d.evals[evaluationKey{j.Entry, j.Graph}]
			c := r.d.cases[e.Case]
			if c.Seal != nil && c.Seal.Verdict == audit.Rejected {
				v.Rejected++
			}
		}
	}
	return v, nil
}

func (r evaluationRepo) RecordedProbability(_ context.Context, k port.JudgmentKey) (float64, bool, error) {
	e, ok := r.d.evals[evaluationKey{k.Entry, k.Graph}]
	if !ok || e.Revision != k.Revision {
		return 0, false, nil
	}
	for _, j := range r.d.judgments {
		if j.Entry == k.Entry && j.Graph == k.Graph && j.Revision == k.Revision && j.Step == k.Step && j.Pin == k.Pin && j.Judged {
			return j.Probability, true, nil
		}
	}
	return 0, false, nil
}
