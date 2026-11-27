package cases

import (
	"context"
	"sync"
	"time"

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
func (s *Service) PrepareCase(ctx context.Context, r port.Repos, id int) (bool, error) {
	if s.explainer() == nil {
		return false, nil
	}
	err := r.Explanations().PutCase(ctx, id, stateWriting, casework.Explanation{})
	return err == nil, err
}

// CaseOpened wakes the workers without asking the store or the model.
func (s *Service) CaseOpened(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.o.Explainer == nil || id <= s.restoreAfter {
		return
	}
	// Concurrent transactions can notify out of order. Advance directly only
	// over the next ID; otherwise let recovery admit the committed rows in order.
	if id == s.restoreAfter+1 && s.admitCase(id) {
		s.restoreAfter = id
		return
	}
	s.restore = true
	s.signal()
}

// admitCase requires mu. False leaves this ID for the next recovery page.
func (s *Service) admitCase(id int) bool {
	if s.writing[id] != nil {
		return true
	}
	if len(s.writing) >= residentCases {
		return false
	}
	s.writing[id] = make(chan struct{})
	s.queue = append(s.queue, id)
	s.signal()
	return true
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
		s.restoreAfter = 0
		s.queue = nil
		for id, done := range s.writing {
			close(done)
			delete(s.writing, id)
		}
		s.recovered = make(chan struct{})
		s.mu.Unlock()
	}()
	if s.explainer() != nil {
		s.restoreCases(ctx)
	}
	close(recovered)
	var workers sync.WaitGroup
	for range 2 {
		workers.Go(func() { s.caseWorker(ctx) })
	}
	workers.Go(func() { s.insightWorker(ctx) })
	workers.Wait()
	return ctx.Err()
}

func (s *Service) restoreCases(ctx context.Context) {
	s.mu.Lock()
	after := s.restoreAfter
	s.mu.Unlock()
	var ids []int
	err := s.uow.Read(ctx, func(r port.Repos) (err error) {
		ids, err = r.Explanations().Writing(ctx, after, residentCases)
		return err
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	s.restoring = false
	if err == nil {
		s.retryDelay, s.retryAt = 0, time.Time{}
		if s.o.Explainer != nil {
			for _, id := range ids {
				if id <= s.restoreAfter {
					continue
				}
				if !s.admitCase(id) {
					s.restore = true
					break
				}
				s.restoreAfter = id
			}
			s.restore = s.restore || len(ids) == residentCases
		}
	} else if ctx.Err() == nil {
		if s.retryDelay == 0 {
			s.log.Warn("could not recover queued case explanations")
		}
		s.retryDelay = min(30*time.Second, max(time.Second, 2*s.retryDelay))
		s.retryAt = time.Now().Add(s.retryDelay)
		s.restore = true
	}
	if s.restore {
		s.signal()
	}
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
		var retry <-chan time.Time
		if s.restore && model != nil && !s.restoring {
			if delay := time.Until(s.retryAt); delay > 0 {
				retry = time.After(delay)
			} else {
				s.restore, s.restoring = false, true
				s.mu.Unlock()
				s.restoreCases(ctx)
				continue
			}
		}
		s.mu.Unlock()
		select {
		case <-ctx.Done():
			return 0, nil
		case <-s.wake:
		case <-retry:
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
