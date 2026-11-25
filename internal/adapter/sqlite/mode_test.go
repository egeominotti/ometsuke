//go:build unix

package sqlite_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// TestFilesAreOwnerOnly checks that the database and its -wal and -shm
// files are 0600 under a umask of 022, in a data directory that already
// existed with mode 0775, and also when an earlier run left the three files,
// the WAL not yet checkpointed, with mode 0644. Real events can hold
// secrets (AGENTS.md, rule 7).
func TestFilesAreOwnerOnly(t *testing.T) {
	old := syscall.Umask(0o022)
	t.Cleanup(func() { syscall.Umask(old) })
	for name, precreate := range map[string]bool{"new files": false, "existing 0644 files": true} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "data")
			if err := os.Mkdir(dir, 0o775); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "ometsuke.db")
			if precreate {
				leaveWAL(t, path)
			}
			s, err := sqlite.Open(path, nil)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			defer s.Close()
			e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "x", At: time.Unix(1, 0)})
			err = s.Do(context.Background(), func(r port.Repos) error {
				_, err := r.Entries().Add(context.Background(), e)
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range []string{path, path + "-wal", path + "-shm"} {
				info, err := os.Stat(f)
				if err != nil {
					t.Fatalf("stat %s: %v", filepath.Base(f), err)
				}
				if mode := info.Mode().Perm(); mode != 0o600 {
					t.Errorf("%s has mode %o, want 600", filepath.Base(f), mode)
				}
			}
		})
	}
}

// leaveWAL leaves at path a database, its -wal holding a committed write and
// its -shm, all with mode 0644, as a run that was killed would: it copies
// them from a database that is still open.
func leaveWAL(t *testing.T, path string) {
	t.Helper()
	src := filepath.Join(t.TempDir(), "src.db")
	db, err := sql.Open("sqlite", "file:"+src+"?_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE leftover (x); INSERT INTO leftover VALUES (1)`); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		data, err := os.ReadFile(src + suffix)
		if err != nil {
			t.Fatal(err)
		}
		if suffix == "-wal" && len(data) == 0 {
			t.Fatal("the WAL is empty, so the case would not test a leftover WAL")
		}
		if err := os.WriteFile(path+suffix, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
