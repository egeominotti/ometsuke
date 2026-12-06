// Package egresscontrol coordinates human-reviewed workload egress changes.
package egresscontrol

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/coordination"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type Change struct {
	Key, Generation, Revision, OperationID, Action, Reason string
	Rules                                                  []egress.Rule
}

type View struct {
	DiscoveryIssue           string
	Actions                  []string
	Targets                  []egress.Target
	Target                   *egress.Target
	ReadOnly                 bool
	StoredOnly               bool
	Revision, PolicyRevision string
	Rules                    []egress.Rule
	Status                   egress.Status
	Coverage                 string
	ObservedSince            *time.Time
	Preview                  egress.Preview
	Destinations             []egress.Destination
}

type Service struct {
	targets  port.EgressTargets
	kernel   port.EgressKernel
	store    port.UnitOfWork
	operator string
	gate     coordination.Gate
	now      func() time.Time
	// A drain can succeed before its transaction fails. Retry that exact sample.
	undelivered map[string]sample
	heartbeat   map[string]time.Time
}

func New(targets port.EgressTargets, kernel port.EgressKernel, store port.UnitOfWork, operator string) *Service {
	return &Service{targets: targets, kernel: kernel, store: store, operator: operator, gate: coordination.NewGate(), now: time.Now, undelivered: make(map[string]sample), heartbeat: make(map[string]time.Time)}
}

func (s *Service) live() bool { return s.targets != nil && s.kernel != nil }

// GateSummary is a lightweight workload egress gate reading for Firewall Live without history summarization.
type GateSummary struct {
	Key       string
	Name      string
	Kind      string
	Mode      string
	RuleCount int
}

// GateSummaries reads inventory once and loads every target's profile inside one read transaction,
// querying the kernel only for targets with active/pending profiles.
func (s *Service) GateSummaries(ctx context.Context) ([]GateSummary, error) {
	v := View{ReadOnly: !s.live()}
	if err := s.inventory(ctx, &v); err != nil {
		return nil, err
	}
	if len(v.Targets) == 0 {
		return nil, nil
	}
	profiles := make([]egress.Profile, len(v.Targets))
	err := s.store.Read(ctx, func(r port.Repos) error {
		for i, t := range v.Targets {
			p, perr := profile(ctx, r.Egress(), t)
			if perr != nil {
				return perr
			}
			profiles[i] = p
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]GateSummary, 0, len(v.Targets))
	live := s.live()
	for i, t := range v.Targets {
		p := profiles[i]
		mode := "inactive"
		if live && t.Generation != "" && (p.Watched() || p.Pending != "") {
			if st, serr := s.kernel.Status(ctx, t); serr == nil && st.Mode != "" && st.Mode != "unknown" {
				mode = st.Mode
			}
		}
		out = append(out, GateSummary{
			Key:       t.Key,
			Name:      t.Name,
			Kind:      t.Kind,
			Mode:      mode,
			RuleCount: len(p.Rules),
		})
	}
	return out, nil
}

func (s *Service) View(ctx context.Context, key string, from, until time.Time) (View, error) {
	return s.ViewGeneration(ctx, key, "", from, until)
}

func (s *Service) ViewGeneration(ctx context.Context, key, generation string, from, until time.Time) (View, error) {
	return s.view(ctx, key, generation, from, until)
}

func (s *Service) view(ctx context.Context, key, generation string, from, until time.Time) (View, error) {
	if until.IsZero() {
		until = s.now().UTC()
	}
	if from.IsZero() {
		from = until.Add(-time.Hour)
	}
	if !from.Before(until) || until.Sub(from) > egress.MaxWindow {
		return View{}, errs.Invalid("Invalid observation window", "Choose a positive interval of at most 24 hours.")
	}
	v := View{ReadOnly: !s.live(), Status: egress.Status{Mode: "inactive"}, Coverage: "inactive", Preview: egress.Preview{From: from, Until: until, Insufficient: true, Gaps: true}}
	if key == "" {
		err := s.inventory(ctx, &v)
		return v, err
	}
	t, foundLive, err := s.selected(ctx, key, generation, &v)
	if err != nil {
		return View{}, err
	}
	v.Target = &t
	v.ReadOnly = !foundLive
	var p egress.Profile
	var history egress.History
	err = s.store.Read(ctx, func(r port.Repos) error {
		p, err = profile(ctx, r.Egress(), t)
		if err != nil {
			return err
		}
		history, err = r.Egress().History(ctx, t)
		return err
	})
	if err != nil {
		return View{}, err
	}
	needsRetirement := foundLive && p.Watched() && p.Target.Enforceable && !t.Enforceable
	if foundLive {
		p = liveProfile(p, t)
	}
	v.Coverage = "historical"
	if v.DiscoveryIssue != "" {
		v.Coverage = "unverified"
	}
	v.Status = egress.Status{Mode: "unknown"}
	if foundLive && (t.Generation == "" || needsRetirement) {
		v.ReadOnly = true
		v.Coverage = "unverified"
	}
	if foundLive && t.Generation != "" && !needsRetirement {
		status, err := s.kernel.Status(ctx, t)
		if err != nil {
			if ctx.Err() != nil {
				return View{}, ctx.Err()
			}
			v.Coverage = "unverified"
		} else {
			v.Status = status
			v.Coverage = egress.Coverage(status)
		}
	}
	if !v.ReadOnly && v.Coverage != "unverified" && p.Pending == "" {
		for _, action := range []string{"save", "observe", "trial", "confirm", "restore"} {
			if _, err := egress.Prepare(action, p, v.Status, s.now()); err == nil {
				v.Actions = append(v.Actions, action)
			}
		}
	}
	v.Rules = p.Rules
	v.PolicyRevision = egress.Revision(p.Rules)
	v.Revision = formRevision(p, v.Status)
	v.ObservedSince = p.ObservedSince
	v.Preview, v.Destinations = history.Summarize(p, from, until)
	if (v.Coverage != "complete" || until.Sub(history.LastPoll) > maxPollGap) && (history.LastPoll.IsZero() || until.After(history.LastPoll)) {
		v.Preview.Gaps = true
	}
	return v, nil
}

func profile(ctx context.Context, repo port.EgressRepository, t egress.Target) (egress.Profile, error) {
	p, err := repo.Profile(ctx, t)
	if err == nil {
		return p, nil
	}
	if !errors.Is(err, errs.ErrNotFound) {
		return p, err
	}
	p = egress.Profile{Target: t}
	p.Rules, err = repo.PriorDraft(ctx, t)
	return p, err
}

func liveProfile(p egress.Profile, t egress.Target) egress.Profile {
	p.Target = t
	if p.Archived {
		p.Archived = false
		p.ObservedSince = nil
	}
	return p
}

func digest(value any) string {
	buf, _ := json.Marshal(value)
	h := sha256.Sum256(buf)
	return hex.EncodeToString(h[:])
}
func formRevision(p egress.Profile, s egress.Status) string {
	if p.Epoch == "" && len(p.Rules) == 0 && s.Mode == "inactive" {
		return "initial"
	}
	return digest([]any{p.Target.Key, p.Target.Generation, p.Target.Enforceable, p.Epoch, egress.Revision(p.Rules), s.Mode, s.Revision, s.IPv4, s.IPv6})
}
