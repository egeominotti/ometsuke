package policies

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

const profileSetting = "protection.profile.v1"
const profileTrigger = "A new live intervention withheld in watch mode on this exact policy load."

type ProtectionCandidate struct{ Name, Binding, Scope, Effect string }
type ProtectionView struct {
	Revision, State, PolicyName, Operator, Reason, Detail, Trigger string
	Candidates                                                     []ProtectionCandidate
}
type ProtectionChange struct{ Revision, Mode, PolicyName, ConfirmName, Reason, Binding string }

// Saved together with each state transition's audit record. Binding describes a
// single successful load in this process and agent session. A restart breaks it.
type profile struct {
	Revision, State, Name, Detail string
	Binding                       policy.LoadBinding
	Approval                      audit.Seal
	Baseline                      policy.Counters
}

func (s *Service) profile(ctx context.Context) (profile, error) {
	var p profile
	err := s.uow.Read(ctx, func(r port.Repos) error {
		raw, err := r.Settings().Get(ctx, profileSetting)
		if errors.Is(err, errs.ErrNotFound) {
			p = profile{Revision: "initial", State: "manual"}
			return nil
		}
		if err != nil {
			return err
		}
		return json.Unmarshal([]byte(raw), &p)
	})
	return p, err
}

func (s *Service) keepProfile(ctx context.Context, p *profile, rec audit.Record) error {
	p.Revision = rand.Text()
	rec.Detail = p.Revision
	if p.Binding.PolicyID != 0 {
		rec.Detail += " load " + loadFingerprint(p.Binding)
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return s.uow.Do(ctx, func(r port.Repos) error {
		if err := r.Settings().Put(ctx, profileSetting, string(raw)); err != nil {
			return err
		}
		_, err := r.Audit().Append(ctx, rec)
		return err
	})
}

func loadFingerprint(b policy.LoadBinding) string {
	raw, _ := json.Marshal(b)
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

// ProtectionState supplies only the operating state to the contextual assistant.
func (s *Service) ProtectionState(ctx context.Context) (string, error) {
	p, err := s.profile(ctx)
	return p.State, err
}

func (s *Service) Protection(ctx context.Context) (ProtectionView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.profile(ctx)
	if err != nil {
		return ProtectionView{}, err
	}
	return s.protectionView(ctx, p)
}

func (s *Service) protectionView(ctx context.Context, p profile) (ProtectionView, error) {
	v := ProtectionView{Revision: p.Revision, State: p.State, PolicyName: p.Name, Operator: p.Approval.By.Name, Reason: p.Approval.Reason, Detail: p.Detail, Trigger: profileTrigger, Candidates: []ProtectionCandidate{}}
	if p.State != "manual" {
		return v, nil
	}
	rows, err := s.List(ctx)
	if errors.Is(err, errs.ErrNotConfigured) || errors.Is(err, errs.ErrUnavailable) {
		return v, nil
	}
	if err != nil {
		return v, err
	}
	for _, row := range rows {
		if ok, _ := row.CanEnforce(); ok {
			v.Candidates = append(v.Candidates, ProtectionCandidate{Name: row.Name, Binding: loadFingerprint(row.Copy.Binding), Scope: "All selectors in the saved policy. Review its definition before arming.", Effect: policy.Describe(row.Copy.Spec)})
		}
	}
	slices.SortFunc(v.Candidates, func(a, b ProtectionCandidate) int { return strings.Compare(a.Name, b.Name) })
	return v, nil
}

func (s *Service) ChangeProtection(ctx context.Context, q ProtectionChange) (ProtectionView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.profile(ctx)
	if err != nil {
		return ProtectionView{}, err
	}
	if q.Revision != p.Revision {
		return ProtectionView{}, errs.Conflict("The response profile changed", "Reload the current profile before confirming.")
	}
	if !policy.ValidName(q.PolicyName) || q.PolicyName != q.ConfirmName {
		return ProtectionView{}, errs.Invalid("The policy name does not match", "Type the exact name of the selected policy.")
	}
	seal, err := s.seal(ctx, q.Reason)
	if err != nil {
		return ProtectionView{}, err
	}
	switch q.Mode {
	case "automatic":
		if p.State != "manual" {
			return ProtectionView{}, errs.Conflict("A response profile is already selected", "Disarm it before choosing another policy.")
		}
		row, err := s.Get(ctx, q.PolicyName)
		if err != nil {
			return ProtectionView{}, err
		}
		if ok, _ := row.CanEnforce(); !ok || q.Binding != loadFingerprint(row.Copy.Binding) {
			return ProtectionView{}, errs.Conflict("The selected load is no longer eligible", "Review the current policy and its attachment before arming.")
		}
		p = profile{State: "armed", Name: row.Name, Binding: row.Copy.Binding, Approval: seal, Baseline: row.Status.Counters, Detail: "Watching for new withheld interventions on the approved load."}
		if err := s.keepProfile(ctx, &p, audit.Sealed(seal, audit.ActProtectionArm, row.Name, "")); err != nil {
			return ProtectionView{}, err
		}
	case "manual":
		if p.State == "manual" || p.Name != q.PolicyName {
			return ProtectionView{}, errs.Conflict("This is not the selected response profile", "Reload the current profile.")
		}
		p = profile{State: "manual", Detail: "The response profile is disarmed. The policy mode is controlled in Policies."}
		if err := s.keepProfile(ctx, &p, audit.Sealed(seal, audit.ActProtectionDisarm, q.PolicyName, "")); err != nil {
			return ProtectionView{}, err
		}
	default:
		return ProtectionView{}, errs.Invalid("Unknown protection mode", "Choose manual or automatic.")
	}
	select {
	case s.profileWake <- struct{}{}:
	default:
	}
	return s.protectionView(ctx, p)
}
