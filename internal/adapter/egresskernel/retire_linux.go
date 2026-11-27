package egresskernel

import (
	"context"
	"errors"

	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Retire requires independent evidence that the original runtime identity has
// disappeared. A stale poll can never detach a subsequently created binding.
func (k *Kernel) Retire(ctx context.Context, t egress.Target) error {
	return k.withRecord(ctx, t.Key, func(b *binding) error {
		if b == nil || !sameBinding(b.Target, t) {
			return nil
		}
		if k.Resolve == nil {
			return errors.New("workload identity resolver unavailable")
		}
		current, err := k.Resolve(ctx, t.Key)
		switch {
		case errors.Is(err, errs.ErrNotFound):
			return release(b)
		case err != nil:
			return err
		case current.Key != t.Key || current.Generation == "":
			return errors.New("could not establish a replacement identity")
		case sameBinding(current, t) && !(b.Target.Enforceable && !current.Enforceable):
			return errors.New("workload identity is still active")
		}
		return release(b)
	})
}
