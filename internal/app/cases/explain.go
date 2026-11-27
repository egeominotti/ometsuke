package cases

import (
	"context"
	"errors"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

const explanationWait = 8 * time.Second

// Explanation waits briefly for a queued or in-flight explanation. The case
// route and evidence stay available if the wait expires or the model fails.
func (s *Service) Explanation(ctx context.Context, id int) (string, casework.Explanation) {
	if s.explainer() == nil {
		return "", casework.Explanation{}
	}
	wait, cancel := context.WithTimeout(ctx, explanationWait)
	defer cancel()
	done, recovered := s.caseProgress(id)
	state, x := s.readExplanation(wait, id)
	if state != "" && state != stateWriting {
		return state, x
	}
	if done == nil && state == stateWriting {
		// Startup recovery may still be admitting this existing job. Reads
		// can wait for it but only the workers and case-open notifications
		// schedule provider calls.
		select {
		case <-wait.Done():
			return state, x
		case <-recovered:
			done, _ = s.caseProgress(id)
		}
	}
	if done == nil {
		// The worker may have finished between reading writing and joining it.
		if state == stateWriting {
			return s.readExplanation(wait, id)
		}
		return state, x
	}
	select {
	case <-wait.Done():
		return stateWriting, casework.Explanation{}
	case <-done:
		return s.readExplanation(wait, id)
	}
}

func (s *Service) readExplanation(ctx context.Context, id int) (string, casework.Explanation) {
	var state string
	var x casework.Explanation
	err := s.uow.Read(ctx, func(r port.Repos) (err error) {
		state, x, err = r.Explanations().Case(ctx, id)
		return err
	})
	if err != nil && !errors.Is(err, errs.ErrNotFound) && ctx.Err() == nil {
		s.log.Warn("could not read a case explanation", "case", id)
		return stateFailed, casework.Explanation{}
	}
	return state, x
}

func (s *Service) beginExplanation(ctx context.Context, id int) (bool, error) {
	var run bool
	err := s.uow.Do(ctx, func(r port.Repos) error {
		if _, err := r.Cases().Get(ctx, id); err != nil {
			return err
		}
		state, _, err := r.Explanations().Case(ctx, id)
		if errors.Is(err, errs.ErrNotFound) {
			run = true
			return r.Explanations().PutCase(ctx, id, stateWriting, casework.Explanation{})
		}
		run = state == stateWriting
		return err
	})
	return run, err
}

func (s *Service) explain(ctx context.Context, id int, model port.Explainer) {
	run, err := s.beginExplanation(ctx, id)
	if err != nil && ctx.Err() == nil {
		s.log.Warn("could not start a case explanation", "case", id)
	}
	if err != nil || !run {
		return
	}
	x, reason, err := s.generateExplanation(ctx, id, model)
	if ctx.Err() != nil {
		return // Keep writing so the next process can recover it.
	}
	state := stateReady
	if errors.Is(err, port.ErrDeclined) {
		state = stateDeclined
	} else if err != nil {
		state = stateFailed
		s.log.Warn("no usable case explanation", "case", id, "budget_exhausted", errors.Is(err, errs.ErrBudgetExhausted))
	}
	save := func(r port.Repos) error {
		if err := r.Explanations().PutCase(ctx, id, state, x); err != nil {
			return err
		}
		if state != stateReady || reason == "" {
			return nil
		}
		c, err := r.Cases().Get(ctx, id)
		if err != nil || c.State != casework.Waiting {
			return err
		}
		c.ReasonDraft = reason
		return r.Cases().Put(ctx, c)
	}
	if err := s.uow.Do(ctx, save); err != nil && ctx.Err() == nil {
		// The provider already returned. Retry just the local transaction once.
		select {
		case <-ctx.Done():
			return
		case <-time.After(100 * time.Millisecond):
		}
		if err := s.uow.Do(ctx, save); err != nil && ctx.Err() == nil {
			s.log.Warn("could not keep a case explanation", "case", id)
		}
	}
}

func (s *Service) generateExplanation(ctx context.Context, id int, model port.Explainer) (casework.Explanation, string, error) {
	b, err := s.brief(ctx, id)
	if err != nil {
		return casework.Explanation{}, "", err
	}
	return s.generate(ctx, b, model)
}

func (s *Service) generate(ctx context.Context, b caseBrief, model port.Explainer) (casework.Explanation, string, error) {
	name := model.Model()
	key := budget.CallKey{Protocol: model.Protocol(), Model: port.UsageModel(model, name), Operation: b.Operation}
	price := s.o.Prices.ModelForUsage(name, key.Model)
	settle, err := s.reserve(ctx, b.Brief, "", price)
	if err != nil {
		return casework.Explanation{}, "", err
	}
	call, cancel := context.WithTimeout(ctx, modelDeadline)
	defer cancel()
	call, done := s.o.Meter.StartCall(call, key, price)
	draft, usage, err := model.Explain(call, b.Brief)
	settle(usage)
	defer func() { done(usage, err) }()
	if err != nil {
		return casework.Explanation{}, "", err
	}
	x, err := s.validated(draft.Title, draft.Claims, b, key.Model)
	return x, modelText(draft.Reason, 300), err
}
