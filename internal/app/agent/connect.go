package agent

import (
	"context"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// Connect opens the agent at socket, keeps the socket for the next start
// and records the connect in the audit log, as Ometsuke's act asked for by
// the operator, in one unit of work; then it hands the connection to Run,
// which closes the one it had. It is refused with errs.ErrConflict while
// replaying or while -tetragon set the socket, and with errs.ErrInvalid for
// anything but unix:// and an absolute path. The socket of the live
// connection is already connected: nothing changes and nothing is recorded.
// The dialer's error is returned unchanged, so the console shows what is
// wrong, and the state is then what it was. Connect calls run one at a
// time: a second waits for the first, or gives up when ctx ends.
func (s *Supervisor) Connect(ctx context.Context, socket string) error {
	switch {
	case s.o.Replaying:
		return errs.Conflict(replayingConflict, "")
	case s.o.Socket != "":
		return errs.Conflict(flagConflict, "")
	}
	if _, err := health.SocketPath(socket); err != nil {
		return errs.Invalid(notASocket, socketShape)
	}
	select {
	case s.connecting <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-s.connecting }()
	if s.connectedTo(socket) {
		return nil
	}

	restore := s.connectingFromNone(socket)
	a, err := s.dialer.Dial(ctx, socket)
	if err != nil {
		restore()
		return err
	}
	if err := s.keepAndHand(ctx, a, socket); err != nil {
		_ = a.Close()
		restore()
		return err
	}
	s.log.Info("agent: connect asked for", "socket", socket)
	return nil
}

// keepAndHand serializes acceptance of a dialled connection with shutdown.
// State and Agent remain available while the database commits.
func (s *Supervisor) keepAndHand(ctx context.Context, a port.Agent, socket string) error {
	s.handoff.Lock()
	defer s.handoff.Unlock()
	if s.stopped {
		return errs.Unavailable(unavailableTitle, stopping)
	}
	if err := s.uow.Do(ctx, func(r port.Repos) error { return s.keep(ctx, r, socket) }); err != nil {
		return fmt.Errorf("keep the socket: %w", err)
	}
	s.hand(a, socket)
	return nil
}

// keep saves socket for the next start and records the connect, in one
// unit of work: the record is kept only with the socket.
func (s *Supervisor) keep(ctx context.Context, r port.Repos, socket string) error {
	if err := r.Settings().Put(ctx, SocketSetting, socket); err != nil {
		return err
	}
	operator := s.o.Operator
	if operator == "" {
		operator = "the operator"
	}
	_, err := r.Audit().Append(ctx, audit.ByOmetsuke(s.clock(), audit.ActConnect, socket, "", "Asked for by "+operator))
	return err
}

// connectedTo reports whether the agent at socket is the live connection,
// with no other handed: connecting to it again changes nothing.
func (s *Supervisor) connectedTo(socket string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn.State == health.ConnConnected && s.conn.Socket == socket && s.live != nil && s.pending == nil
}

// connectingFromNone shows the first dial of Connect as connecting when
// there was no socket, and returns what puts none back if it fails.
func (s *Supervisor) connectingFromNone(socket string) (restore func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conn.State != health.ConnNone {
		return func() {}
	}
	s.conn = health.Connection{State: health.ConnConnecting, Socket: socket, Since: s.clock(), Filter: s.o.Filter}
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.conn.State == health.ConnConnecting && s.conn.Socket == socket && s.pending == nil {
			s.conn = health.Connection{State: health.ConnNone, Filter: s.o.Filter}
		}
	}
}
