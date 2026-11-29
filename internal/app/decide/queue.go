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

const matchBatchSize = 64

type loadedFact struct {
	id    ledger.EntryID
	facts decision.Facts
	err   error
}

func (s *Service) matchBatch(ctx context.Context, ids []ledger.EntryID, h *schedule, needContainer bool) {
	loaded := make([]loadedFact, len(ids))
	err := s.store.Read(ctx, func(r port.Repos) error {
		var containers map[ledger.ContainerID]ledger.Container
		if needContainer && len(ids) > 1 {
			containers = make(map[ledger.ContainerID]ledger.Container)
		}
		entries := r.Entries()
		contRepo := r.Containers()
		for i, id := range ids {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			loaded[i].id = id
			e, err := entries.Get(ctx, id)
			if err != nil {
				loaded[i].err = err
				continue
			}
			f := decision.Facts{Entry: e}
			cid := e.Process.Container
			f.Container.ID = cid
			if needContainer {
				if containers != nil {
					if c, ok := containers[cid]; ok {
						f.Container = c
					} else if c, err := readContainer(ctx, contRepo, cid); err != nil {
						loaded[i].err = err
						continue
					} else {
						containers[cid] = c
						f.Container = c
					}
				} else if c, err := readContainer(ctx, contRepo, cid); err != nil {
					loaded[i].err = err
					continue
				} else {
					f.Container = c
				}
			}
			loaded[i].facts = f
		}
		return nil
	})
	if err != nil {
		for _, id := range ids {
			<-s.slots
			if ctx.Err() == nil {
				s.log.Warn("cannot read entry for graph evaluation", "id", id, "err", err)
			}
		}
		return
	}
	now := s.clock()
	for i := range loaded {
		item := &loaded[i]
		if item.err != nil {
			<-s.slots
			if ctx.Err() == nil {
				s.log.Warn("cannot read entry for graph evaluation", "id", item.id, "err", item.err)
			}
			continue
		}
		batch := &matched{entry: item.id}
		for _, p := range s.loadedPrograms() {
			yes, err := p.enter.Eval(ctx, item.facts)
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
	needContainer := slices.ContainsFunc(s.loadedPrograms(), func(p *program) bool { return p.enter.Inputs().Container })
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
	batch := make([]ledger.EntryID, 0, matchBatchSize)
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
			batch = append(batch[:0], id)
		drain:
			for len(batch) < matchBatchSize {
				select {
				case more := <-s.entries:
					batch = append(batch, more)
				default:
					break drain
				}
			}
			s.matchBatch(ctx, batch, &pending, needContainer)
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
