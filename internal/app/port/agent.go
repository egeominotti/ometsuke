package port

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// Agent is one connection to a Tetragon agent. Each Events call opens a new
// stream of the events the agent observes from then on. A stream the agent
// refuses before sending anything, as it refuses a filter it cannot
// compile, yields one error matching errs.ErrInvalid: asking again is
// refused again. Any other failure yields one errs.ErrUnavailable. A live
// agent's stream that ends without an error has ended all the same, so its
// reader reconnects; only a recording ends for good.
type Agent interface {
	EventSource
	PolicyGateway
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
