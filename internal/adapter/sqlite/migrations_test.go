package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/egeominotti/ometsuke/internal/app/port"
)

func TestLoadMigrationsRejectsDuplicateVersions(t *testing.T) {
	fsys := fstest.MapFS{
		"migrations/0001_ledger.sql": {Data: []byte("CREATE TABLE a (x);")},
		"migrations/0002_more.sql":   {Data: []byte("CREATE TABLE b (x);")},
		"migrations/002_again.sql":   {Data: []byte("CREATE TABLE c (x);")},
	}
	_, err := loadMigrations(fsys)
	if err == nil || !strings.Contains(err.Error(), "version 2") {
		t.Fatalf("loadMigrations = %v, want an error about version 2", err)
	}
}

func TestEmbeddedMigrationsLoad(t *testing.T) {
	ms, err := loadMigrations(migrationFiles)
	if err != nil {
		t.Fatalf("loadMigrations: %v", err)
	}
	if len(ms) == 0 || ms[0].version != 1 {
		t.Fatalf("migrations = %+v, want version 1 first", ms)
	}
}

// TestMigration3KeepsOlderRows opens a database that has only migrations 1
// and 2, with a process and an entry in it, and checks that migration 3
// reads them back with the new fields absent rather than zero.
func TestMigration3KeepsOlderRows(t *testing.T) {
	all, err := loadMigrations(migrationFiles)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "ometsuke.db")
	db, err := sql.Open("sqlite", dsn(path))
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate(context.Background(), db, all[:2]); err != nil {
		t.Fatalf("migrate to 2: %v", err)
	}
	for _, q := range []string{
		`INSERT INTO processes VALUES ('p', '', 7, 0, '/bin/sh', '', '', 0, 0, 5, '')`,
		`INSERT INTO entries VALUES ('e', 0, 5, 'n', 'exit', 'p', '', 7, 0, '/bin/sh', '', '', 0, 0, '', '[]', '', '[]', '', '[]', '')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	db.Close()

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()
	err = s.Do(context.Background(), func(r port.Repos) error {
		p, err := r.Processes().Get(context.Background(), "p")
		if err != nil {
			return err
		}
		if p.AUID != nil || p.ExitStatus != nil || p.Cwd != "" || p.ReplacedBy != "" || p.ExecSeen || p.Binary != "/bin/sh" {
			t.Errorf("process after migration 3 = %+v", p)
		}
		e, err := r.Entries().Get(context.Background(), "e")
		if err != nil {
			return err
		}
		if e.ExitStatus != nil || e.Process.AUID != nil || e.Process.Cwd != "" {
			t.Errorf("entry after migration 3 = %+v", e)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
