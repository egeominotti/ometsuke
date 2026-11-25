package agent

import (
	"context"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// State returns where the connection stands, with the event filter.
func (s *Supervisor) State() health.Connection {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn
}

// Agent returns the live connection while the state is connected. Without
// an agent (none) or while replaying it is an errs.NotConfigured in the words
// of contract section 2; while connecting or reconnecting it is an
// errs.Unavailable that says why.
func (s *Supervisor) Agent() (port.Agent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch s.conn.State {
	case health.ConnConnected:
		if s.live != nil {
			return s.live, nil
		}
	case health.ConnReplay:
		return nil, errs.NotConfigured(ReplayingTitle, ReplayingDetail)
	case health.ConnNone:
		return nil, errs.NotConfigured(NotConnectedTitle, NotConnectedDetail)
	}
	if s.conn.Problem != "" {
		return nil, errs.Unavailable(unavailableTitle, s.conn.Problem)
	}
	return nil, errs.Unavailable(unavailableTitle, "Ometsuke is connecting to "+s.conn.Socket)
}

// enter sets the state to st for socket, with problem, from now, or from
// when it entered it, while the state and the socket stay the same. Once
// Connect has handed a connection, what Run was doing is moot: the state
// is Connect's until Run takes it.
func (s *Supervisor) enter(st health.ConnState, socket, problem string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending != nil {
		return
	}
	since := s.conn.Since
	if s.conn.State != st || s.conn.Socket != socket {
		since = time.Time{}
		if st != health.ConnNone {
			since = s.clock()
		}
	}
	s.conn = health.Connection{State: st, Socket: socket, Since: since, Problem: problem, Filter: s.o.Filter}
}

// connected records a as the live connection to socket since since.
func (s *Supervisor) connected(a port.Agent, socket string, since time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.live = a
	s.conn = health.Connection{State: health.ConnConnected, Socket: socket, Since: since, Filter: s.o.Filter}
}

// disconnected forgets a as the live connection.
func (s *Supervisor) disconnected(a port.Agent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.live == a {
		s.live = nil
	}
}

// offer is a connection Connect opened for Run to take.
type offer struct {
	agent  port.Agent
	socket string
}

// hand gives Run the connection Connect opened, replacing one it has not
// taken yet, and wakes Run from its pause or its stream. Once Run has
// stopped nobody would take it, so it is closed and refused.
func (s *Supervisor) hand(a port.Agent, socket string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		_ = a.Close()
		return errs.Unavailable(unavailableTitle, stopping)
	}
	if s.pending != nil {
		_ = s.pending.agent.Close()
	}
	s.pending = &offer{agent: a, socket: socket}
	s.conn = health.Connection{State: health.ConnConnecting, Socket: socket, Since: s.clock(), Filter: s.o.Filter}
	if s.wake != nil {
		s.wake()
	}
	return nil
}

// take returns the connection Connect handed, if any.
func (s *Supervisor) take() *offer {
	s.mu.Lock()
	defer s.mu.Unlock()
	o := s.pending
	s.pending = nil
	return o
}

// wakeable returns a context of ctx that ends when Connect hands a
// connection; it has ended already when one is waiting.
func (s *Supervisor) wakeable(ctx context.Context) (context.Context, context.CancelFunc) {
	wctx, cancel := context.WithCancel(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.wake = cancel
	if s.pending != nil {
		cancel()
	}
	return wctx, cancel
}

// stop marks Run as stopped and closes a connection nobody will take.
func (s *Supervisor) stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = true
	s.wake = nil
	if s.pending != nil {
		_ = s.pending.agent.Close()
		s.pending = nil
	}
}
