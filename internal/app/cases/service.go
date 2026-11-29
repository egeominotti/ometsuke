// Package cases explains a graph's proposals and records operator decisions.
package cases

import (
	"log/slog"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type Options struct {
	Explainer port.Explainer
	Screener  port.Screener
	Schema    port.PolicySchema
	Meter     *spend.Meter
	Prices    spend.Prices
}

type Service struct {
	uow      port.UnitOfWork
	clock    func() time.Time
	operator string
	log      *slog.Logger
	o        Options

	mu           sync.Mutex
	running      bool
	recovered    chan struct{} // closed after the worker has recovered interrupted drafts
	restore      bool
	restoring    bool
	restoreAfter int
	retryAt      time.Time
	retryDelay   time.Duration
	wake         chan struct{}
	queue        []int
	writing      map[int]chan struct{}
	insight      chan ledger.EntryID
	insightBusy  bool
}

func New(uow port.UnitOfWork, clock func() time.Time, operator string, log *slog.Logger, options ...Options) *Service {
	if log == nil {
		log = slog.Default()
	}
	if clock == nil {
		clock = time.Now
	}
	var o Options
	if len(options) > 0 {
		o = options[0]
	}
	return &Service{uow: uow, clock: clock, operator: operator, log: log, o: o,
		recovered: make(chan struct{}), wake: make(chan struct{}, 1), writing: make(map[int]chan struct{}), insight: make(chan ledger.EntryID, 1)}
}

// SetExplainer switches future model calls and resumes any durable drafts left
// while there was no model. A running call keeps its original provider.
func (s *Service) SetExplainer(explainer port.Explainer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.o.Explainer == nil && explainer != nil {
		s.restore = true
		s.signal()
	}
	s.o.Explainer = explainer
}

func (s *Service) explainer() port.Explainer {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.o.Explainer
}
