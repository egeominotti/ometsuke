package apptest

import (
	"context"
	"sync"

	"github.com/egeominotti/ometsuke/internal/app"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// AgentControl is an app.AgentControl a test sets by hand: State answers
// Conn, Connect records the socket and answers Err. It is safe for
// concurrent use; use it through a pointer.
type AgentControl struct {
	mu      sync.Mutex
	Conn    health.Connection
	Err     error
	sockets []string
}

var _ app.AgentControl = (*AgentControl)(nil)

// State returns Conn.
func (a *AgentControl) State() health.Connection {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.Conn
}

// Connect records socket and returns Err.
func (a *AgentControl) Connect(_ context.Context, socket string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.sockets = append(a.sockets, socket)
	return a.Err
}

// Sockets returns the sockets Connect was asked for, in order.
func (a *AgentControl) Sockets() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.sockets...)
}
