package decide

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const (
	defaultCompareLimit = 200
	maxCompareDiffs     = 25
)

// CompareRequest selects two graph candidates (loaded name or raw YAML) with
// optional threshold overrides to replay against the same ledger snapshot (J-8).
type CompareRequest struct {
	LeftGraph  string
	LeftYAML   string
	LeftNoAt   *float64
	LeftYesAt  *float64
	RightGraph string
	RightYAML  string
	RightNoAt  *float64
	RightYesAt *float64
	Limit      int
	LiveJudge  bool
}

// CompareDiff records one ledger entry whose outcome differed between left and right.
type CompareDiff struct {
	EntryID          string
	At               time.Time
	Binary           string
	LeftOutcome      string
	RightOutcome     string
	LeftProbability  *float64
	RightProbability *float64
}

// CompareResult summarizes both replays side by side and lists diverging entries.
type CompareResult struct {
	Sampled      int
	Left         Replay
	Right        Replay
	ChangedCount int
	Diffs        []CompareDiff
}

// Compare walks one consistent ledger snapshot through two graph definitions or
// threshold variants so operators can calibrate changes before sealing them.
func (s *Service) Compare(ctx context.Context, req CompareRequest) (CompareResult, error) {
	limit := req.Limit
	if limit <= 0 {
		limit = defaultCompareLimit
	}
	if limit > defaultCompareLimit {
		return CompareResult{}, errs.Invalid("Compare limit too high", fmt.Sprintf("Limit must be between 1 and %d.", defaultCompareLimit))
	}
	leftProg, leftBase, err := s.resolveCandidate("left", req.LeftGraph, req.LeftYAML, req.LeftNoAt, req.LeftYesAt)
	if err != nil {
		return CompareResult{}, err
	}
	rightProg, rightBase, err := s.resolveCandidate("right", req.RightGraph, req.RightYAML, req.RightNoAt, req.RightYesAt)
	if err != nil {
		return CompareResult{}, err
	}

	res := CompareResult{
		Left:  Replay{Graph: leftProg.Graph.Name(), Revision: leftProg.Graph.Revision()},
		Right: Replay{Graph: rightProg.Graph.Name(), Revision: rightProg.Graph.Revision()},
	}
	judging := s.judging.Load()
	var entries []ledger.Entry
	err = s.store.Read(ctx, func(r port.Repos) error {
		page, err := r.Entries().List(ctx, ledger.Query{Limit: limit})
		if err != nil {
			return err
		}
		entries = page.Entries
		return nil
	})
	if err != nil {
		return CompareResult{}, err
	}
	res.Sampled = len(entries)
	res.Left.Sampled = len(entries)
	res.Right.Sampled = len(entries)
	for _, e := range entries {
		lo, lp, err := s.walkCompare(ctx, leftProg, leftBase, e, &res.Left, judging, req.LiveJudge)
		if err != nil {
			return CompareResult{}, err
		}
		ro, rp, err := s.walkCompare(ctx, rightProg, rightBase, e, &res.Right, judging, req.LiveJudge)
		if err != nil {
			return CompareResult{}, err
		}
		if lo != ro {
			res.ChangedCount++
			if len(res.Diffs) < maxCompareDiffs {
				res.Diffs = append(res.Diffs, CompareDiff{
					EntryID: string(e.ID), At: e.At, Binary: e.Process.Binary,
					LeftOutcome: lo, RightOutcome: ro, LeftProbability: lp, RightProbability: rp,
				})
			}
		}
	}
	return res, nil
}

func (s *Service) resolveCandidate(side, name, rawYAML string, noAt, yesAt *float64) (*program, *decision.Graph, error) {
	var g decision.Graph
	var base *decision.Graph
	if rawYAML != "" {
		if s.opts.Codec == nil {
			return nil, nil, errs.NotConfigured("Graph parser unavailable", "No YAML graph codec is configured.")
		}
		parsed, err := s.opts.Codec.Parse(side+".yaml", []byte(rawYAML))
		if err != nil {
			return nil, nil, err
		}
		g = parsed
		if loaded, ok := s.findProgram(g.Name()); ok {
			b := loaded.Graph
			base = &b
		}
	} else {
		loaded, ok := s.findProgram(name)
		if !ok {
			return nil, nil, errs.ErrNotFound
		}
		g = loaded.Graph
		b := loaded.Graph
		base = &b
	}
	if noAt != nil || yesAt != nil {
		tuned, err := applyThresholds(g, noAt, yesAt)
		if err != nil {
			return nil, nil, err
		}
		g = tuned
	}
	p, err := compileProgram(s.engine, g)
	if err != nil {
		return nil, nil, errs.Invalid("Graph expression failed to compile", err.Error())
	}
	return p, base, nil
}

func applyThresholds(g decision.Graph, noAt, yesAt *float64) (decision.Graph, error) {
	steps := g.Steps()
	changed := false
	for i := range steps {
		if steps[i].Kind != decision.KindJudged {
			continue
		}
		if noAt != nil {
			steps[i].Thresholds.No = *noAt
			changed = true
		}
		if yesAt != nil {
			steps[i].Thresholds.Yes = *yesAt
			changed = true
		}
	}
	if !changed {
		return g, nil
	}
	return decision.NewGraph(decision.Fields{
		Name: g.Name(), About: g.About(), Revision: g.Revision(), Judge: g.Judge(),
		Enter: g.Enter(), Settle: g.Settle(), Start: g.Start(), Steps: steps,
	})
}

