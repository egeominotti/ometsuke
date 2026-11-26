package cases_test

import (
	"context"
	"errors"
	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"sync"
	"testing"
	"time"
)

func TestOnlyOneConcurrentSealIsRecorded(t *testing.T) {
	u := porttest.NewStore()
	ctx := t.Context()
	var id int
	err := u.Do(ctx, func(r port.Repos) (err error) {
		id, err = r.Cases().Add(ctx, casework.Case{Graph: "g", Propose: "review", Container: "web", State: casework.Waiting, ReasonDraft: "look again", OpenedAt: time.Now()})
		return
	})
	if err != nil {
		t.Fatal(err)
	}
	svc := cases.New(u, time.Now, "Ada", nil)
	if err = svc.Seal(ctx, id, audit.Approved, " "); !errors.Is(err, errs.ErrSealRequired) {
		t.Fatal(err)
	}
	if err = svc.Seal(ctx, id+1, audit.Rejected, "ok"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatal(err)
	}
	var results [2]error
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() { results[i] = svc.Seal(ctx, id, audit.Rejected, "look again") })
	}
	wg.Wait()
	wins, conflicts := 0, 0
	for _, err := range results {
		if err == nil {
			wins++
		}
		if errors.Is(err, errs.ErrConflict) {
			conflicts++
		}
	}
	if wins != 1 || conflicts != 1 {
		t.Fatal(results)
	}
	err = u.Read(context.Background(), func(r port.Repos) error {
		rows, err := r.Audit().Newest(ctx, 4)
		if err != nil {
			return err
		}
		if len(rows) != 1 || rows[0].Source != audit.DraftAccepted {
			t.Fatal(rows)
		}
		c, err := r.Cases().Get(ctx, id)
		if c.State != casework.Sealed {
			t.Fatal(c)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
