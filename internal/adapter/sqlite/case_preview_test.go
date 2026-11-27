package sqlite

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
)

func TestDeskReadsOnlyTheCasesShownInItsPreview(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "desk.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	ctx := t.Context()
	at := time.Now()
	err = store.Do(ctx, func(r port.Repos) error {
		for _, graph := range []string{"first", "second", "third"} {
			if _, err := r.Cases().Add(ctx, casework.Case{Graph: graph, OpenedAt: at, State: casework.Waiting}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Invalid historical route JSON makes an unnecessary row decode observable.
	if _, err := store.db.ExecContext(ctx, "UPDATE cases SET route='invalid' WHERE graph='first'"); err != nil {
		t.Fatal(err)
	}
	desk := cases.NewDesk(cases.New(store, time.Now, "test", nil), nil, false)
	if _, count, ok := desk.Status(ctx); !ok || count != 3 {
		t.Errorf("waiting count = %d, available = %t", count, ok)
	}
	overview, err := desk.Overview(ctx)
	if err != nil || len(overview.Cases) != 2 || overview.Cases[0].ID != "0003" || overview.Cases[1].ID != "0002" {
		t.Fatalf("overview = %+v, error = %v", overview, err)
	}
}
