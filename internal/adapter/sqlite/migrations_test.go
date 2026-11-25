package sqlite

import (
	"strings"
	"testing"
	"testing/fstest"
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
