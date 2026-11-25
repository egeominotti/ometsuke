package port

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// LossMeter reads Tetragon's own counters of what it received and lost on
// the way to its listeners. Loss returns one reading per metered stage, in
// the order of health.MeteredStages, even when Tetragon reports nothing of
// a stage, which then reads zero. A meter that cannot be read, or answers
// something it cannot parse, is an error, and nothing is returned.
type LossMeter interface {
	Loss(ctx context.Context) (health.Loss, error)
}

// HostProbe reads the kernel Ometsuke runs on. It never fails: what it
// cannot read is health.Host{Known: false}.
type HostProbe interface {
	Host(ctx context.Context) health.Host
}
