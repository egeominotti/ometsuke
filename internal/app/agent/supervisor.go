// Package agent keeps Ometsuke connected to the Tetragon agent: it dials the
// socket, runs ingest on the connection, and when the stream breaks or the
// agent restarts it dials again with a backoff, so that a broken stream never
// stops the process. Connect, from the first run screen, gives it a socket
// and keeps it for the next start.
package agent

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// SocketSetting is the settings key under which Connect keeps the socket.
const SocketSetting = "tetragon.socket"

const (
	// firstPause is the pause after the first failure; each failure in a row
	// doubles it, up to maxPause.
	firstPause = time.Second
	maxPause   = 30 * time.Second
	// steady is how long a connection must last for the next failure to
	// count as the first again.
	steady = time.Minute
)

// Runner ingests a's events until they end, they fail, or ctx ends.
type Runner func(ctx context.Context, a port.Agent) error

// Options configure a Supervisor.
type Options struct {
	// Socket is the socket -tetragon gave; "" means the one Connect saved,
	// or none. While it is set, Connect is refused.
	Socket string
	// Replaying is true when -replay was given: there is no agent, and
	// Connect is refused.
	Replaying bool
	// Filter is the event filter Tetragon applies, as State reports it.
	Filter string
	// OnConnect runs on each new connection before its stream opens.
	OnConnect func(ctx context.Context, a port.Agent)
	// Sleep pauses for d or until ctx ends; nil means a timer.
	Sleep func(ctx context.Context, d time.Duration) error
}

// Supervisor owns the connection to the agent. It is safe for concurrent use.
type Supervisor struct {
	dialer port.AgentDialer
	uow    port.UnitOfWork
	run    Runner
	clock  func() time.Time
	o      Options
	log    *slog.Logger
	// connecting holds a token while a Connect dials: one at a time.
	connecting chan struct{}

	mu      sync.Mutex
	conn    health.Connection
	live    port.Agent         // the connection while connected
	pending *offer             // what Connect opened and Run has not taken
	wake    context.CancelFunc // ends Run's pause or stream for a pending offer
	stopped bool               // Run has returned
}

// New returns a Supervisor that dials with d, keeps the socket in uow's
// settings, and runs run on each connection. A nil log means
// slog.Default().
func New(d port.AgentDialer, uow port.UnitOfWork, run Runner, clock func() time.Time, o Options, log *slog.Logger) *Supervisor {
	if log == nil {
		log = slog.Default()
	}
	if o.Sleep == nil {
		o.Sleep = sleep
	}
	s := &Supervisor{dialer: d, uow: uow, run: run, clock: clock, o: o, log: log, connecting: make(chan struct{}, 1)}
	s.conn = health.Connection{State: health.ConnNone, Filter: o.Filter}
	if o.Replaying {
		s.conn = health.Connection{State: health.ConnReplay}
	}
	return s
}

// Run keeps the agent connected until ctx ends, and returns ctx's error;
// a dial that fails or a stream that ends, with an error or without, is
// tried again, never returned. Only a stream that fails with an
// errs.ErrInvalid, as one Tetragon refuses (a filter it cannot compile),
// stops it with that error: asking again would be refused again. Without a
// socket it waits for Connect. While replaying it only waits for ctx.
func (s *Supervisor) Run(ctx context.Context) error {
	defer s.stop()
	if s.o.Replaying {
		<-ctx.Done()
		return ctx.Err()
	}
	socket := s.startSocket(ctx)
	failures := 0
	lost := false // a dial failed or a stream ended since the last connection
	for {
		var a port.Agent
		if o := s.take(); o != nil {
			a, socket, failures, lost = o.agent, o.socket, 0, false
		}
		if a == nil && socket == "" {
			s.enter(health.ConnNone, "", "")
			if err := s.pause(ctx, 0); err != nil {
				return err
			}
			continue
		}
		if a == nil {
			if !lost {
				s.enter(health.ConnConnecting, socket, "")
			}
			var err error
			if a, err = s.dialer.Dial(ctx, socket); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				lost = true
				wait := pauseAfter(failures)
				failures++
				s.enter(health.ConnReconnecting, socket, detail(err))
				s.log.Warn("agent: could not connect; trying again", "socket", socket, "err", err, "after", wait)
				if err := s.pause(ctx, wait); err != nil {
					return err
				}
				continue
			}
		}
		since := s.clock()
		s.connected(a, socket, since)
		s.log.Info("agent: connected", "socket", socket)
		err := s.serve(ctx, a)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if s.offered() {
			continue
		}
		if errors.Is(err, errs.ErrInvalid) {
			s.enter(health.ConnReconnecting, socket, detail(err))
			return fmt.Errorf("stopped reading Tetragon at %s: %w", socket, err)
		}
		lost = true
		problem := streamEnded
		if err != nil {
			problem = detail(err)
		}
		s.enter(health.ConnReconnecting, socket, problem)
		s.log.Warn("agent: the event stream ended; reconnecting", "socket", socket, "err", err)
		if s.clock().Sub(since) >= steady {
			failures = 0
			continue
		}
		wait := pauseAfter(failures)
		failures++
		if err := s.pause(ctx, wait); err != nil {
			return err
		}
	}
}

// serve runs OnConnect and the stream on a, and closes a when the stream
// ends, ctx ends or Connect hands another connection.
func (s *Supervisor) serve(ctx context.Context, a port.Agent) error {
	rctx, cancel := s.wakeable(ctx)
	defer cancel()
	if s.o.OnConnect != nil {
		s.o.OnConnect(rctx, a)
	}
	err := s.run(rctx, a)
	s.disconnected(a)
	if cerr := a.Close(); cerr != nil {
		s.log.Debug("agent: close the connection", "err", cerr)
	}
	return err
}

// pause waits for d, forever when d is 0, or until Connect hands a
// connection. It fails only with ctx's error.
func (s *Supervisor) pause(ctx context.Context, d time.Duration) error {
	wctx, cancel := s.wakeable(ctx)
	defer cancel()
	if d == 0 {
		<-wctx.Done()
	} else {
		_ = s.o.Sleep(wctx, d)
	}
	return ctx.Err()
}

// offered reports whether Connect handed a connection that Run has not
// taken yet.
func (s *Supervisor) offered() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pending != nil
}

// startSocket is the socket of -tetragon, else the one Connect saved, else
// none. A saved value that is not a socket is ignored.
func (s *Supervisor) startSocket(ctx context.Context) string {
	if s.o.Socket != "" {
		return s.o.Socket
	}
	var saved string
	err := s.uow.Read(ctx, func(r port.Repos) (err error) {
		saved, err = r.Settings().Get(ctx, SocketSetting)
		return err
	})
	switch {
	case errors.Is(err, errs.ErrNotFound):
		return ""
	case err != nil:
		s.log.Warn("agent: could not read the saved socket", "err", err)
		return ""
	}
	if _, err := health.SocketPath(saved); err != nil {
		s.log.Warn("agent: the saved socket is not one; ignored", "err", err)
		return ""
	}
	return saved
}

// pauseAfter is the pause after failures failures in a row: 1 s doubling,
// at most 30 s.
func pauseAfter(failures int) time.Duration {
	if failures >= 5 {
		return maxPause
	}
	return min(firstPause<<failures, maxPause)
}

// detail is what an error says is wrong: its detail when it carries words.
func detail(err error) string {
	if _, d, ok := errs.Words(err); ok && d != "" {
		return d
	}
	return err.Error()
}

// sleep waits for d or until ctx ends.
func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
