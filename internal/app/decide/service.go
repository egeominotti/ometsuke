// Package decide evaluates stored entries off the ingest path and records
// the routes that closed or need a person's decision.
package decide

import (
	"cmp"
	"context"
	"fmt"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

type Options struct {
	Workers, Queue int
	Tick           time.Duration
	WhenBudgetOut  string
	CaseOpened     func(id int)
	PrepareCase    func(context.Context, port.Repos, int) error
}
type GraphState struct {
	Graph    decision.Graph
	Runnable bool
	Why      string
}
type program struct {
	GraphState
	enter      port.Predicate
	predicates map[string]port.Predicate
	evidence   decision.Evidence
	judge      port.Judge
}
type Service struct {
	judgeNames []string
	programs   []*program
	sc         port.Screener
	meter      *spend.Meter
	prices     spend.Prices
	store      port.UnitOfWork
	clock      func() time.Time
	opts       Options
	log        *slog.Logger
	entries    chan ledger.EntryID
	slots      chan struct{}
	dropped    atomic.Int64
	running    atomic.Bool
	cache      judgmentCache
	walking    sync.Map
}

func New(gs []decision.Graph, engine port.ExpressionEngine, judges map[string]port.Judge, sc port.Screener, meter *spend.Meter, prices spend.Prices, uow port.UnitOfWork, clock func() time.Time, o Options, log *slog.Logger) (*Service, error) {
	o.Workers = cmp.Or(o.Workers, 2)
	o.Queue = cmp.Or(o.Queue, 10000)
	o.Tick = cmp.Or(o.Tick, 250*time.Millisecond)
	if o.Workers < 1 || o.Queue < 1 || o.Tick <= 0 {
		return nil, fmt.Errorf("evaluation workers, queue and tick must be positive")
	}
	if log == nil {
		log = slog.Default()
	}
	s := &Service{judgeNames: slices.Sorted(maps.Keys(judges)), sc: sc, meter: meter, prices: prices, store: uow, clock: clock, opts: o, log: log, entries: make(chan ledger.EntryID, o.Queue), slots: make(chan struct{}, o.Queue)}
	offers := map[decision.JudgePin]bool{}
	for _, g := range gs {
		p := &program{Graph: g, Runnable: true, predicates: map[string]port.Predicate{}}
		var err error
		if p.enter, err = engine.Compile(g.Enter()); err != nil {
			return nil, fmt.Errorf("graph %s enter: %w", g.Name(), err)
		}
		for _, step := range g.Steps() {
			switch step.Kind {
			case decision.KindRead, decision.KindCheck:
				pred, err := engine.Compile(step.Expr)
				if err != nil {
					return nil, fmt.Errorf("graph %s step %s: %w", g.Name(), step.Name, err)
				}
				p.predicates[step.Name] = pred
			case decision.KindJudged:
				if p.evidence.MaxEntries == 0 {
					p.evidence = step.Evidence
				}
			}
		}
		if p.evidence.MaxEntries == 0 {
			p.evidence = decision.Evidence{Scope: decision.ScopeProcessTree, Window: time.Minute, MaxEntries: 40}
		} else {
			pin := g.Judge()
			p.judge = judges[pin.Name]
			if p.judge == nil || p.judge.Name() != pin.Name {
				p.judge = nil
				p.Runnable = false
				p.Why = "no-judge"
			} else {
				offered, ok := offers[pin]
				if !ok {
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					offered, err = p.judge.Offers(ctx, pin.Version)
					cancel()
					if err != nil {
						offered = true
						log.Warn("judge could not confirm model availability", "judge", pin.Name, "version", pin.Version)
					}
					offers[pin] = offered
				}
				if !offered {
					p.Runnable = false
					p.Why = "pin-not-offered"
				}
			}
		}
		s.programs = append(s.programs, p)
	}
	return s, nil
}
func (s *Service) Graphs() []GraphState {
	states := make([]GraphState, len(s.programs))
	for i, p := range s.programs {
		states[i] = p.GraphState
	}
	return states
}
