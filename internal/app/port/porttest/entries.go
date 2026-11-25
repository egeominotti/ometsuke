// Package porttest holds the shared in-memory fakes of the ports and the
// contract suites every real adapter must also pass.
package porttest

import (
	"context"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// AddEntries adds each entry to r in order, whether or not it was stored
// before, and returns the first error.
func AddEntries(ctx context.Context, r port.EntryRepository, es ...ledger.Entry) error {
	for _, e := range es {
		if _, err := r.Add(ctx, e); err != nil {
			return err
		}
	}
	return nil
}

// Spec lists the fields tests usually vary when building an entry.
type Spec struct {
	Kind       ledger.Kind
	Exec       ledger.ExecID
	Parent     ledger.ExecID
	PID        uint32
	Binary     string
	Args       string
	Container  ledger.ContainerID
	At         time.Time
	Hook       string
	Policy     string
	Tags       []string
	Action     ledger.Action
	ExitSignal string
}

// MakeEntry builds a valid entry on node "test-node" from s. An exec entry
// starts its process at s.At. It fails the test when the entry is invalid.
func MakeEntry(t testing.TB, s Spec) ledger.Entry {
	t.Helper()
	ref := ledger.ProcessRef{
		ExecID:    s.Exec,
		Parent:    s.Parent,
		PID:       s.PID,
		Binary:    s.Binary,
		Args:      s.Args,
		Container: s.Container,
	}
	if s.Kind == ledger.KindExec {
		ref.Started = s.At
	}
	e, err := ledger.NewEntry(ledger.EntryFields{
		At:         s.At,
		Node:       "test-node",
		Kind:       s.Kind,
		Process:    ref,
		Hook:       s.Hook,
		Policy:     s.Policy,
		Tags:       s.Tags,
		Action:     s.Action,
		ExitSignal: s.ExitSignal,
	})
	if err != nil {
		t.Fatalf("MakeEntry(%+v): %v", s, err)
	}
	return e
}
