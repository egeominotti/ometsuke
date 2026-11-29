package decision

import (
	"cmp"
	"context"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Facts are what a step is asked about: the entry that entered the graph,
// its container, the entries related to it, and the confidence of the
// route so far, which Walk sets before every read and check.
type Facts struct {
	Entry             ledger.Entry
	Container         ledger.Container
	ImageChangesKnown bool
	ImageAddedFiles   []string
	Entries           []ledger.Entry
	RouteConfidence   float64
}

// Oracle answers a graph's questions. Read answers read and check steps;
// Judge answers judged steps, and reports a judgment it could not make as
// one with Judged false and the reason in Why, not as an error. An error
// from either ends the walk.
type Oracle interface {
	Read(ctx context.Context, s Step, f Facts) (bool, error)
	Judge(ctx context.Context, s Step, f Facts) (Judgment, error)
}

// Investigator is an optional Oracle capability that answers KindInvestigated
// steps using an LLM investigation of the screened evidence. Oracles that do
// not implement Investigator follow the uncertain exit.
type Investigator interface {
	Investigate(ctx context.Context, s Step, f Facts) (Answer, string, error)
}

// Outcome is how a walk ended: Closed when an exit led to Close, or the
// action step reached (Step) and what it proposes (Propose).
type Outcome struct {
	Closed  bool
	Propose string
	Step    string
}

// Walk follows g's exits from its start, asking o at each step, until an
// exit closes or an action is reached. A judged step that was not judged
// goes down its uncertain exit. On an error, from o, from ctx or from a
// probability outside 0 to 1, Walk returns the route so far, no outcome
// and the error. It takes at most as many hops as g has steps.
func Walk(ctx context.Context, g Graph, f Facts, o Oracle) (Route, Outcome, error) {
	var r Route
	name := g.f.Start
	for range len(g.f.Steps) {
		if err := ctx.Err(); err != nil {
			return r, Outcome{}, fmt.Errorf("graph %q at step %q: %w", g.f.Name, name, err)
		}
		s, ok := g.Step(name)
		if !ok {
			return r, Outcome{}, fmt.Errorf("graph %q: step %q is not in the graph: %w", g.f.Name, name, errs.ErrInvalid)
		}
		if s.Kind == KindAction {
			return r, Outcome{Propose: s.Propose, Step: s.Name}, nil
		}
		hop, err := ask(ctx, s, f, r, o)
		if err != nil {
			return r, Outcome{}, fmt.Errorf("graph %q, step %q: %w", g.f.Name, s.Name, err)
		}
		if s.Kind == KindInvestigated {
			hop.Rule = cmp.Or(hop.Rule, s.Proposition)
		} else {
			hop.Rule = s.Expr
		}
		hop.Says = s.Says[hop.Answer]
		hop.Thresholds, hop.Scope = s.Thresholds, s.Evidence.Scope
		r.Hops = append(r.Hops, hop)
		if name = s.Exits[hop.Answer]; name == Close {
			return r, Outcome{Closed: true}, nil
		}
	}
	// NewGraph refuses cycles, so a valid graph never gets here.
	return r, Outcome{}, fmt.Errorf("graph %q: no end after %d steps: %w", g.f.Name, len(g.f.Steps), errs.ErrInvalid)
}

// ask puts step s to o and returns the hop it answered.
func ask(ctx context.Context, s Step, f Facts, r Route, o Oracle) (Hop, error) {
	hop := Hop{Step: s.Name, Kind: s.Kind, Ask: s.Ask}
	switch s.Kind {
	case KindInvestigated:
		inv, ok := o.(Investigator)
		if !ok {
			hop.Answer = Uncertain
			return hop, nil
		}
		ans, note, err := inv.Investigate(ctx, s, f)
		if err != nil {
			return Hop{}, err
		}
		switch ans {
		case Yes, No, Uncertain:
			hop.Answer = ans
		default:
			hop.Answer = Uncertain
		}
		hop.Rule = note
		return hop, nil
	case KindJudged:
		j, err := o.Judge(ctx, s, f)
		if err != nil {
			return Hop{}, err
		}
		hop.Judgment = &j
		if !j.Judged {
			hop.Answer = Uncertain
			return hop, nil
		}
		// Written so that NaN, which fails every comparison, is refused.
		if !(j.Probability >= 0 && j.Probability <= 1) {
			return Hop{}, fmt.Errorf("the judge answered %v, which is not a probability from 0 to 1: %w", j.Probability, errs.ErrInvalid)
		}
		hop.Answer = s.Thresholds.Verdict(j.Probability)
		return hop, nil
	default:
		f.RouteConfidence = r.Confidence()
		yes, err := o.Read(ctx, s, f)
		if err != nil {
			return Hop{}, err
		}
		hop.Answer = No
		if yes {
			hop.Answer = Yes
		}
		return hop, nil
	}
}
