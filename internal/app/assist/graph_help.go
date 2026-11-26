package assist

import (
	"fmt"

	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Graph text can contain local identifiers. Expose it in local source labels,
// while the model receives structural facts from the validated definition.
func (s *Service) graphHelp(q *Request) ([]fact, error) {
	if s.runtime.Graph == nil {
		if q.GraphName != "" || q.GraphStep != "" {
			return nil, errs.ErrNotFound
		}
		return nil, nil
	}
	g, ok := s.runtime.Graph(q.GraphName)
	if !ok {
		if q.GraphName != "" || q.GraphStep != "" {
			return nil, errs.ErrNotFound
		}
		return nil, nil
	}
	info := reading("The installed graph is revision %d and has %d defined steps. A terminal proposal requires operator review.", g.Revision(), len(g.Steps()))
	info.label = g.Name() + " · " + info.label
	out := []fact{info}
	if q.GraphStep == "" {
		return out, nil
	}
	if q.GraphStep == decision.Close {
		for _, step := range g.Steps() {
			for _, dest := range step.Exits {
				if dest == decision.Close {
					return append(out, reading("The selected exit records and closes the evaluation without opening a case.")), nil
				}
			}
		}
		return nil, errs.ErrNotFound
	}
	step, ok := g.Step(q.GraphStep)
	if !ok {
		return nil, errs.ErrNotFound
	}
	v := reading("The selected step is an event-evidence check. It evaluates a rule against local observations.")
	switch step.Kind {
	case decision.KindCheck:
		v = reading("The selected step evaluates a condition on the route built so far.")
	case decision.KindAction:
		v = reading("The selected terminal proposes %s. A person reviews the proposal.", step.Propose)
	case decision.KindJudged:
		v = reading("The pinned judge evaluates this step with a no threshold of %g and a yes threshold of %g. Probabilities in between follow the uncertain branch.", step.Thresholds.No, step.Thresholds.Yes)
	}
	v.label = step.Ask + " · " + v.label
	out = append(out, v)
	for _, a := range []decision.Answer{decision.Yes, decision.No, decision.Uncertain} {
		dest, ok := step.Exits[a]
		if !ok {
			continue
		}
		outcome := "records and closes the evaluation"
		label := "Record and close"
		if next, ok := g.Step(dest); ok {
			label = next.Ask
			outcome = fmt.Sprintf("continues to a %s step", next.Kind)
			if next.Kind == decision.KindAction {
				outcome = "proposes " + next.Propose + " for operator review"
			}
		}
		f := reading("The %s branch %s.", a, outcome)
		f.label = string(a) + " → " + label
		out = append(out, f)
	}
	return out, nil
}
