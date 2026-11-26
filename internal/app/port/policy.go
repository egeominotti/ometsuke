package port

import (
	"context"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// PolicySchema reads an operator's text and prepares a validated copy for
// the agent in monitor mode. The original stays with the operator.
type PolicySchema interface {
	Parse(text string) (policy.Spec, []policy.Problem)
	InWatch(text string) (string, error)
}

// PolicyGateway exposes the policy calls of one Tetragon agent. Callers decide
// whether a change is permitted and prepare the text before sending it.
type PolicyGateway interface {
	Policies(context.Context) ([]policy.Status, error)
	AddPolicy(ctx context.Context, text string) error
	DeletePolicy(ctx context.Context, name string) error
	SetPolicyMode(ctx context.Context, name string, mode policy.Mode) error
}
