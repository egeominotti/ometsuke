// Package port declares the driven ports the application layer depends on.
package port

import (
	"context"
	"iter"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// EventSource yields validated entries until the context ends or the source
// fails. The error half of a pair reports a failure that stops the stream.
type EventSource interface {
	Events(ctx context.Context) iter.Seq2[ledger.Entry, error]
}

// ContainerDirectory resolves container IDs to their descriptions. An unknown
// ID gives an error matching errs.ErrNotFound.
type ContainerDirectory interface {
	Lookup(ctx context.Context, id ledger.ContainerID) (ledger.Container, error)
}

// Publisher announces entries that have been stored.
type Publisher interface {
	Publish(e ledger.Entry)
}
