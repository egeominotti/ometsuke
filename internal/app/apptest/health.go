package apptest

import (
	"context"
	"sync"

	"github.com/egeominotti/ometsuke/internal/app"
	"github.com/egeominotti/ometsuke/internal/app/healths"
)

// Health is an app.Health a test sets by hand: Report answers Rep and Err,
// Status In, Overview Clause. It is safe for concurrent use; use it through
// a pointer.
type Health struct {
	mu     sync.Mutex
	Rep    healths.Report
	Err    error
	In     healths.Instruments
	Clause healths.Clause
}

var _ app.Health = (*Health)(nil)

// Report returns Rep and Err.
func (h *Health) Report(context.Context) (healths.Report, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.Rep, h.Err
}

// Status returns In.
func (h *Health) Status(context.Context) healths.Instruments {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.In
}

// Overview returns Clause.
func (h *Health) Overview(context.Context) healths.Clause {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.Clause
}
