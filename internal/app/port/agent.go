package port

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// Agent is one connection to a Tetragon agent. Each Events call opens a new
// stream of the events the agent observes from then on.
type Agent interface {
	EventSource
	// Info asks the agent for its version, health, probes and configuration.
	Info(ctx context.Context) (health.AgentInfo, error)
	// Stream counts what this connection's streams carried since it opened.
	Stream() health.Stream
	// Close ends the connection and every stream open on it; closing twice
	// is harmless. After Close, Info and Events fail with errs.ErrUnavailable.
	Close() error
}

// AgentDialer opens a connection. addr is "unix://" and an absolute path;
// anything else is errs.ErrInvalid. A socket that is missing, refuses, or may
// not be opened is an errs.Unavailable whose detail says which.
type AgentDialer interface {
	Dial(ctx context.Context, addr string) (Agent, error)
}
