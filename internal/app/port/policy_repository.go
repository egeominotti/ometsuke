package port

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// PolicyRepository keeps exactly the text the operator checked, with the
// evidence and seal that belong to that revision. List orders by name.
type PolicyRepository interface {
	Put(context.Context, policy.Copy) error
	Get(context.Context, string) (policy.Copy, error)
	List(context.Context) ([]policy.Copy, error)
}
