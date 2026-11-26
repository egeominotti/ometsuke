package porttest

import (
	"context"
	"maps"
	"slices"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

type policyRepo repos

func cloneCopy(c policy.Copy) policy.Copy {
	c.Spec.Hooks = slices.Clone(c.Spec.Hooks)
	c.Spec.Actions = slices.Clone(c.Spec.Actions)
	c.Problems = slices.Clone(c.Problems)
	if c.Enforce != nil {
		seal := *c.Enforce
		c.Enforce = &seal
	}
	return c
}

func (r policyRepo) Put(ctx context.Context, c policy.Copy) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.readOnly {
		return errReadOnly
	}
	r.d.policies[c.Spec.Name] = cloneCopy(c)
	return nil
}
func (r policyRepo) Get(ctx context.Context, name string) (policy.Copy, error) {
	if err := ctx.Err(); err != nil {
		return policy.Copy{}, err
	}
	if c, ok := r.d.policies[name]; ok {
		return cloneCopy(c), nil
	}
	return policy.Copy{}, errs.ErrNotFound
}
func (r policyRepo) List(ctx context.Context) ([]policy.Copy, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := make([]policy.Copy, 0, len(r.d.policies))
	for _, name := range slices.Sorted(maps.Keys(r.d.policies)) {
		out = append(out, cloneCopy(r.d.policies[name]))
	}
	return out, nil
}
