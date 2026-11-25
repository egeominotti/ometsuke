package porttest

import (
	"context"
	"sync"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// LossMeter is a port.LossMeter a test sets by hand: Loss answers what Set
// gave, with every metered stage it left out read as zero, or the error
// Fail gave. Reads counts the calls to Loss. It is safe for concurrent use.
type LossMeter struct {
	mu    sync.Mutex
	loss  health.Loss
	err   error
	reads int
}

var _ port.LossMeter = (*LossMeter)(nil)

// NewLossMeter returns a meter whose every reading is zero.
func NewLossMeter() *LossMeter { return &LossMeter{} }

// Set makes Loss answer l from now on, and lets it succeed.
func (m *LossMeter) Set(l health.Loss) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loss, m.err = l, nil
}

// Fail makes Loss fail with err from now on; nil lets it succeed again.
func (m *LossMeter) Fail(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.err = err
}

// Reads returns how many times Loss was called.
func (m *LossMeter) Reads() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.reads
}

// Loss answers what Set gave, in the order of health.MeteredStages.
func (m *LossMeter) Loss(ctx context.Context) (health.Loss, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reads++
	if err := ctx.Err(); err != nil {
		return health.Loss{}, errs.Unavailable("Tetragon's metrics did not answer", "the read was cancelled")
	}
	if m.err != nil {
		return health.Loss{}, m.err
	}
	return CompleteLoss(m.loss), nil
}

// CompleteLoss returns l with one reading per metered stage, in order; a
// stage l leaves out reads zero.
func CompleteLoss(l health.Loss) health.Loss {
	out := health.Loss{Cache: l.Cache}
	for _, st := range health.MeteredStages() {
		r, _ := l.Reading(st)
		r.Stage = st
		out.Readings = append(out.Readings, r)
	}
	return out
}

// HostProbe is a port.HostProbe that answers Is.
type HostProbe struct{ Is health.Host }

var _ port.HostProbe = HostProbe{}

// Host answers p.Is.
func (p HostProbe) Host(context.Context) health.Host { return p.Is }
