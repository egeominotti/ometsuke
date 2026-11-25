// Package app declares the small interfaces the driving adapters (HTTP, MCP)
// depend on, so they never import a use case directly.
package app

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/app/live"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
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
}

// Feed hands out live subscriptions to new entries.
type Feed interface {
	Subscribe() live.Subscription
}
