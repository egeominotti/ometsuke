package port

import "github.com/egeominotti/ometsuke/internal/domain/policy"

// PolicySchema reads an operator's text and prepares a validated copy for
// the agent in monitor mode. The original stays with the operator.
type PolicySchema interface {
	Parse(text string) (policy.Spec, []policy.Problem)
	InWatch(text string) (string, error)
}
