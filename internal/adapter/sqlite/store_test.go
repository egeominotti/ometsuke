package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestStoreContract(t *testing.T) {
	porttest.RunStoreContract(t, func(t *testing.T) port.UnitOfWork {
		s, err := sqlite.Open(filepath.Join(t.TempDir(), "ometsuke.db"))
		if err != nil {
			t.Fatalf("Open: %v", err)
		}
		t.Cleanup(func() {
			if err := s.Close(); err != nil {
				t.Errorf("Close: %v", err)
			}
		})
		return s
	})
}

func TestReopenKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ometsuke.db")
	e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "e1", Binary: "/bin/ls", At: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)})
	ctx := context.Background()

	s, err := sqlite.Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	err = s.Do(ctx, func(r port.Repos) error { return porttest.AddEntries(ctx, r.Entries(), e) })
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	s, err = sqlite.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s.Close()
	err = s.Do(ctx, func(r port.Repos) error {
		got, err := r.Entries().Get(ctx, e.ID)
		if err != nil {
			t.Errorf("Get after reopen: %v", err)
		} else if got.ID != e.ID || got.Process.Binary != "/bin/ls" {
			t.Errorf("Get after reopen = %+v, want %+v", got, e)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil {
		t.Fatalf("count migrations: %v", err)
	}
	if n != 1 {
		t.Errorf("schema_migrations has %d rows, want 1", n)
	}
}

func openTemp(t *testing.T) *sqlite.Store {
	t.Helper()
	s, err := sqlite.Open(filepath.Join(t.TempDir(), "ometsuke.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestDoRollsBackOnPanic(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	func() {
		defer func() {
			if recover() == nil {
				t.Error("Do swallowed the panic")
			}
		}()
		_ = s.Do(ctx, func(r port.Repos) error {
			if err := r.Containers().Put(ctx, ledger.Container{ID: "c1"}); err != nil {
				t.Errorf("Put: %v", err)
			}
			panic("boom")
		})
	}()
	err := s.Do(ctx, func(r port.Repos) error {
		_, err := r.Containers().Get(ctx, "c1")
		return err
	})
	if !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("Get after panic = %v, want ErrNotFound", err)
	}
}

func TestListRejectsNonPositiveLimit(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	err := s.Do(ctx, func(r port.Repos) error {
		_, err := r.Entries().List(ctx, ledger.Query{})
		return err
	})
	if !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("List with limit 0 = %v, want ErrInvalid", err)
	}
}
