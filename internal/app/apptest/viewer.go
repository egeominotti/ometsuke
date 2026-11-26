// Package apptest holds the shared fakes of the application's driving
// interfaces.
package apptest

import (
	"context"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Viewer is an app.Viewer that returns what its fields say and records the
// last query it was given. Set the fields before use and leave them alone
// afterwards; the recorded query is guarded, so the fake is safe for
// concurrent use. Use it through a pointer.
//
// The tree is the Forest field because a struct cannot have both a field and
// a method named Tree.
type Viewer struct {
	Page   ledger.Page
	Detail ledger.Detail
	Forest ledger.Tree
	// ContainerList and DensityResult answer Containers and Density.
	ContainerList []ledger.Container
	DensityResult ledger.Density
	Err           error

	mu        sync.Mutex
	lastQuery ledger.Query
	window    time.Duration
	buckets   int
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

// Tree returns Forest and Err.
func (v *Viewer) Tree(context.Context, ledger.ContainerID) (ledger.Tree, error) {
	return v.Forest, v.Err
}

// LastQuery returns the query Entries was last called with.
func (v *Viewer) LastQuery() ledger.Query {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.lastQuery
}

// Containers returns ContainerList and Err.
func (v *Viewer) Containers(context.Context) ([]ledger.Container, error) {
	return v.ContainerList, v.Err
}

// Density records its arguments and returns DensityResult and Err.
func (v *Viewer) Density(_ context.Context, window time.Duration, buckets int) (ledger.Density, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.window, v.buckets = window, buckets
	return v.DensityResult, v.Err
}

// DensityNow returns the configured counts for a current window.
func (v *Viewer) DensityNow(ctx context.Context, window time.Duration, buckets int) (ledger.Density, error) {
	return v.Density(ctx, window, buckets)
}

// LastDensity returns the window and bucket count Density was last called with.
func (v *Viewer) LastDensity() (time.Duration, int) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.window, v.buckets
}
