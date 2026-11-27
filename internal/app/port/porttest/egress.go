package porttest

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type EgressTargets struct{ Targets []egress.Target }

func (f *EgressTargets) List(ctx context.Context) ([]egress.Target, error) {
	return slices.Clone(f.Targets), ctx.Err()
}
func (f *EgressTargets) Resolve(ctx context.Context, key string) (egress.Target, error) {
	if err := ctx.Err(); err != nil {
		return egress.Target{}, err
	}
	for _, t := range f.Targets {
		if t.Key == key {
			return t, nil
		}
	}
	return egress.Target{}, errs.ErrNotFound
}

type EgressKernel struct {
	mu       sync.Mutex
	Bindings map[string]egress.Status
	previous map[string]egress.Status
	Attempts map[string][]egress.Attempt
	Lost     map[string]uint64
	Now      func() time.Time
	Applied  int
	Err      error
}

func NewEgressKernel() *EgressKernel {
	return &EgressKernel{Bindings: map[string]egress.Status{}, previous: map[string]egress.Status{}, Attempts: map[string][]egress.Attempt{}, Lost: map[string]uint64{}, Now: time.Now}
}
func (k *EgressKernel) state(t egress.Target) egress.Status {
	id := bindingKey(t)
	s := k.Bindings[id]
	if s.Mode == "" {
		s.Mode = "inactive"
	}
	if s.Mode == "trial" && !k.Now().Before(*s.Deadline) {
		s = k.previous[id]
		k.Bindings[id] = s
	}
	return s
}
func (k *EgressKernel) Status(ctx context.Context, t egress.Target) (egress.Status, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return egress.Status{}, err
	}
	return k.state(t), k.Err
}
func (k *EgressKernel) Apply(ctx context.Context, t egress.Target, c egress.Command) (egress.Status, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return egress.Status{}, err
	}
	s := k.state(t)
	if k.Err != nil {
		return s, k.Err
	}
	id := bindingKey(t)
	switch c.Action {
	case "observe":
		if s.Mode != "inactive" && s.Mode != "observe" {
			return s, errs.ErrConflict
		}
		s = egress.Status{Mode: "observe", Revision: c.Revision, IPv4: true, IPv6: true}
	case "trial":
		if !t.Enforceable || !s.IPv4 || !s.IPv6 || len(c.Rules) == 0 || (s.Mode != "observe" && s.Mode != "enforced") {
			return s, errs.ErrConflict
		}
		k.previous[id] = s
		s.Mode = "trial"
		s.Revision = c.Revision
		s.Deadline = new(k.Now().Add(time.Minute))
	case "confirm":
		if !t.Enforceable || !s.IPv4 || !s.IPv6 || s.Mode != "trial" || c.Revision != s.Revision {
			return s, errs.ErrConflict
		}
		s.Mode = "enforced"
		s.Deadline = nil
	case "restore":
		if s.Mode == "inactive" {
			return s, errs.ErrConflict
		}
		s.Mode = "observe"
		s.Deadline = nil
	default:
		return s, errs.ErrInvalid
	}
	k.Applied++
	k.Bindings[id] = s
	return s, nil
}
func (k *EgressKernel) Drain(ctx context.Context, t egress.Target) ([]egress.Attempt, uint64, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	if k.Err != nil {
		return nil, 0, k.Err
	}
	id := bindingKey(t)
	a, l := k.Attempts[id], k.Lost[id]
	delete(k.Attempts, id)
	delete(k.Lost, id)
	return a, l, nil
}
func (k *EgressKernel) Record(t egress.Target, at []egress.Attempt, lost uint64) {
	k.mu.Lock()
	defer k.mu.Unlock()
	id := bindingKey(t)
	k.Attempts[id] = append(k.Attempts[id], at...)
	k.Lost[id] += lost
}

func (k *EgressKernel) Retire(ctx context.Context, t egress.Target) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if k.Err != nil {
		return k.Err
	}
	delete(k.Bindings, bindingKey(t))
	delete(k.previous, bindingKey(t))
	return nil
}

func (k *EgressKernel) Reconcile(ctx context.Context, t egress.Target) (egress.Status, error) {
	return k.Status(ctx, t)
}
