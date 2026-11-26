package cases

import (
	"context"
	"sync"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

const (
	stateWriting  = "writing"
	stateReady    = "ready"
	stateDeclined = "declined"
	stateFailed   = "failed"
	residentCases = 128
)

// PrepareCase marks a case in the same transaction that creates it. If the
// process ends before CaseOpened runs, recovery still finds the job.
func (s *Service) PrepareCase(ctx context.Context, r port.Repos, id int) error {
	if s.explainer() == nil {
		return nil
	}
	return r.Explanations().PutCase(ctx, id, stateWriting, casework.Explanation{})
}

// CaseOpened wakes the workers without asking the store or the model.
func (s *Service) CaseOpened(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.o.Explainer == nil || id <= 0 {
		return
	}
	if s.writing[id] == nil {
		if len(s.writing) >= residentCases {
			// The case-open transaction has already recorded writing. Scan the
			// durable queue again once this resident batch has room.
			s.restore = true
			s.signal()
			return
		}
		s.writing[id] = make(chan struct{})
		s.queue = append(s.queue, id)
		s.signal()
	}
}

func (s *Service) signal() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// Run recovers interrupted explanations, runs at most two case jobs and
// one entry job, and joins them before returning on shutdown.
func (s *Service) Run(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return errs.Conflict("Explanation workers are already running", "")
	}
	s.running = true
	recovered := s.recovered
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.running = false
		s.recovered = make(chan struct{})
		s.mu.Unlock()
	}()
	var err error
	if s.explainer() != nil {
		err = s.restoreCases(ctx)
	}
	close(recovered)
	if err != nil {
		return err
	}
	var workers sync.WaitGroup
	for range 2 {
		workers.Go(func() { s.caseWorker(ctx) })
	}
	workers.Go(func() { s.insightWorker(ctx) })
	workers.Wait()
	return ctx.Err()
}

func (s *Service) restoreCases(ctx context.Context) error {
	return s.uow.Read(ctx, func(r port.Repos) error {
		ids, err := r.Explanations().Writing(ctx)
		if err != nil {
			return err
		}
		for _, id := range ids {
			s.CaseOpened(id)
		}
		return nil
	})
}

func (s *Service) nextCase(ctx context.Context) (int, port.Explainer) {
	for ctx.Err() == nil {
		s.mu.Lock()
		model := s.o.Explainer
		if model != nil && len(s.queue) > 0 {
			id := s.queue[0]
			s.queue = s.queue[1:]
			if len(s.queue) > 0 {
				s.signal()
			}
			s.mu.Unlock()
			return id, model
		}
		restore := s.restore
		s.restore = false
		s.mu.Unlock()
		if restore {
			if err := s.restoreCases(ctx); err != nil && ctx.Err() == nil {
				s.log.Warn("could not recover queued case explanations")
			}
			continue
		}
		select {
		case <-ctx.Done():
			return 0, nil
		case <-s.wake:
		}
	}
	return 0, nil
}

func (s *Service) caseWorker(ctx context.Context) {
	for {
		id, model := s.nextCase(ctx)
		if id == 0 {
			return
		}
		s.explain(ctx, id, model)
		s.mu.Lock()
		close(s.writing[id])
		delete(s.writing, id)
		s.mu.Unlock()
	}
}

func (s *Service) caseProgress(id int) (done, recovered <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writing[id], s.recovered
}
