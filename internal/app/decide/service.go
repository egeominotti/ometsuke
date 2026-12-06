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
	Explainer      port.Explainer
	Codec          port.GraphCodec
	Writer         port.GraphWriter
	Changes        port.ContainerChanges
	Operator       string
	OnGraphSaved   func(decision.Graph)
	CaseOpened     func(id int)
	// PrepareCase can suppress the post-commit notification when no draft was requested.
	PrepareCase func(context.Context, port.Repos, int) (bool, error)
}
type explainerBox struct{ ex port.Explainer }
type changesBox struct{ ch port.ContainerChanges }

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
	model    atomic.Pointer[explainerBox]
	changes  atomic.Pointer[changesBox]
	engine   port.ExpressionEngine
	progMu   sync.RWMutex
	saveMu   sync.Mutex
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
	s := &Service{engine: engine, sc: sc, meter: meter, prices: prices, store: uow, clock: clock, opts: o, log: log, entries: make(chan ledger.EntryID, o.Queue), slots: make(chan struct{}, o.Queue)}
	s.SetExplainer(o.Explainer)
	s.SetContainerChanges(o.Changes)
	for _, g := range gs {
		p, err := compileProgram(engine, g)
		if err != nil {
			return nil, err
		}
		s.programs = append(s.programs, p)
	}
	s.SetJudge(judges, o.WhenBudgetOut)
	return s, nil
}

func compileProgram(engine port.ExpressionEngine, g decision.Graph) (*program, error) {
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
		case decision.KindInvestigated:
			if p.evidence.MaxEntries == 0 {
				p.evidence = step.Evidence
			}
		}
	}
	if p.evidence.MaxEntries == 0 {
		p.evidence = decision.Evidence{Scope: decision.ScopeProcessTree, Window: time.Minute, MaxEntries: 40}
	}
	return p, nil
}

// SetExplainer updates the language model used by KindInvestigated graph steps.
func (s *Service) SetExplainer(ex port.Explainer) {
	s.model.Store(&explainerBox{ex: ex})
}

func (s *Service) explainer() port.Explainer {
	if box := s.model.Load(); box != nil {
		return box.ex
	}
	return nil
}

// SetContainerChanges attaches an optional read-only container overlay inspector
// (e.g. Docker /containers/{id}/changes) for CEL image membership checks.
func (s *Service) SetContainerChanges(ch port.ContainerChanges) {
	s.changes.Store(&changesBox{ch: ch})
}

func (s *Service) containerChanges() port.ContainerChanges {
	if box := s.changes.Load(); box != nil {
		return box.ch
	}
	return nil
}

func (s *Service) loadedPrograms() []*program {
	s.progMu.RLock()
	defer s.progMu.RUnlock()
	out := make([]*program, len(s.programs))
	copy(out, s.programs)
	return out
}
