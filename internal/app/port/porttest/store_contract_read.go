package porttest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// readCases are the contract's cases for UnitOfWork.Read.
var readCases = []struct {
	name string
	run  func(*testing.T, port.UnitOfWork)
}{
	{"ReadSeesCommitted", readSeesCommitted},
	{"ReadRefusesWrites", readRefusesWrites},
	{"ReadDoesNotWaitForDo", readDoesNotWaitForDo},
	{"ReadSeesOneState", readSeesOneState},
	{"ReadRefusesADoneContext", readRefusesADoneContext},
	{"UnitsOfWorkNest", unitsOfWorkNest},
	{"DoInsideDoGivesUpWithItsContext", doInsideDoGivesUpWithItsContext},
}

// unitsOfWorkNest runs a Read inside a Do, a Do inside a Read and a Read
// inside a Read. Each finishes, and a Read inside a Do sees the committed
// state only.
func unitsOfWorkNest(t *testing.T, u port.UnitOfWork) {
	ctx := context.Background()
	committed, pending := readEntry(t, "e1"), readEntry(t, "e2")
	do(t, u, func(ctx context.Context, r port.Repos) error { return AddEntries(ctx, r.Entries(), committed) })
	do(t, u, func(ctx context.Context, r port.Repos) error {
		if err := AddEntries(ctx, r.Entries(), pending); err != nil {
			return err
		}
		if !stored(t, u, committed.ID) || stored(t, u, pending.ID) {
			t.Error("a Read inside a Do does not see exactly the committed state")
		}
		return nil
	})
	err := u.Read(ctx, func(port.Repos) error {
		if !stored(t, u, pending.ID) {
			t.Error("a Read inside a Read does not see the committed state")
		}
		return u.Do(ctx, func(r port.Repos) error { return r.Containers().Put(ctx, ledger.Container{ID: "c1"}) })
	})
	if err != nil {
		t.Fatalf("a Do inside a Read: %v", err)
	}
}

// doInsideDoGivesUpWithItsContext runs the one nesting the port forbids, a
// Do inside a Do, with a deadline on the inner one: it waits for the Do
// around it, which waits for it, until its context ends. Then it returns
// the context's error without running its function, and the outer Do
// commits.
func doInsideDoGivesUpWithItsContext(t *testing.T, u port.UnitOfWork) {
	e := readEntry(t, "e1")
	var inner error
	ran := false
	done := make(chan error, 1)
	go func() {
		done <- u.Do(context.Background(), func(r port.Repos) error {
			if err := AddEntries(context.Background(), r.Entries(), e); err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			inner = u.Do(ctx, func(port.Repos) error { ran = true; return nil })
			return nil
		})
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("the outer Do: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a Do inside a Do did not give up when its context ended")
	}
	if !errors.Is(inner, context.DeadlineExceeded) || ran {
		t.Errorf("the inner Do = %v (its function ran: %v), want context.DeadlineExceeded without running it", inner, ran)
	}
	if !stored(t, u, e.ID) {
		t.Error("the outer Do did not commit after the inner one gave up")
	}
}

// readEntry makes the entry the read cases store.
func readEntry(t *testing.T, exec ledger.ExecID) ledger.Entry {
	return MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: exec, Binary: "/bin/sh", Container: "c1",
		At: time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)})
}

// stored reports whether a Read finds the entry, failing on other errors.
func stored(t *testing.T, u port.UnitOfWork, id ledger.EntryID) bool {
	t.Helper()
	ctx := context.Background()
	var found bool
	err := u.Read(ctx, func(r port.Repos) error {
		_, err := r.Entries().Get(ctx, id)
		found = err == nil
		if errors.Is(err, errs.ErrNotFound) {
			return nil
		}
		return err
	})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	return found
}