func (s *Service) walkCompare(ctx context.Context, p *program, base *decision.Graph, e ledger.Entry, acc *Replay, judging *judgeConfig, liveJudge bool) (string, *float64, error) {
	f := decision.Facts{Entry: e, Container: ledger.Container{ID: e.Process.Container}}
	if p.enter.Inputs().Container {
		if err := s.store.Read(ctx, func(r port.Repos) (err error) {
			f.Container, err = readContainer(ctx, r.Containers(), e.Process.Container)
			return err
		}); err != nil {
			return "", nil, err
		}
	}
	matches, err := p.enter.Eval(ctx, f)
	if err != nil {
		return "", nil, err
	}
	if !matches {
		acc.Skipped++
		return "skipped", nil, nil
	}
	o := compareOracle{s: s, p: p, base: base, judging: judging, liveJudge: liveJudge}
	_, outcome, err := decision.Walk(ctx, p.Graph, f, &o)
	switch {
	case errors.Is(err, errMissingJudgment):
		acc.Unavailable++
		return "unavailable", o.lastProb, nil
	case err != nil:
		return "", nil, err
	case outcome.Closed:
		acc.Closed++
		return "closed", o.lastProb, nil
	case outcome.Propose == decision.ProposeReview:
		acc.Review++
		return decision.ProposeReview, o.lastProb, nil
	case outcome.Propose == decision.ProposeIsolate:
		acc.Isolate++
		return decision.ProposeIsolate, o.lastProb, nil
	case outcome.Propose == decision.ProposeFreeze:
		acc.Freeze++
		return decision.ProposeFreeze, o.lastProb, nil
	case outcome.Propose == decision.ProposeKill:
		acc.Kill++
		return decision.ProposeKill, o.lastProb, nil
	default:
		return "closed", o.lastProb, nil
	}
}

type compareOracle struct {
	s         *Service
	p         *program
	base      *decision.Graph
	judging   *judgeConfig
	liveJudge bool
	facts     *decision.Facts
	lastProb  *float64
}

func (o *compareOracle) loadFacts(ctx context.Context, e ledger.Entry) (decision.Facts, error) {
	if o.facts == nil {
		var related decision.Facts
		err := o.s.store.Read(ctx, func(r port.Repos) (err error) {
			related, err = evidence(ctx, r, e, o.p)
			return err
		})
		if err != nil {
			return decision.Facts{}, err
		}
		o.facts = &related
	}
	return *o.facts, nil
}

func (o *compareOracle) Read(ctx context.Context, step decision.Step, f decision.Facts) (bool, error) {
	return o.p.read(ctx, step, f, func() (decision.Facts, error) {
		return o.loadFacts(ctx, f.Entry)
	})
}

func (o *compareOracle) Judge(ctx context.Context, step decision.Step, f decision.Facts) (decision.Judgment, error) {
	g := o.p.Graph
	var prob float64
	var ok bool
	err := o.s.store.Read(ctx, func(r port.Repos) error {
		k := port.JudgmentKey{Entry: f.Entry.ID, Graph: g.Name(), Revision: g.Revision(), Step: step.Name, Pin: g.Judge()}
		var err error
		prob, ok, err = r.Evaluations().RecordedProbability(ctx, k)
		if err != nil || ok {
			return err
		}
		if o.base != nil && (o.base.Revision() != g.Revision() || o.base.Name() != g.Name()) && o.base.Judge() == g.Judge() {
			bk := port.JudgmentKey{Entry: f.Entry.ID, Graph: o.base.Name(), Revision: o.base.Revision(), Step: step.Name, Pin: g.Judge()}
			prob, ok, err = r.Evaluations().RecordedProbability(ctx, bk)
		}
		return err
	})
	if err != nil {
		return decision.Judgment{}, err
	}
	if !ok && o.liveJudge && o.judging != nil {
		if binding := o.judging.pins[g.Judge()]; binding.judge != nil {
			loaded, err := o.loadFacts(ctx, f.Entry)
			if err != nil {
				return decision.Judgment{}, err
			}
			text := disclosure.NewDocument(loaded.Entry.Node, loaded.Container, loaded.Entries, disclosure.Default, o.s.sc.Screen).Text()
			key := cacheKey{g.Judge(), step.Proposition, sha256.Sum256([]byte(text))}
			if live := o.judging.cache.answer(ctx, key, o.s.clock, func() decision.Judgment {
				return (&oracle{s: o.s, p: o.p, judging: o.judging}).ask(ctx, binding.judge, g.Judge(), step.Proposition, text)
			}); live.Judged {
				prob, ok = live.Probability, true
			}
		}
	}
	if !ok {
		return decision.Judgment{}, errMissingJudgment
	}
	p := prob
	o.lastProb = &p
	return decision.Judgment{Pin: g.Judge(), Judged: true, Probability: prob}, nil
}
