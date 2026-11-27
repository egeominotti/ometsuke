package sqlite

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// SQLite's backup API can copy a well-formed file with a logically corrupt
// index. The adapter must verify the independent snapshot before publication.
func TestBackupChecksSnapshotIntegrity(t *testing.T) {
	data, out := t.TempDir(), t.TempDir()
	source := filepath.Join(data, "ometsuke.db")
	db, err := sql.Open("sqlite", source)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE schema_migrations(version PRIMARY KEY);
	INSERT INTO schema_migrations VALUES(1);
	CREATE TABLE checks(x); INSERT INTO checks VALUES (1),(2);
	CREATE INDEX checks_x ON checks(x) WHERE x=1;
	PRAGMA writable_schema=ON;
	UPDATE sqlite_schema SET sql='CREATE INDEX checks_x ON checks(x)' WHERE name='checks_x';`)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := Backup(t.Context(), source, filepath.Join(out, "snapshot.db"), true, nil); err == nil || !strings.Contains(err.Error(), "integrity check reported an error") {
		t.Fatalf("expected integrity-check refusal, got %v", err)
	}
	files, err := os.ReadDir(out)
	if err != nil || len(files) != 0 {
		t.Fatalf("failed integrity verification left files: %v %v", files, err)
	}
}
