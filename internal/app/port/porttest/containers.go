package porttest

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Containers is a ContainerDirectory backed by a map. Err, when set, is
// returned for unknown IDs instead of errs.ErrNotFound. Lookups counts every
// call to Lookup. Use it through a pointer.
type Containers struct {
	Known   map[ledger.ContainerID]ledger.Container
	Err     error
	Lookups int

	mu sync.Mutex
}

// Lookup returns the known container with the given ID.
func (c *Containers) Lookup(_ context.Context, id ledger.ContainerID) (ledger.Container, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Lookups++
	if known, ok := c.Known[id]; ok {
		return known, nil
	}
	if c.Err != nil {
		return ledger.Container{}, c.Err
	}
	return ledger.Container{}, fmt.Errorf("container %q: %w", id, errs.ErrNotFound)
}

// RunContainerDirectoryContract checks that d returns known unchanged and
// reports unknown as errs.ErrNotFound.
func RunContainerDirectoryContract(t *testing.T, d port.ContainerDirectory, known ledger.Container, unknown ledger.ContainerID) {
	t.Helper()
	t.Run("KnownComesBack", func(t *testing.T) {
		got, err := d.Lookup(context.Background(), known.ID)
		if err != nil {
			t.Fatalf("Lookup(%q): %v", known.ID, err)
		}
		if got != known {
			t.Errorf("Lookup = %+v, want %+v", got, known)
		}
	})
	t.Run("UnknownIsNotFound", func(t *testing.T) {
		if _, err := d.Lookup(context.Background(), unknown); !errors.Is(err, errs.ErrNotFound) {
			t.Errorf("Lookup(%q) = %v, want ErrNotFound", unknown, err)
		}
	})
}
