package egresscontrol

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func (s *Service) Change(ctx context.Context, c Change) (View, error) {
	if err := s.gate.Acquire(ctx); err != nil {
		return View{}, err
	}
	defer s.gate.Release()
	if !s.live() {
		return View{}, errs.NotConfigured("Live egress control is unavailable", "Recorded history is read-only.")
	}
	if c.Key == "" || c.Generation == "" || c.Revision == "" || len(c.OperationID) > 128 || strings.TrimSpace(c.OperationID) == "" {
		return View{}, errs.Invalid("Incomplete egress review", "Supply the workload, generation, revision and operation ID.")
	}
	target, err := s.targets.Resolve(ctx, c.Key)
	if err != nil {
		return View{}, err
	}
	if target.Key != c.Key || target.Generation != c.Generation {
		return View{}, stale()
	}
	seal, err := audit.NewSeal(audit.Operator(domainauth.OperatorName(ctx, s.operator)), s.now().UTC(), audit.Approved, c.Reason, "")
	if err != nil {
		return View{}, err
	}
	if c.Action == "save" {
		c.Rules, err = egress.Normalize(c.Rules)
		if err != nil {
			return View{}, err
		}
	} else if len(c.Rules) != 0 {
		return View{}, errs.Invalid("Unreviewed rules", "Save the allowlist before changing the workload mode.")
	}
	status, statusErr := s.kernel.Status(ctx, target)
	op := egress.Operation{ID: c.OperationID, Fingerprint: digest(c)}
	var prior bool
	err = s.store.Do(ctx, func(r port.Repos) error {
		repo := r.Egress()
		existing, err := repo.Operation(ctx, c.OperationID)
		if err == nil {
			if existing.Fingerprint != op.Fingerprint {
				return stale()
			}
			prior = true
			op = existing
			return nil
		}
		if !errors.Is(err, errs.ErrNotFound) {
			return err
		}
		if statusErr != nil {
			return errors.Join(unverified(), statusErr)
		}
		p, err := profile(ctx, repo, target)
		if err != nil {
			return err
		}
		if p.Watched() && p.Target.Enforceable && !target.Enforceable {
			return stale()
		}
		p = liveProfile(p, target)
		if p.Pending != "" || formRevision(p, status) != c.Revision {
			return stale()
		}
		if c.Action == "save" {
			p.Rules = c.Rules
		}
		op.Command, err = egress.Prepare(c.Action, p, status, s.now())
		if err != nil {
			return err
		}
		p.Epoch = c.OperationID
		op.Outcome = "pending"
		p.Pending = op.ID
		if c.Action == "save" {
			op.Outcome = "verified"
			p.Pending = ""
		}
		if err := repo.Save(ctx, p); err != nil {
			return err
		}
		if err := repo.SaveOperation(ctx, op); err != nil {
			return err
		}
		_, err = r.Audit().Append(ctx, audit.Sealed(seal, audit.ActEgressIntent, target.Key, detail(target, op)))
		return err
	})
	if err != nil {
		return View{}, err
	}
	if op.Outcome != "pending" && statusErr != nil {
		return View{}, errors.Join(unverified(), statusErr)
	}
	if op.Outcome == "unverified" {
		return View{}, unverified()
	}
	if op.Outcome == "pending" {
		if prior {
			status, err = s.kernel.Reconcile(ctx, target)
			if err != nil {
				return View{}, errors.Join(unverified(), err)
			}
		} else {
			current, err := s.targets.Resolve(ctx, c.Key)
			if err != nil || current != target {
				if err != nil {
					return View{}, err
				}
				return View{}, stale()
			}
			_, applyErr := s.kernel.Apply(ctx, current, op.Command)
			status, err = s.kernel.Status(ctx, current)
			if err != nil {
				return View{}, errors.Join(applyErr, unverified(), err)
			}
			if applyErr != nil && !op.Command.Effective(status) {
				settleErr := s.settle(ctx, target, op, status)
				return View{}, errors.Join(unverified(), applyErr, settleErr)
			}
		}
		if err := s.settle(ctx, target, op, status); err != nil {
			return View{}, err
		}
		if !op.Command.Effective(status) {
			return View{}, unverified()
		}
	}
	return s.view(ctx, target.Key, target.Generation, time.Time{}, time.Time{})
}

func stale() error {
	return errs.Conflict("The workload review has changed", "Reload this workload and review its current generation, revision and coverage.")
}
func unverified() error {
	return errs.Unavailable("The egress change could not be verified", "Inspect the workload and its current attachments before issuing a new operation.")
}
func detail(t egress.Target, o egress.Operation) string {
	return fmt.Sprintf("%s generation=%s revision=%s operation=%s", o.Command.Action, t.Generation, o.Command.Revision, o.ID)
}

// Settlement only reads back the pinned state. Restart or retry never replays a kernel command.
func (s *Service) settle(ctx context.Context, t egress.Target, op egress.Operation, status egress.Status) error {
	return s.store.Do(ctx, func(r port.Repos) error {
		repo := r.Egress()
		p, err := repo.Profile(ctx, t)
		if err != nil {
			return err
		}
		if p.Pending != op.ID {
			return stale()
		}
		now := s.now().UTC()
		p.Pending = ""
		op.Outcome = "unverified"
		if op.Command.Effective(status) {
			op.Outcome = "verified"
			if p.ObservedSince == nil && op.Command.Action == "observe" {
				p.ObservedSince = &now
			}
		}
		if err = repo.Save(ctx, p); err != nil {
			return err
		}
		if err = repo.SaveOperation(ctx, op); err != nil {
			return err
		}
		_, err = r.Audit().Append(ctx, audit.ByOmetsuke(now, audit.ActEgressResult, t.Key, detail(t, op), "Kernel readback: "+op.Outcome+"."))
		return err
	})
}
