package egresskernel

import (
	"context"
	"errors"
	"os"

	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

func (k *Kernel) verify(ctx context.Context, t egress.Target) error {
	if k.Verify == nil {
		return errors.New("workload identity verifier unavailable")
	}
	return k.Verify(ctx, t)
}

func (k *Kernel) Apply(ctx context.Context, t egress.Target, cmd egress.Command) (s egress.Status, err error) {
	if t.Key == "" || k.owner == "" {
		return s, errors.New("missing workload or owner")
	}
	err = locked(ctx, true, func() error {
		group, err := openGroup(t)
		if err != nil {
			return err
		}
		defer group.Close()
		b, err := k.owned(t.Key)
		if err != nil {
			return err
		}
		if err := k.verify(ctx, t); err != nil {
			return err
		}
		if b != nil && (!b.Ready || !sameBinding(b.Target, t) || b.Target.Enforceable && !t.Enforceable) {
			if err := release(b); err != nil {
				return err
			}
			if cmd.Action != "observe" {
				return errors.New("workload replaced; observe and review the new generation")
			}
			b = nil
		}
		if err := noOverlap(t); err != nil {
			return err
		}
		if b != nil && cmd.Action == "observe" {
			replace, err := repairObservation(b, cmd)
			if err != nil {
				return err
			}
			if replace {
				b = nil
			}
		}
		if b == nil {
			if cmd.Action != "observe" {
				return errors.New("establish observation before changing egress policy")
			}
			now, err := clockNow()
			if err != nil {
				return err
			}
			p, err := candidate(cmd, now)
			if err != nil {
				return err
			}
			b, err = install(k.owner, t, int(group.Fd()), p)
			if err != nil {
				return err
			}
		} else {
			if !b.Target.Enforceable && t.Enforceable {
				b.Target = t
				if err := store(*b); err != nil {
					return err
				}
			}
			if (cmd.Action == "trial" || cmd.Action == "confirm") && !t.Enforceable {
				return errors.New("exclusive enforcement attribution unavailable")
			}
			if err := mutate(b, cmd); err != nil {
				return err
			}
		}
		s, err = inspect(b)
		return err
	})
	return s, err
}

func mutate(b *binding, cmd egress.Command) error {
	m, err := checkedMap(b, 0)
	if err != nil {
		return err
	}
	defer m.Close()
	current, err := currentImage(b, m)
	if err != nil {
		return err
	}
	families, err := coverage(b)
	if err != nil {
		return err
	}
	if cmd.Action != "restore" && (!families.pinned[0] || !families.pinned[1]) {
		return errors.New("both owned connect hooks must be active")
	}
	now, err := clockNow()
	if err != nil {
		return err
	}
	next, err := current.change(cmd, now)
	if err != nil {
		return err
	}
	if cmd.Action == "confirm" {
		a, err := checkedMap(b, 3)
		if err != nil {
			return err
		}
		defer a.Close()
		return acknowledge(a, current[key{}].Deadline)
	}
	return next.publish(m)
}

func inspect(b *binding) (s egress.Status, err error) {
	if !b.Ready {
		return s, errors.New("interrupted egress attachment")
	}
	families, err := coverage(b)
	if err != nil {
		return s, err
	}
	if !families.attached {
		return egress.Status{Mode: "inactive"}, nil
	}
	m, err := checkedMap(b, 0)
	if err != nil {
		return s, err
	}
	defer m.Close()
	p, err := currentImage(b, m)
	if err != nil {
		return s, err
	}
	now, err := clockNow()
	if err != nil {
		return s, err
	}
	s, err = p.status(now)
	if err != nil {
		return s, err
	}
	s.IPv4, s.IPv6 = families.pinned[0], families.pinned[1]
	return s, err
}

// withRecord checks for an orphaned pin directory even if the registry was
// removed. Only complete absence is an inactive status.
func (k *Kernel) withRecord(ctx context.Context, key string, fn func(*binding) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := os.Stat(runDir); errors.Is(err, os.ErrNotExist) {
		if _, err := os.Stat(pinDir(key)); errors.Is(err, os.ErrNotExist) {
			return fn(nil)
		} else if err != nil {
			return err
		}
		return errors.New("pinned objects without an ownership registry")
	}
	return locked(ctx, false, func() error {
		b, err := k.owned(key)
		if err != nil {
			return err
		}
		return fn(b)
	})
}

func (k *Kernel) Status(ctx context.Context, t egress.Target) (s egress.Status, err error) {
	err = k.withRecord(ctx, t.Key, func(b *binding) error {
		var err error
		s, err = readStatus(b, t)
		return err
	})
	return s, err
}

func readStatus(b *binding, t egress.Target) (egress.Status, error) {
	if b == nil {
		return egress.Status{Mode: "inactive"}, nil
	}
	if !sameBinding(b.Target, t) || b.Target.Enforceable && !t.Enforceable {
		return egress.Status{}, errIdentity
	}
	group, err := openGroup(t)
	if err != nil {
		return egress.Status{}, err
	}
	defer group.Close()
	return inspect(b)
}

// Prepare runs as the first systemd unit condition. Discard the previous
// invocation's owned binding before the manager can launch any new process.
func (k *Kernel) Prepare(ctx context.Context, key string) error {
	return locked(ctx, true, func() error {
		b, err := k.owned(key)
		if err != nil {
			return err
		}
		if b == nil {
			return nil
		}
		if err := release(b); err != nil {
			return err
		}
		_, err = load(key)
		return err
	})
}
