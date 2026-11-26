package decide

import (
	"container/heap"
	"context"
	"errors"
	"fmt"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"regexp"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// Publish retains only the durable entry ID. The same slot bounds its
// lifetime through matching, settling and all graph walks.
func (s *Service) Publish(e ledger.Entry) {
	select {
	case s.slots <- struct{}{}:
		s.entries <- e.ID
	default:
		s.dropped.Add(1)
	}
}

type matched struct {
	entry     ledger.EntryID
	remaining atomic.Int32
}
type job struct {
	batch *matched
	p     *program
	due   time.Time
	err   error
}
type schedule []job

func (h schedule) Len() int           { return len(h) }
func (h schedule) Less(i, j int) bool { return h[i].due.Before(h[j].due) }
func (h schedule) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *schedule) Push(x any)        { *h = append(*h, x.(job)) }
func (h *schedule) Pop() any {
	n := len(*h) - 1
	v := (*h)[n]
	(*h)[n] = job{}
	*h = (*h)[:n]
	return v
}

func (s *Service) match(ctx context.Context, id ledger.EntryID, h *schedule, needContainer bool) {
	var facts decision.Facts
	err := s.store.Read(ctx, func(r port.Repos) (err error) {
		facts.Entry, err = r.Entries().Get(ctx, id)
		if err != nil {
			return err
		}
		facts.Container.ID = facts.Entry.Process.Container
		if needContainer {
			facts.Container, err = readContainer(ctx, r.Containers(), facts.Container.ID)
		}
		return err
	})
	if err != nil {
		<-s.slots
		if ctx.Err() == nil {
			s.log.Warn("cannot read entry for graph evaluation", "id", id, "err", err)
		}
		return
	}
	now := s.clock()
	batch := &matched{entry: id}
	for _, p := range s.programs {
		yes, err := p.enter.Eval(ctx, facts)
		if !yes && err == nil {
			continue
		}
		batch.remaining.Add(1)
		heap.Push(h, job{batch: batch, p: p, due: now.Add(p.Graph.Settle()), err: err})
	}
	if batch.remaining.Load() == 0 {
		<-s.slots
	}
}

func (s *Service) Run(ctx context.Context) error {
	if !s.running.CompareAndSwap(false, true) {
		return fmt.Errorf("evaluation service is already running")
	}
	defer s.running.Store(false)
	jobs := make(chan job)
	var workers sync.WaitGroup
	for range s.opts.Workers {
		workers.Go(func() {
			for j := range jobs {
				if err := s.walk(ctx, j); err != nil && ctx.Err() == nil {
					s.log.Error("could not record graph evaluation", "graph", j.p.Graph.Name(), "entry", j.batch.entry, "err", err)
				}
				if j.batch.remaining.Add(-1) == 0 {
					<-s.slots
				}
			}
		})
	}
	needContainer := slices.ContainsFunc(s.programs, func(p *program) bool { return containerVariable.MatchString(p.Graph.Enter()) })
	var pending schedule
	defer func() {
		close(jobs)
		workers.Wait()
		for _, j := range pending {
			if j.batch.remaining.Add(-1) == 0 {
				<-s.slots
			}
		}
		final, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		s.flush(final)
	}()
	tick := time.NewTicker(s.opts.Tick)
	defer tick.Stop()
	report := time.NewTicker(time.Second)
	defer report.Stop()
	for {
		var ready chan<- job
		var next job
		if len(pending) > 0 && !pending[0].due.After(s.clock()) {
			ready = jobs
			next = pending[0]
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case id := <-s.entries:
			s.match(ctx, id, &pending, needContainer)
		case ready <- next:
			heap.Pop(&pending)
		case <-tick.C:
		case <-report.C:
			s.flush(ctx)
		}
	}
}
func (s *Service) flush(ctx context.Context) {
	n := s.dropped.Swap(0)
	if n == 0 {
		return
	}
	err := s.store.Do(ctx, func(r port.Repos) error { return r.Evaluations().Dropped(ctx, budget.DateOf(s.clock()), int(n)) })
	if err != nil {
		s.dropped.Add(n)
		if !errors.Is(err, context.Canceled) {
			s.log.Error("could not record dropped evaluations", "count", n, "err", err)
		}
	}
}

// CEL variable identifiers have word boundaries. process.container_id alone needs no container lookup.
var containerVariable = regexp.MustCompile(`\bcontainer\b`)
