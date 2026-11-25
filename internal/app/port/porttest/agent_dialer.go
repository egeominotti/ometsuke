package porttest

import (
	"context"
	"sync"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// Dialer is the fake port.AgentDialer: every dial that does not fail opens
// a new connection to Agent, so closing an old one leaves the new one open.
// Dials are counted, and Fail makes the next ones fail.
type Dialer struct {
	Agent *Agent

	mu    sync.Mutex
	dials int
	fails int
	err   error
	last  *Conn
}

// Fail makes the next n dials fail with err.
func (d *Dialer) Fail(n int, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.fails, d.err = n, err
}

// Dials returns how many times Dial was called.
func (d *Dialer) Dials() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.dials
}

// Last returns the connection the last dial that did not fail opened, or
// nil.
func (d *Dialer) Last() *Conn {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.last
}

// Dial checks addr as the real dialer does, then fails or opens a
// connection.
func (d *Dialer) Dial(_ context.Context, addr string) (port.Agent, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.dials++
	if _, err := health.SocketPath(addr); err != nil {
		return nil, err
	}
	if d.fails > 0 {
		d.fails--
		return nil, d.err
	}
	if d.Agent == nil {
		return nil, errs.Unavailable("Tetragon did not answer", "the fake dialer has no agent")
	}
	d.last = d.Agent.Connect()
	return d.last, nil
}
