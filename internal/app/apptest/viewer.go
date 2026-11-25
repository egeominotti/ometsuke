// Package apptest holds the shared fakes of the application's driving
// interfaces.
package apptest

import (
	"context"
	"sync"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Viewer is an app.Viewer that returns what its fields say and records the
// last query it was given. Set the fields before use and leave them alone
// afterwards; the recorded query is guarded, so the fake is safe for
// concurrent use. Use it through a pointer.
//
// The process forest is the Nodes field because a struct cannot have both a
// field and a method named Tree.
type Viewer struct {
	Page   ledger.Page
	Detail ledger.Detail
	Nodes  []ledger.TreeNode
	Err    error

	mu        sync.Mutex
	lastQuery ledger.Query
}

// Entries records q and returns Page and Err.
func (v *Viewer) Entries(_ context.Context, q ledger.Query) (ledger.Page, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.lastQuery = q
	return v.Page, v.Err
}

// Entry returns Detail and Err.
func (v *Viewer) Entry(context.Context, ledger.EntryID) (ledger.Detail, error) {
	return v.Detail, v.Err
}

// Tree returns Nodes and Err.
func (v *Viewer) Tree(context.Context, ledger.ContainerID) ([]ledger.TreeNode, error) {
	return v.Nodes, v.Err
}

// LastQuery returns the query Entries was last called with.
func (v *Viewer) LastQuery() ledger.Query {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.lastQuery
}
