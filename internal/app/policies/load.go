package policies

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func (s *Service) Load(ctx context.Context, text, reason string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.live()
	if err != nil {
		return "", err
	}
	if err := s.check(a); err != nil {
		return "", err
	}
	spec, problems := s.Validate(text)
	if len(problems) != 0 {
		return "", policyProblems(problems)
	}
	seal, err := s.seal(ctx, reason)
	if err != nil {
		return "", err
	}
	load, err := policy.NewLoad(spec, problems, seal)
	if err != nil {
		return "", err
	}
	prepared, err := s.schema.InWatch(load.Spec.Text)
	if err != nil {
		return "", errs.Invalid("The policy could not be prepared", err.Error())
	}
	rows, err := s.statuses(ctx, a)
	if err != nil {
		return "", err
	}
	if statusForName(rows, spec.Name) != nil {
		return "", errs.Conflict("A policy already uses this name", "A different text may be loaded under this name.")
	}
	c := newCopy(load.Spec, nil, seal.At)
	if previous, err := s.copy(ctx, spec.Name); err != nil {
		return "", err
	} else if previous != nil && previous.Hash == c.Hash {
		c.AddedAt = previous.AddedAt
	}
	if err := s.keep(ctx, c, audit.Sealed(load.Seal, audit.ActPolicyLoad, spec.Name, "")); err != nil {
		return "", err
	}
	result, reset, err := s.add(ctx, a, c, prepared)
	done, cancel := finishing(ctx)
	defer cancel()
	if err != nil {
		return "", errors.Join(err, s.keep(done, c, s.refusal(spec.Name, audit.RefusedLoad, err)))
	}
	if err := s.keep(done, result, reset...); err != nil {
		return "", err
	}
	return spec.Name, nil
}

func policyProblems(problems []policy.Problem) error {
	lines := make([]string, 0, len(problems))
	for _, p := range problems {
		line := p.Message
		if p.Path != "" {
			line = p.Path + ": " + line
		}
		lines = append(lines, line)
	}
	return errs.Invalid("The policy has a problem", strings.Join(lines, "\n"))
}

// add reads back the managed instance. Only this successful add can bind
// the kept text to the kernel policy observed on this session.
func (s *Service) add(ctx context.Context, a session, c policy.Copy, prepared string) (policy.Copy, []audit.Record, error) {
	if err := s.check(a); err != nil {
		return c, nil, err
	}
	if err := a.AddPolicy(ctx, prepared); err != nil {
		return c, nil, err
	}
	read, cancel := finishing(ctx)
	defer cancel()
	status, err := s.managedStatus(read, a, c.Spec.Name)
	if err != nil {
		return c, nil, err
	}
	c.Binding = policy.LoadBinding{Socket: a.socket, Session: a.id, Domain: status.Domain, Namespace: status.Namespace, PolicyID: status.ID, Hash: c.Hash}
	var records []audit.Record
	if status.Mode == policy.Enforce {
		if _, err := s.confirmTarget(read, a, c, policy.Enforce); err != nil {
			return c, nil, err
		}
		if err := a.SetPolicyMode(read, c.Spec.Name, policy.Watch); err != nil {
			return c, nil, err
		}
		status, err = s.confirmTarget(read, a, c, policy.Watch)
		if err != nil {
			return c, nil, err
		}
		records = append(records, audit.ByOmetsuke(s.clock(), audit.ActPolicyReset, c.Spec.Name, audit.ResetOnLoad, "It came up enforcing; Ometsuke returned it to watching"))
	}
	if status.Mode != policy.Watch && status.Mode != policy.WatchOnly || status.Error != "" ||
		(status.State != policy.Enabled && status.State != policy.PartlyEnabled) {
		return c, nil, errs.Unavailable("Tetragon did not confirm a watch-mode load", status.Error)
	}
	c.LoadedAt = s.clock()
	return c, records, nil
}

func (s *Service) managedStatus(ctx context.Context, a session, name string) (*policy.Status, error) {
	if err := s.check(a); err != nil {
		return nil, err
	}
	rows, err := s.statuses(ctx, a)
	if err != nil {
		return nil, err
	}
	var found *policy.Status
	for i := range rows {
		p := &rows[i]
		if p.Name == name {
			if found != nil || p.Domain != grpcDomain || p.Namespace != "" || p.ID == 0 {
				return nil, unconfirmed()
			}
			found = p
		}
	}
	if found == nil {
		return nil, unconfirmed()
	}
	return found, nil
}

func unconfirmed() error {
	return errs.Unavailable("Tetragon did not confirm the policy's identity", "Read the policy again.")
}

func (s *Service) confirmTarget(ctx context.Context, a session, c policy.Copy, mode policy.Mode) (*policy.Status, error) {
	status, err := s.managedStatus(ctx, a, c.Spec.Name)
	if err != nil {
		return nil, err
	}
	if !observed(c.Spec.Name, &c, status, a.id, false).SameLoad() {
		return nil, unconfirmed()
	}
	if mode != "" && status.Mode != mode {
		return status, errs.Unavailable("Tetragon did not confirm the policy mode", "It reports "+string(status.Mode)+".")
	}
	return status, nil
}

func (s *Service) refusal(name, act string, failure error) audit.Record {
	_, detail, ok := errs.Words(failure)
	if !ok || detail == "" {
		detail = failure.Error()
	}
	chars := 0
	for pos := range detail {
		if chars == 200 {
			detail = detail[:pos]
			break
		}
		chars++
	}
	return audit.ByOmetsuke(s.clock(), audit.ActPolicyRefused, name, act, detail)
}

// Complete readback and audit compensation even when the HTTP caller leaves.
func finishing(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
}