func readSeesCommitted(t *testing.T, u port.UnitOfWork) {
	e := readEntry(t, "e1")
	do(t, u, func(ctx context.Context, r port.Repos) error { return AddEntries(ctx, r.Entries(), e) })
	if !stored(t, u, e.ID) {
		t.Fatal("Read does not see an entry a Do committed")
	}
}

func readRefusesWrites(t *testing.T, u port.UnitOfWork) {
	ctx := context.Background()
	e := readEntry(t, "e1")
	writes := map[string]func(port.Repos) error{
		"Entries.Add":      func(r port.Repos) error { return AddEntries(ctx, r.Entries(), e) },
		"Processes.Upsert": func(r port.Repos) error { return r.Processes().Upsert(ctx, ledger.ProcessUpdates([]ledger.Entry{e})) },
		"Containers.Put":   func(r port.Repos) error { return r.Containers().Put(ctx, ledger.Container{ID: "c1", Name: "web"}) },
	}
	for name, write := range writes {
		if err := u.Read(ctx, write); err == nil {
			t.Errorf("%s inside Read succeeded, want an error", name)
		}
	}
	do(t, u, func(ctx context.Context, r port.Repos) error {
		if _, err := r.Entries().Get(ctx, e.ID); !errors.Is(err, errs.ErrNotFound) {
			t.Errorf("entry after a refused write: %v, want not found", err)
		}
		if _, err := r.Processes().Get(ctx, e.Process.ExecID); !errors.Is(err, errs.ErrNotFound) {
			t.Errorf("process after a refused write: %v, want not found", err)
		}
		if _, err := r.Containers().Get(ctx, "c1"); !errors.Is(err, errs.ErrNotFound) {
			t.Errorf("container after a refused write: %v, want not found", err)
		}
		return nil
	})
}

// readDoesNotWaitForDo holds a Do open after it wrote, and reads meanwhile:
// the Read must finish without seeing the write, and see it once committed.
// Nothing asks the store to hold reads back here, as it may for a moment
// (UnitOfWork.Read); the sqlite adapter's own tests bound that wait.
func readDoesNotWaitForDo(t *testing.T, u port.UnitOfWork) {
	e := readEntry(t, "e1")
	wrote, release := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- u.Do(context.Background(), func(r port.Repos) error {
			if err := AddEntries(context.Background(), r.Entries(), e); err != nil {
				return err
			}
			close(wrote)
			<-release
			return nil
		})
	}()
	<-wrote
	read := make(chan bool, 1)
	go func() { read <- stored(t, u, e.ID) }()
	select {
	case found := <-read:
		if found {
			t.Error("Read sees a write that is not committed yet")
		}
	case <-time.After(5 * time.Second):
		t.Error("Read waited for the Do to finish")
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatalf("Do: %v", err)
	}
	if !stored(t, u, e.ID) {
		t.Fatal("Read does not see the write once it is committed")
	}
}

// readSeesOneState commits a Do between two reads of one Read: the second
// read must not see it.
func readSeesOneState(t *testing.T, u port.UnitOfWork) {
	first, second := readEntry(t, "e1"), readEntry(t, "e2")
	do(t, u, func(ctx context.Context, r port.Repos) error { return AddEntries(ctx, r.Entries(), first) })
	ctx := context.Background()
	err := u.Read(ctx, func(r port.Repos) error {
		if _, err := r.Entries().Get(ctx, first.ID); err != nil {
			return err
		}
		do(t, u, func(ctx context.Context, w port.Repos) error { return AddEntries(ctx, w.Entries(), second) })
		if _, err := r.Entries().Get(ctx, second.ID); !errors.Is(err, errs.ErrNotFound) {
			t.Errorf("a Read sees an entry committed after its first read: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
}

func readRefusesADoneContext(t *testing.T, u port.UnitOfWork) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ran := false
	err := u.Read(ctx, func(port.Repos) error { ran = true; return nil })
	if !errors.Is(err, context.Canceled) || ran {
		t.Fatalf("Read on a done context = %v (fn ran: %v), want context.Canceled without running fn", err, ran)
	}
}
