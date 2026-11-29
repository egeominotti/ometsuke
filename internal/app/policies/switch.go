package policies

import (
	"context"
	"errors"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func (s *Service) Enforce(ctx context.Context, name, reason, confirm string) error {
	return s.switchMode(ctx, name, reason, confirm, policy.Enforce, nil)
}

func (s *Service) Watch(ctx context.Context, name, reason, confirm string) error {
	return s.switchMode(ctx, name, reason, confirm, policy.Watch, nil)
}

func (s *Service) switchMode(ctx context.Context, name, reason, confirm string, to policy.Mode, revision *string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var review profile
	var err error
	if revision != nil {
		review, err = s.pendingReview(ctx, name, *revision)
		if err != nil {
			return err
		}
	}
	a, err := s.live()
	if err != nil {
		if revision != nil {
			return s.checkReviewLoad(ctx, &review, policy.Policy{}, err)
		}
		return err
	}
	p, err := s.get(ctx, a, name)
	if revision != nil {
		if proofErr := s.checkReviewLoad(ctx, &review, p, err); proofErr != nil {
			return proofErr
		}
	}
	if err != nil {
		return err
	}
	seal, err := s.seal(ctx, reason)
	if err != nil {
		return err
	}
	change, err := policy.NewModeChange(p, to, seal, confirm)
	if err != nil {
		return err
	}
	previous := *p.Copy
	next := previous
	next.Enforce = nil
	next.ResetAt = time.Time{}
	next.ResetSealAt = time.Time{}
	action, act := audit.ActPolicyWatch, audit.RefusedWatch
	if change.To() == policy.Enforce {
		approved := change.Seal()
		next.Enforce = &approved
		action, act = audit.ActPolicyEnforce, audit.RefusedEnforce
	}
	if err := s.keep(ctx, next, audit.Sealed(change.Seal(), action, name, "")); err != nil {
		return err
	}
	status, err := s.confirmTarget(ctx, a, previous, p.Status.Mode)
	if revision != nil {
		p.Status = status
		err = s.checkReviewLoad(ctx, &review, p, err)
	}
	if err == nil {
		err = a.SetPolicyMode(ctx, change.Name(), change.To())
	}
	read, cancel := finishing(ctx)
	defer cancel()
	status, readErr := s.confirmTarget(read, a, previous, "")
	if err == nil && readErr == nil && status.Mode == to {
		if revision != nil {
			return s.finishReview(read, review)
		}
		return nil
	}
	if err == nil {
		err = readErr
		if err == nil {
			err = errs.Unavailable("Tetragon did not confirm the policy mode", "It reports "+string(status.Mode)+".")
		}
	}
	if status == nil || status.Mode != policy.Enforce {
		previous.Enforce = nil
	} else if to == policy.Enforce {
		previous.Enforce = next.Enforce
		previous.ResetAt = time.Time{}
		previous.ResetSealAt = time.Time{}
	}
	refusal := s.refusal(name, act, err)
	if errors.Is(err, errs.ErrConflict) {
		return errors.Join(err, s.keep(read, previous, refusal))
	}
	return errors.Join(errs.Unavailable("Tetragon refused the switch", refusal.Reason), s.keep(read, previous, refusal))
}
