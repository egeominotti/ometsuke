package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// TestMigration6KeepsTheSettings opens a database that has migrations 1 to
// 5, with a kept socket, and checks that migration 6 keeps it and starts
// with no loss.
func TestMigration6KeepsTheSettings(t *testing.T) {
	all, err := loadMigrations(migrationFiles)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "ometsuke.db")
	db, err := sql.Open("sqlite", dsn(path, writerPragmas))
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate(ctx, db, all[:5]); err != nil {
		t.Fatalf("migrate to 5: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO settings VALUES ('tetragon.socket', 'unix:///s')`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	s, err := Open(path, nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()
	at := time.Date(2026, 11, 25, 13, 41, 0, 0, time.UTC)
	err = s.Do(ctx, func(r port.Repos) error {
		if v, err := r.Settings().Get(ctx, "tetragon.socket"); err != nil || v != "unix:///s" {
			t.Errorf("setting after migration 6 = %q, %v", v, err)
		}
		if es, err := r.Loss().Since(ctx, time.Time{}); err != nil || len(es) != 0 {
			t.Errorf("loss after migration 6 = %+v, %v", es, err)
		}
		return r.Loss().Add(ctx, health.LossEvent{At: at, Stage: health.StageRingBuffer, Lost: 3})
	})
	if err != nil {
		t.Fatal(err)
	}
}
