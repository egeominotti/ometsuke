package port

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

// EgressTargets resolves each mutation against the runtime's current identity.
type EgressTargets interface {
	List(context.Context) ([]egress.Target, error)
	Resolve(context.Context, string) (egress.Target, error)
}

// EgressKernel owns only links and maps attached to the verified instance.
// Missing attachments report inactive. Unverifiable ownership returns an error.
type EgressKernel interface {
	// Retire releases only the verified vanished generation. A surviving or unverifiable target is never detached.
	Retire(context.Context, egress.Target) error
	// Reconcile inspects and cleans an interrupted owned kernel stage for a durable intent.
	Reconcile(context.Context, egress.Target) (egress.Status, error)
	Apply(context.Context, egress.Target, egress.Command) (egress.Status, error)
	Status(context.Context, egress.Target) (egress.Status, error)
	Drain(context.Context, egress.Target) ([]egress.Attempt, uint64, error)
}

// EgressRepository keeps independently recoverable identities, bounded evidence and immutable operation identifiers.
type EgressRepository interface {
	Watched(context.Context) ([]egress.Target, error)
	Targets(context.Context, int) ([]egress.Target, error)
	// PriorDraft returns only the last saved rules for this key or a replaced Docker container of this name.
	PriorDraft(context.Context, egress.Target) ([]egress.Rule, error)
	// An empty generation selects the most recently created binding for this exact key.
	Profile(context.Context, egress.Target) (egress.Profile, error)
	Save(context.Context, egress.Profile) error
	History(context.Context, egress.Target) (egress.History, error)
	SaveHistory(context.Context, egress.Target, egress.History) error
	Operation(context.Context, string) (egress.Operation, error)
	SaveOperation(context.Context, egress.Operation) error
}
