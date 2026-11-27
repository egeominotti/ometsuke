package egresscontrol

import (
	"context"
	"errors"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

const inventoryLimit = 256

func (s *Service) inventory(ctx context.Context, v *View) error {
	var discoveryErr error
	if s.live() {
		v.Targets, discoveryErr = s.targets.List(ctx)
		if discoveryErr != nil {
			v.DiscoveryIssue = "The running workload inventory is incomplete."
		}
	}
	var saved []egress.Target
	if err := s.store.Read(ctx, func(r port.Repos) error {
		var err error
		saved, err = r.Egress().Targets(ctx, inventoryLimit+1)
		return err
	}); err != nil {
		return err
	}
	v.StoredOnly = !s.live() || len(v.Targets) == 0 && len(saved) > 0
	seen := map[string]bool{}
	for _, t := range v.Targets {
		seen[t.Key] = true
	}
	for _, t := range saved {
		if !seen[t.Key] {
			v.Targets = append(v.Targets, t)
			seen[t.Key] = true
		}
	}
	if len(v.Targets) > inventoryLimit {
		if v.DiscoveryIssue != "" {
			v.DiscoveryIssue += " "
		}
		v.DiscoveryIssue += "The selector shows up to 256 workloads. Saved workload links remain available."
		v.Targets = v.Targets[:inventoryLimit]
	}
	if len(v.Targets) == 0 {
		return discoveryErr
	}
	return ctx.Err()
}

func (s *Service) selected(ctx context.Context, key, generation string, v *View) (egress.Target, bool, error) {
	var discoveryErr error
	if s.live() {
		var current egress.Target
		current, discoveryErr = s.targets.Resolve(ctx, key)
		if discoveryErr == nil {
			v.Targets = []egress.Target{current}
			if generation == "" || generation == current.Generation {
				return current, true, nil
			}
		} else if !errors.Is(discoveryErr, errs.ErrNotFound) {
			v.DiscoveryIssue = "The workload's current identity could not be verified."
		}
	}
	var saved egress.Profile
	err := s.store.Read(ctx, func(r port.Repos) error {
		var err error
		saved, err = r.Egress().Profile(ctx, egress.Target{Key: key, Generation: generation})
		return err
	})
	if errors.Is(err, errs.ErrNotFound) && discoveryErr != nil {
		return egress.Target{}, false, discoveryErr
	}
	if err != nil {
		return egress.Target{}, false, err
	}
	v.StoredOnly = true
	if len(v.Targets) == 0 {
		v.Targets = []egress.Target{saved.Target}
	}
	return saved.Target, false, nil
}
