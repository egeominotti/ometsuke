package decide

import (
	"context"
	"errors"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Replay counts mutually exclusive outcomes from a local, read-only graph walk.
type Replay struct {
	Graph                                                                          string
	Revision, Sampled, Skipped, Closed, Review, Isolate, Freeze, Kill, Unavailable int
}

// Replay samples the newest ledger entries in the same read snapshot as their
// evidence and recorded judgments. It works with or without a configured judge.
func (s *Service) Replay(ctx context.Context, name string) (Replay, error) {
	for _, p := range s.loadedPrograms() {
		if p.Graph.Name() != name {
			continue
		}
		v := Replay{Graph: name, Revision: p.Graph.Revision()}
		err := s.store.Read(ctx, func(r port.Repos) error {
			page, err := r.Entries().List(ctx, ledger.Query{Limit: 200})
			if err != nil {
				return err
			}
			v.Sampled = len(page.Entries)
			for _, e := range page.Entries {
				if err := v.visit(ctx, r, p, e); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return Replay{}, err
		}
		return v, nil
	}
	return Replay{}, errs.ErrNotFound
}

func (v *Replay) visit(ctx context.Context, r port.Repos, p *program, e ledger.Entry) error {
	f := decision.Facts{Entry: e, Container: ledger.Container{ID: e.Process.Container}}
	if p.enter.Inputs().Container {
		c, err := readContainer(ctx, r.Containers(), e.Process.Container)
		if err != nil {
			return err
		}
		f.Container = c
	}
	matches, err := p.enter.Eval(ctx, f)
	if err != nil {
		return err
	}
	if !matches {
		v.Skipped++
		return nil
	}
	o := replayOracle{r: r, p: p}
	_, outcome, err := decision.Walk(ctx, p.Graph, f, &o)
	switch {
	case errors.Is(err, errMissingJudgment):
		v.Unavailable++
	case err != nil:
		return err
	case outcome.Closed:
		v.Closed++
	case outcome.Propose == decision.ProposeReview:
		v.Review++
	case outcome.Propose == decision.ProposeIsolate:
		v.Isolate++
	case outcome.Propose == decision.ProposeFreeze:
		v.Freeze++
	case outcome.Propose == decision.ProposeKill:
		v.Kill++
	}
	return nil
}

var errMissingJudgment = errors.New("recorded judgment unavailable")

type replayOracle struct {
	r     port.Repos
	p     *program
	facts *decision.Facts
}

func (o *replayOracle) Read(ctx context.Context, step decision.Step, f decision.Facts) (bool, error) {
	return o.p.read(ctx, step, f, func() (decision.Facts, error) {
		if o.facts == nil {
			related, err := evidence(ctx, o.r, f.Entry, o.p)
			if err != nil {
				return decision.Facts{}, err
			}
			o.facts = &related
		}
		return *o.facts, nil
	})
}

func (o *replayOracle) Judge(ctx context.Context, step decision.Step, f decision.Facts) (decision.Judgment, error) {
	g := o.p.Graph
	k := port.JudgmentKey{Entry: f.Entry.ID, Graph: g.Name(), Revision: g.Revision(), Step: step.Name, Pin: g.Judge()}
	prob, ok, err := o.r.Evaluations().RecordedProbability(ctx, k)
	if err != nil {
		return decision.Judgment{}, err
	}
	if !ok {
		return decision.Judgment{}, errMissingJudgment
	}
	return decision.Judgment{Pin: k.Pin, Judged: true, Probability: prob}, nil
}
