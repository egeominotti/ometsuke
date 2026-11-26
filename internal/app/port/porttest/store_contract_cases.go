package porttest

import (
	"context"
	"errors"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"slices"
	"testing"
	"time"
)

func caseLifecycle(t *testing.T, u port.UnitOfWork) {
	do(t, u, func(ctx context.Context, r port.Repos) error {
		repo := r.Cases()
		c := casework.Case{State: casework.Waiting, Graph: "graph", Revision: 1, Propose: "review", OpenedAt: epoch, Container: "web", Evidence: []ledger.EntryID{"a"}}
		empty := casework.Case{State: casework.Waiting, Graph: "empty", Propose: "review", Container: "web", OpenedAt: epoch}
		emptyID, err := repo.Add(ctx, empty)
		if err != nil {
			return err
		}
		empty.ID = emptyID
		if err = repo.Put(ctx, empty); err != nil {
			return err
		}
		id, err := repo.Add(ctx, c)
		if err != nil {
			return err
		}
		got, err := repo.WaitingFor(ctx, "graph", "review", "web")
		if err != nil {
			return err
		}
		if got.ID != id {
			t.Fatalf("wrong case %v", got)
		}
		got.Evidence[0] = "private copy"
		got, err = repo.WithEvidence(ctx, "a")
		if err != nil {
			return err
		}
		if got.ID != id {
			t.Fatal(got)
		}
		seal, err := audit.NewSeal(audit.Operator("test"), epoch.Add(time.Hour), audit.Approved, "ok", "")
		if err != nil {
			return err
		}
		if _, err = got.SealWith(seal); err != nil {
			return err
		}
		if err = repo.Put(ctx, got); err != nil {
			return err
		}
		if _, err = repo.WaitingFor(ctx, "graph", "review", "web"); !errors.Is(err, errs.ErrNotFound) {
			t.Fatalf("waiting after seal: %v", err)
		}
		c.OpenedAt = epoch.Add(time.Minute)
		id2, err := repo.Add(ctx, c)
		if err != nil {
			return err
		}
		recent, err := repo.WithEvidence(ctx, "a")
		if err != nil {
			return err
		}
		if id2 <= id || recent.ID != id2 {
			t.Fatalf("newest case: %v", recent)
		}
		closed, err := repo.Sealed(ctx, epoch)
		if err != nil {
			return err
		}
		if len(closed) != 1 || closed[0].ID != id {
			t.Fatal(closed)
		}
		return nil
	})
}
func evaluationTotals(t *testing.T, u port.UnitOfWork) {
	do(t, u, func(ctx context.Context, r port.Repos) error {
		repo := r.Evaluations()
		for i, out := range []string{"closed", "case", "error"} {
			e := port.Evaluation{Entry: ledger.EntryID([]string{"a", "b", "c"}[i]), Graph: "graph", Revision: 1, Outcome: out, At: epoch}
			js := []port.JudgmentRow{{Entry: e.Entry, Graph: e.Graph, Revision: 1, Step: "ask", Answer: "uncertain", At: epoch}}
			if err := repo.Record(ctx, e, js); err != nil {
				return err
			}
			if err := repo.Record(ctx, e, js); !errors.Is(err, errs.ErrConflict) {
				t.Fatalf("duplicate: %v", err)
			}
			if yes, err := repo.Exists(ctx, e.Entry, e.Graph); err != nil || !yes {
				t.Fatalf("exists: %v %v", yes, err)
			}
		}
		if err := repo.Dropped(ctx, epoch.Format(time.DateOnly), 4); err != nil {
			return err
		}
		n, c, p, d, err := repo.Counts(ctx, epoch)
		if err != nil {
			return err
		}
		if n != 3 || c != 1 || p != 1 || d != 4 {
			t.Fatalf("counts=%d,%d,%d,%d", n, c, p, d)
		}
		no, unc, yes, err := repo.Answers(ctx, "graph", "ask", epoch)
		if err != nil {
			return err
		}
		if no != 0 || unc != 3 || yes != 0 {
			t.Fatalf("answers=%d,%d,%d", no, unc, yes)
		}
		return nil
	})
}

func caseRoutesByRevision(t *testing.T, u port.UnitOfWork) {
	do(t, u, func(ctx context.Context, r port.Repos) error {
		cases := r.Cases()
		for _, item := range []struct {
			name      string
			rev       int
			container ledger.ContainerID
			opened    time.Time
		}{
			{"graph", 1, "web", epoch}, {"graph", 1, "db", epoch.Add(time.Minute)},
			{"other", 1, "other", epoch}, {"graph", 2, "other", epoch}, {"graph", 1, "last", epoch.Add(time.Minute)},
		} {
			c := casework.Case{Graph: item.name, Revision: item.rev, Container: item.container, OpenedAt: item.opened, State: casework.Waiting, Propose: "review"}
			if _, err := cases.Add(ctx, c); err != nil {
				return err
			}
		}
		var ids []int
		for c, err := range cases.GraphRoutes(ctx, "graph", 1) {
			if err != nil {
				return err
			}
			ids = append(ids, c.ID)
		}
		if !slices.Equal(ids, []int{5, 2, 1}) {
			t.Fatalf("case routes for graph revision: %v", ids)
		}
		return nil
	})
}
