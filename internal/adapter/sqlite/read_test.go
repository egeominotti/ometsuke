package sqlite

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func openInternal(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "ometsuke.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// TestReadersRefuseRawWrites runs writes of every kind, not only the
// repositories', on each reader connection at once: the reader is opened
// read-only (mode=ro) and query_only, so each fails, and the file stays in
// WAL mode.
func TestReadersRefuseRawWrites(t *testing.T) {
	s := openInternal(t)
	ctx := context.Background()
	writes := []string{
		`INSERT INTO containers (id, name, image) VALUES ('x', 'y', 'z')`,
		`DELETE FROM containers`,
		`CREATE TABLE evil (x)`,
		`DROP INDEX processes_container_started`,
		`PRAGMA user_version = 7`,
		`PRAGMA journal_mode = DELETE`,
	}
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range readConns { // all held open at once, so each has its own connection
		wg.Go(func() {
			err := s.Read(ctx, func(r port.Repos) error {
				<-start
				for _, q := range writes {
					if _, err := r.(repos).tx.ExecContext(ctx, q); err == nil {
						t.Errorf("reader %d: %q succeeded", i, q)
					}
				}
				var ro bool
				return r.(repos).tx.QueryRowContext(ctx, `PRAGMA query_only`).Scan(&ro)
			})
			if err != nil {
				t.Errorf("reader %d: %v", i, err)
			}
		})
	}
	close(start)
	wg.Wait()
	var mode string
	if err := s.db.QueryRowContext(ctx, `PRAGMA journal_mode`).Scan(&mode); err != nil || mode != "wal" {
		t.Errorf("journal_mode = %q, %v; want wal", mode, err)
	}
	conn, err := s.reads.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	err = conn.Raw(func(c any) error {
		ro, err := c.(interface{ IsReadOnly(string) (bool, error) }).IsReadOnly("main")
		if err == nil && !ro {
			err = fmt.Errorf("the reader's database is not opened read-only")
		}
		return err
	})
	if err != nil {
		t.Error(err)
	}
}

// TestNestedRunsOfOneQuery reads rows of a query and, for each, runs the
// same query again before the first is done.
func TestNestedRunsOfOneQuery(t *testing.T) {
	s := openInternal(t)
	ctx := context.Background()
	err := s.Do(ctx, func(r port.Repos) error {
		for i := range 5 {
			if err := r.Containers().Put(ctx, ledger.Container{ID: ledger.ContainerID(fmt.Sprintf("c%d", i))}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	const q = `SELECT id FROM containers WHERE id >= ? ORDER BY id`
	err = s.Read(ctx, func(r port.Repos) error {
		tx := r.(repos).tx
		outer, err := tx.QueryContext(ctx, q, "c0")
		if err != nil {
			return err
		}
		defer outer.Close()
		n := 0
		for outer.Next() {
			n++
			inner, err := tx.QueryContext(ctx, q, "c3")
			if err != nil {
				return fmt.Errorf("inner: %w", err)
			}
			for inner.Next() {
			}
			if err := inner.Close(); err != nil {
				return err
			}
		}
		if err := outer.Err(); err != nil {
			return fmt.Errorf("outer: %w", err)
		}
		if n != 5 {
			t.Errorf("outer query read %d rows with the inner ones, want 5", n)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
