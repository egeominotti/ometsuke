package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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
		s, err := sqlite.Open(filepath.Join(t.TempDir(), "ometsuke.db"), nil)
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

	s, err := sqlite.Open(path, nil)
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

	s, err = sqlite.Open(path, nil)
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
	files, err := filepath.Glob(filepath.Join("migrations", "*.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("list the migrations: %v, %d files", err, len(files))
	}
	if n != len(files) { // one row per embedded migration; reopening must not add any
		t.Errorf("schema_migrations has %d rows, want %d", n, len(files))
	}
}

func openTemp(t *testing.T) *sqlite.Store {
	t.Helper()
	s, err := sqlite.Open(filepath.Join(t.TempDir(), "ometsuke.db"), nil)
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

// TestDoRollsBackWhenFnEndsItsGoroutine runs a Do whose fn calls
// runtime.Goexit, as t.FailNow does. Without a rollback the transaction would
// keep the store's only connection, and the next Do could never begin.
func TestDoRollsBackWhenFnEndsItsGoroutine(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = s.Do(ctx, func(r port.Repos) error {
			if err := r.Containers().Put(ctx, ledger.Container{ID: "c1"}); err != nil {
				t.Errorf("Put: %v", err)
			}
			runtime.Goexit()
			return nil
		})
	}()
	<-done
	tctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	err := s.Do(tctx, func(r port.Repos) error {
		_, err := r.Containers().Get(tctx, "c1")
		return err
	})
	if !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Do after Goexit = %v, want ErrNotFound from a rolled-back write", err)
	}
}

func TestOpenRefusesADatabaseFromANewerOmetsuke(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ometsuke.db")
	s, err := sqlite.Open(path, nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO schema_migrations (version) VALUES (9999)`); err != nil {
		t.Fatalf("insert a future version: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = sqlite.Open(path, nil)
	if err == nil {
		s.Close()
		t.Fatal("Open accepted a database with schema version 9999")
	}
	if !strings.Contains(err.Error(), "database was created by a newer ometsuke") {
		t.Fatalf("Open = %v, want it to name a newer ometsuke", err)
	}
}

func TestOpenTakesThePathLiterally(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "d#h?q%41")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "ometsuke.db")
	ctx := context.Background()
	e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "e1", Binary: "/bin/ls", At: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)})
	for range 2 { // write, then read back after a reopen
		s, err := sqlite.Open(path, nil)
		if err != nil {
			t.Fatalf("Open: %v", err)
		}
		if err := s.Do(ctx, func(r port.Repos) error { return porttest.AddEntries(ctx, r.Entries(), e) }); err != nil {
			t.Fatalf("Do: %v", err)
		}
		if err := s.Do(ctx, func(r port.Repos) error { _, err := r.Entries().Get(ctx, e.ID); return err }); err != nil {
			t.Fatalf("Get: %v", err)
		}
		if err := s.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("the database is not at %s: %v", path, err)
	}
	names, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0].Name() != "d#h?q%41" {
		var got []string
		for _, n := range names {
			got = append(got, n.Name())
		}
		t.Errorf("the temp directory holds %q, want only the data directory", got)
	}
}

func TestOpenTakesARelativePathAndItsPragmas(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("ometsuke-data", 0o700); err != nil {
		t.Fatal(err)
	}
	s, err := sqlite.Open("./ometsuke-data/ometsuke.db", nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()
	ctx := context.Background()
	if err := s.Do(ctx, func(r port.Repos) error { return r.Containers().Put(ctx, ledger.Container{ID: "c1"}) }); err != nil {
		t.Fatalf("Do: %v", err)
	}
	if _, err := os.Stat("ometsuke-data/ometsuke.db-wal"); err != nil {
		t.Errorf("no write-ahead log next to the database, so journal_mode(WAL) was not applied: %v", err)
	}
}
