package egresskernel

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/cilium/ebpf"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

// Reconcile cleans only an initial observation whose installation never
// committed. Workers call this while reconciling their journal.
// Status leaves every pin untouched.
func (k *Kernel) Reconcile(ctx context.Context, t egress.Target) (s egress.Status, err error) {
	err = k.withRecord(ctx, t.Key, func(b *binding) error {
		var err error
		if b != nil && !b.Ready && sameBinding(b.Target, t) {
			s, err = verifiedRelease(b)
		} else {
			s, err = readStatus(b, t)
		}
		return err
	})
	return s, err
}

func verifiedRelease(b *binding) (egress.Status, error) {
	if err := release(b); err != nil {
		return egress.Status{}, err
	}
	remaining, err := load(b.Target.Key)
	if err != nil {
		return egress.Status{}, err
	}
	if remaining != nil {
		return egress.Status{}, errors.New("egress ownership record survived cleanup")
	}
	return egress.Status{Mode: "inactive"}, nil
}

// RecoverStatus is independent of the application database, daemon and
// workload authority. A complete owned binding returns to observation. An
// interrupted installation or a binding with no surviving hook is removed.
func (k *Kernel) RecoverStatus(ctx context.Context, key, generation string) (s egress.Status, err error) {
	err = k.withRecord(ctx, key, func(b *binding) error {
		if b == nil || b.Target.Generation != generation {
			return errors.New("no owned binding for this generation")
		}
		var err error
		if !b.Ready {
			s, err = verifiedRelease(b)
			return err
		}
		group, err := openGroup(b.Target)
		if errors.Is(err, errIdentity) {
			s, err = verifiedRelease(b)
			return err
		}
		if err != nil {
			return err
		}
		defer group.Close()
		families, err := coverage(b)
		if err != nil {
			return errors.Join(err, release(b))
		}
		if !families.attached {
			s, err = verifiedRelease(b)
			return err
		}
		if err = restoreMapPins(b); err == nil {
			err = mutate(b, egress.Command{Action: "restore"})
		}
		if err != nil {
			// If the decision can no longer be edited, release only proven
			// originals. A substituted foreign pin remains and returns an error.
			var cleanupErr error
			s, cleanupErr = verifiedRelease(b)
			if cleanupErr != nil {
				return errors.Join(err, cleanupErr)
			}
			return nil
		}
		s, err = inspect(b)
		if err != nil {
			return err
		}
		if s.Mode != "observe" || (!s.IPv4 && !s.IPv6) {
			s, err = verifiedRelease(b)
		}
		return err
	})
	return s, err
}

func (k *Kernel) Recover(ctx context.Context, key, generation string) error {
	_, err := k.RecoverStatus(ctx, key, generation)
	return err
}

// Missing pins may still have live maps referenced by a cgroup program.
// Keep the original link and program open until the map is pinned. An ID
// recorded on disk alone never authorizes adopting a kernel map.
func restoreMapPins(b *binding) error {
	var missing []int
	for i := range mapNames {
		m, err := checkedMap(b, i)
		if errors.Is(err, os.ErrNotExist) {
			missing = append(missing, i)
			continue
		}
		if err != nil {
			return err
		}
		m.Close()
	}
	if len(missing) == 0 {
		return nil
	}
	for i := range hooks {
		l, _, attached, err := checkedLink(b, i)
		if err != nil {
			return err
		}
		if l != nil {
			defer l.Close()
		}
		if !attached {
			continue
		}
		p, err := ebpf.NewProgramFromID(b.Programs[i])
		if err != nil {
			return err
		}
		defer p.Close()
		info, err := p.Info()
		if err != nil {
			return err
		}
		ids, ok := info.MapIDs()
		for _, j := range missing {
			if !ok || !slices.Contains(ids, b.Maps[j]) {
				return fmt.Errorf("program does not own %s: %w", mapNames[j], errPinOwnership)
			}
			m, err := ebpf.NewMapFromID(b.Maps[j])
			if err != nil {
				return err
			}
			err = m.Pin(filepath.Join(pinDir(b.Target.Key), mapNames[j]))
			m.Close()
			if err != nil {
				return err
			}
		}
		return nil
	}
	return errors.New("missing map pin has no verified attached owner")
}

// A new sealed observe may replace an interrupted or incomplete observation.
// Validate the candidate before releasing any remaining coverage. Existing
// enforcement must be explicitly restored by the operator first.
func repairObservation(b *binding, cmd egress.Command) (bool, error) {
	s, err := inspect(b)
	if err != nil {
		return false, err
	}
	if s.IPv4 && s.IPv6 {
		return false, nil
	}
	if s.Mode != "observe" && s.Mode != "inactive" {
		return false, errors.New("restore the protected workload before repairing its observation")
	}
	now, err := clockNow()
	if err != nil {
		return false, err
	}
	if _, err := candidate(cmd, now); err != nil {
		return false, err
	}
	_, err = verifiedRelease(b)
	return err == nil, err
}
