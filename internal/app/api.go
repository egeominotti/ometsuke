// Package app declares the small interfaces the driving adapters (HTTP, MCP)
// depend on, so they never import a use case directly.
package app

import (
	"context"
	"io"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/audits"
	"github.com/egeominotti/ometsuke/internal/app/healths"
	"github.com/egeominotti/ometsuke/internal/app/live"
	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// Viewer answers the ledger's read questions.
type Viewer interface {
	// Entries returns the page of entries the query selects.
	Entries(ctx context.Context, q ledger.Query) (ledger.Page, error)
	// Entry returns one entry with its process, container and lineage, or
	// errs.ErrNotFound.
	Entry(ctx context.Context, id ledger.EntryID) (ledger.Detail, error)
	// Tree returns the process forest of a container, at most
	// ledger.TreeLimit processes.
	Tree(ctx context.Context, id ledger.ContainerID) (ledger.Tree, error)
	// Containers returns the containers the ledger has seen: the named ones
	// first by name, then the unnamed by ID.
	Containers(ctx context.Context) ([]ledger.Container, error)
	// Density counts the entries of a window by bucket and severity. The
	// window ends at the end of the bucket that holds the newest entry, or
	// now when the ledger is empty. A zero window or bucket count means the
	// default; an unusable one is errs.ErrInvalid.
	Density(ctx context.Context, window time.Duration, buckets int) (ledger.Density, error)
}

// Feed hands out live subscriptions to new entries.
type Feed interface {
	Subscribe() live.Subscription
}

// AgentControl is the connection to the Tetragon agent, as the first run
// screen and the top bar see it.
type AgentControl interface {
	// State returns where the connection stands.
	State() health.Connection
	// Connect opens the agent at socket and keeps the socket for the next
	// start. It is errs.ErrInvalid for an address that is not a socket,
	// errs.ErrConflict while replaying or when -tetragon set the socket, and
	// the dialer's errs.ErrUnavailable when the socket cannot be opened.
	Connect(ctx context.Context, socket string) error
}

// Health answers how the connection to Tetragon is doing.
type Health interface {
	// Report returns the Health screen: errs.NotConfigured without an agent
	// and while replaying.
	Report(ctx context.Context) (healths.Report, error)
	// Status returns the top bar's readings; it never fails.
	Status(ctx context.Context) healths.Instruments
	// Overview returns Health's clause of the overview's sentence.
	Overview(ctx context.Context) healths.Clause
}

// Audit reads the audit log; nothing here writes to it.
type Audit interface {
	// Rows returns 1 to audits.MaxRows rows, newest first; listAudit asks
	// for audits.MaxRows. Another limit is errs.ErrInvalid.
	Rows(ctx context.Context, limit int) ([]audits.Row, error)
	// Export writes every record to w, oldest first, one JSON object per
	// line.
	Export(ctx context.Context, w io.Writer) error
}

// Policies presents the policy catalog and records changes sealed by the operator.
type Policies interface {
	View(context.Context) (policies.ListView, error)
	Overview(context.Context) (policies.Overview, error)
	Policy(ctx context.Context, name string) (policies.PolicyView, error)
	EnforcePreview(ctx context.Context, name string) (policies.EnforceView, error)
	Validate(text string) (string, []policy.Problem)
	Operator() string
	Load(ctx context.Context, text, reason string) (string, error)
	Enforce(ctx context.Context, name, reason, confirm string) error
	Watch(ctx context.Context, name, reason, confirm string) error
}
