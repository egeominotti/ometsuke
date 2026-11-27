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
	"sync"
	"sync/atomic"
	"time"
)

type Options struct {
	Workers, Queue int
	Tick           time.Duration
	WhenBudgetOut  string
	CaseOpened     func(id int)
	// PrepareCase can suppress the post-commit notification when no draft was requested.
	PrepareCase func(context.Context, port.Repos, int) (bool, error)
}
type GraphState struct {
	Graph    decision.Graph
	Runnable bool
	Why      string
}
type program struct {
	Graph      decision.Graph
	enter      port.Predicate
	predicates map[string]port.Predicate
	evidence   decision.Evidence
	needsJudge bool
}
type Service struct {
	judging  atomic.Pointer[judgeConfig]
	programs []*program
	sc       port.Screener
	meter    *spend.Meter
	prices   spend.Prices
	store    port.UnitOfWork
	clock    func() time.Time
	opts     Options
	log      *slog.Logger
	entries  chan ledger.EntryID
	slots    chan struct{}
	dropped  atomic.Int64
	running  atomic.Bool
	walking  sync.Map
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
	s := &Service{sc: sc, meter: meter, prices: prices, store: uow, clock: clock, opts: o, log: log, entries: make(chan ledger.EntryID, o.Queue), slots: make(chan struct{}, o.Queue)}
	for _, g := range gs {
		p := &program{Graph: g, predicates: map[string]port.Predicate{}}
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
				p.needsJudge = true
				if p.evidence.MaxEntries == 0 {
					p.evidence = step.Evidence
				}
			}
		}
		if p.evidence.MaxEntries == 0 {
			p.evidence = decision.Evidence{Scope: decision.ScopeProcessTree, Window: time.Minute, MaxEntries: 40}
		}
		s.programs = append(s.programs, p)
	}
	s.SetJudge(judges, o.WhenBudgetOut)
	return s, nil
}
