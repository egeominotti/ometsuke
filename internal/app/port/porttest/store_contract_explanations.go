package porttest

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func explanationRoundTrip(t *testing.T, store port.UnitOfWork) {
	at := time.Unix(100, 2).UTC()
	x, err := casework.NewExplanation("One", []casework.Claim{{Text: "Seen", Refs: []int{1}}}, 1, "model", at)
	if err != nil {
		t.Fatal(err)
	}
	var id int
	do(t, store, func(ctx context.Context, r port.Repos) error {
		var err error
		id, err = r.Cases().Add(ctx, casework.Case{OpenedAt: at, State: casework.Waiting})
		if err != nil {
			return err
		}
		repo := r.Explanations()
		if _, _, err = repo.Case(ctx, id); !errors.Is(err, errs.ErrNotFound) {
			t.Fatalf("missing case explanation: %v", err)
		}
		if err = repo.PutCase(ctx, id, "writing", casework.Explanation{}); err != nil {
			return err
		}
		ids, err := repo.Writing(ctx, 0, 2)
		if err != nil || len(ids) != 1 || ids[0] != id {
			t.Fatalf("writing: %v %v", ids, err)
		}
		if err = repo.PutCase(ctx, id, "ready", x); err != nil {
			return err
		}
		if err = repo.AddAnswer(ctx, id, "What?", x.Claims, at); err != nil {
			return err
		}
		return repo.PutEntry(ctx, "entry", x)
	})
	x.Claims[0].Refs[0] = 2
	do(t, store, func(ctx context.Context, r port.Repos) error {
		repo := r.Explanations()
		st, observed, err := repo.Case(ctx, id)
		if err != nil || st != "ready" || observed.Claims[0].Refs[0] != 1 {
			t.Fatalf("case: %s %+v %v", st, observed, err)
		}
		as, err := repo.Answers(ctx, id)
		if err != nil || len(as) != 1 || as[0].Question != "What?" || !as[0].At.Equal(at) || as[0].Claims[0].Refs[0] != 1 {
			t.Fatalf("answers: %+v %v", as, err)
		}
		entry, err := repo.Entry(ctx, "entry")
		if err != nil || entry.Claims[0].Refs[0] != 1 {
			t.Fatalf("entry: %+v %v", entry, err)
		}
		ids, err := repo.Writing(ctx, 0, 2)
		if err != nil || len(ids) != 0 {
			t.Fatalf("writing: %v %v", ids, err)
		}
		return nil
	})
	t.Run("bounded writing backlog", func(t *testing.T) { writingBacklog(t, store) })
}

func writingBacklog(t *testing.T, store port.UnitOfWork) {
	do(t, store, func(ctx context.Context, r port.Repos) error {
		var pending []int
		for i := range 3 {
			id, err := r.Cases().Add(ctx, casework.Case{Graph: "queue-" + strconv.Itoa(i), State: casework.Waiting})
			if err != nil {
				return err
			}
			if err := r.Explanations().PutCase(ctx, id, "writing", casework.Explanation{}); err != nil {
				return err
			}
			pending = append(pending, id)
		}
		repo := r.Explanations()
		ids, err := repo.Writing(ctx, 0, 2)
		if err != nil || !slices.Equal(ids, pending[:2]) {
			t.Fatalf("first two durable drafts = %v, want %v, error %v", ids, pending[:2], err)
		}
		ids, err = repo.Writing(ctx, pending[0], 2)
		if err != nil || !slices.Equal(ids, pending[1:]) {
			t.Fatalf("next two durable drafts = %v, want %v, error %v", ids, pending[1:], err)
		}
		return nil
	})
}
