package policies

import (
	"context"
	"errors"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func expiredReview() error {
	return errs.Conflict("The protection review is no longer current", "Return to Protection to inspect the active profile.")
}

// The caller holds the service lock, shared with policy loads and mode changes.
func (s *Service) pendingReview(ctx context.Context, name, revision string) (profile, error) {
	p, err := s.profile(ctx)
	if err != nil {
		return p, err
	}
	if p.State != "review" || p.Name != name || p.Revision != revision {
		return p, expiredReview()
	}
	return p, nil
}

func (p profile) matchesReviewLoad(row policy.Policy) bool {
	if ok, _ := row.CanEnforce(); !ok || row.Copy.Binding != p.Binding {
		return false
	}
	_, reset := withheldDelta(p.Baseline, row.Status.Counters)
	return !reset
}

func (s *Service) checkReviewLoad(ctx context.Context, p *profile, row policy.Policy, lookupErr error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if lookupErr == nil && p.matchesReviewLoad(row) {
		return nil
	}
	return errors.Join(expiredReview(), s.pauseProtection(ctx, p, "The original load or its recorded evidence is no longer available."))
}

func (s *Service) ReviewPreview(ctx context.Context, name, revision string) (EnforceView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.pendingReview(ctx, name, revision)
	if err != nil {
		return EnforceView{}, err
	}
	row, evidence, err := s.details(ctx, name)
	if ctx.Err() != nil {
		return EnforceView{}, ctx.Err()
	}
	if err != nil || !p.matchesReviewLoad(row) {
		return EnforceView{}, expiredReview()
	}
	return enforcePreview(row, evidence, s.clock(), domainauth.OperatorName(ctx, s.o.Operator)), nil
}

// EnforceReview is called only by the operator-confirmed HTTP mutation.
func (s *Service) EnforceReview(ctx context.Context, name, reason, confirm, revision string) error {
	return s.switchMode(ctx, name, reason, confirm, policy.Enforce, &revision)
}

func (s *Service) finishReview(ctx context.Context, p profile) error {
	closed := profile{State: "manual", Detail: "The review was closed after the operator's approved policy change was confirmed."}
	return s.keepProfile(ctx, &closed, audit.ByOmetsuke(s.clock(), audit.ActProtectionResolved, p.Name, "", "Tetragon confirmed the operator's separately sealed change for the reviewed policy load."))
}
