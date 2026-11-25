package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

var auditAt = time.Date(2026, 11, 25, 14, 2, 11, 0, time.UTC)

func appendConnect(t *testing.T, s *Store) {
	t.Helper()
	ctx := context.Background()
	err := s.Do(ctx, func(r port.Repos) error {
		_, err := r.Audit().Append(ctx, audit.ByOmetsuke(auditAt, audit.ActConnect, "unix:///s", "", "Asked for by ada"))
		return err
	})
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
}

// TestTheAuditLogIsAppendOnly changes and removes records on the writer,
// past the repository, which offers neither: the table's triggers refuse
// both, and the record is as it was.
func TestTheAuditLogIsAppendOnly(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "ometsuke.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	appendConnect(t, s)
	ctx := context.Background()
	for _, stmt := range []string{
		`UPDATE audit SET reason = 'x'`,
		`DELETE FROM audit`,
		`INSERT OR REPLACE INTO audit (id, at, actor_kind, actor_name, verdict, action, subject, detail, reason, reason_source)
		 VALUES (1, 1, 'operator', 'mallory', 'approved', 'policy-enforce', 'p', '', 'x', 'written')`,
	} {
		_, err := s.db.ExecContext(ctx, stmt)
		if err == nil || !strings.Contains(err.Error(), "the audit log is append-only") {
			t.Errorf("%s: %v, want \"the audit log is append-only\"", strings.Fields(stmt)[0], err)
		}
	}
	err = s.Read(ctx, func(r port.Repos) error {
		rs, err := r.Audit().Newest(ctx, 10)
		if err == nil && (len(rs) != 1 || rs[0].Reason != "Asked for by ada" || rs[0].Actor != audit.Ometsuke()) {
			t.Errorf("after the refused changes the log is %+v", rs)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestMigration7KeepsTheEntries opens a database that has migrations 1 to
// 6, with a kept socket and a loss, and checks that migration 7 keeps both
// and starts an empty log.
func TestMigration7KeepsTheEntries(t *testing.T) {
	all, err := loadMigrations(migrationFiles)
	if err != nil {
		t.Fatal(err)
	}
	upTo6 := all[:0:0]
	for _, m := range all {
		if m.version <= 6 {
			upTo6 = append(upTo6, m)
		}
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "ometsuke.db")
	db, err := sql.Open("sqlite", dsn(path, writerPragmas))
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate(ctx, db, upTo6); err != nil {
		t.Fatalf("migrate to 6: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO settings VALUES ('tetragon.socket', 'unix:///s')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO loss_events (at, stage, lost) VALUES (?, 'ring-buffer', 3)`, auditAt.UnixNano()); err != nil {
		t.Fatal(err)
	}
	db.Close()

	s, err := Open(path, nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()
	err = s.Read(ctx, func(r port.Repos) error {
		if v, err := r.Settings().Get(ctx, "tetragon.socket"); err != nil || v != "unix:///s" {
			t.Errorf("setting after migration 7 = %q, %v", v, err)
		}
		if es, err := r.Loss().Since(ctx, time.Time{}); err != nil || len(es) != 1 || es[0].Stage != health.StageRingBuffer {
			t.Errorf("loss after migration 7 = %+v, %v", es, err)
		}
		if rs, err := r.Audit().Newest(ctx, 10); err != nil || len(rs) != 0 {
			t.Errorf("audit after migration 7 = %+v, %v", rs, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	appendConnect(t, s)
}
