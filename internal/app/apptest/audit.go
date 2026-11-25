package apptest

import (
	"context"
	"io"
	"sync"

	"github.com/egeominotti/ometsuke/internal/app"
	"github.com/egeominotti/ometsuke/internal/app/audits"
)

// Audit is an app.Audit a test sets by hand: Rows answers List and Err,
// and records the limit it was asked for; Export writes Lines and then
// answers ExportErr. It is safe for concurrent use; use it through a
// pointer.
type Audit struct {
	mu        sync.Mutex
	List      []audits.Row
	Err       error
	Lines     string
	ExportErr error
	Asked     int // the limit of the last Rows
}

var _ app.Audit = (*Audit)(nil)

// Rows returns List and Err.
func (a *Audit) Rows(_ context.Context, limit int) ([]audits.Row, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Asked = limit
	return a.List, a.Err
}

// Export writes Lines to w and returns ExportErr.
func (a *Audit) Export(_ context.Context, w io.Writer) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := io.WriteString(w, a.Lines); err != nil {
		return err
	}
	return a.ExportErr
}
