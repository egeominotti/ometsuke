package sqlite

import (
	"database/sql"
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
)

func TestModelUsageUpgradePreservesHistoricSpendWithoutInventingTokens(t *testing.T) {
	migrations, err := loadMigrations(migrationFiles)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "historical.db")
	db, err := sql.Open("sqlite", dsn(path, writerPragmas))
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate(t.Context(), db, migrations[:12]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO budget_days(date,spent) VALUES ('2026-11-20',1250)"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	store, err := Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Read(t.Context(), func(r port.Repos) error {
		before, err := r.Budget().Day(t.Context(), "2026-11-20")
		if err != nil {
			return err
		}
		start := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
		report, err := r.Budget().Calls(t.Context(), start, start.AddDate(0, 0, 1), budget.CallKey{})
		if before != 1250 || report.Totals.Calls != 0 || len(report.Recent) != 0 {
			t.Fatal("upgrade lost the daily budget or invented provider operations")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestBudgetReadsPreviouslyOverflowedDay(t *testing.T) {
	store := openInternal(t)
	const date = "2026-11-25"
	if _, err := store.db.Exec("INSERT INTO budget_days(date,spent) VALUES (?,? + 1)", date, int64(math.MaxInt64)); err != nil {
		t.Fatal(err)
	}
	if err := store.Read(t.Context(), func(r port.Repos) error {
		got, err := r.Budget().Day(t.Context(), date)
		if err == nil && got != math.MaxInt64 {
			t.Errorf("previously overflowed day = %d, want %d", got, int64(math.MaxInt64))
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
