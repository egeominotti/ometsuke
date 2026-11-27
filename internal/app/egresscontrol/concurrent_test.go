package egresscontrol

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestCompetingReviewsKeepOneIntentAndItsAudit(t *testing.T) {
	ctx := t.Context()
	targets := &porttest.EgressTargets{Targets: []egress.Target{workload}}
	store := &failCommit{UnitOfWork: porttest.NewStore(), fail: 1}
	k := porttest.NewEgressKernel()
	s := New(targets, k, store, "Alice")
	c := Change{Key: workload.Key, Generation: workload.Generation, Revision: "initial", OperationID: "failed", Action: "observe", Reason: "Observe dependencies"}
	if _, err := s.Change(ctx, c); err == nil || k.Applied != 0 {
		t.Fatalf("failed intent triggered %d applications: %v", k.Applied, err)
	}
	var wg sync.WaitGroup
	errsOut := make(chan error, 2)
	for _, id := range []string{"a", "b"} {
		wg.Go(func() { request := c; request.OperationID = id; _, err := s.Change(ctx, request); errsOut <- err })
	}
	wg.Wait()
	close(errsOut)
	var applied, conflicts int
	for err := range errsOut {
		switch {
		case err == nil:
			applied++
		case errors.Is(err, errs.ErrConflict):
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	if applied != 1 || conflicts != 1 || k.Applied != 1 {
		t.Fatalf("%d accepted, %d conflicts, %d kernel operations", applied, conflicts, k.Applied)
	}
	if err := store.Read(ctx, func(r port.Repos) error {
		records, err := r.Audit().Newest(ctx, 10)
		if err != nil {
			return err
		}
		if len(records) != 2 || records[1].Reason != c.Reason || records[1].Actor.Name != "Alice" {
			t.Fatalf("records %+v", records)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestAllExpiredExceptionsCannotStartTrial(t *testing.T) {
	ctx := t.Context()
	now := time.Now().UTC()
	s := New(&porttest.EgressTargets{Targets: []egress.Target{workload}}, porttest.NewEgressKernel(), porttest.NewStore(), "Alice")
	s.now = func() time.Time { return now }
	v, err := s.View(ctx, workload.Key, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	c := Change{Key: workload.Key, Generation: workload.Generation, Reason: "Temporary dependency", Rules: []egress.Rule{{Address: "192.0.2.2", Port: 443, ExpiresAt: &now}}}
	for _, action := range []string{"save", "observe", "trial"} {
		c.Action = action
		c.OperationID = action
		c.Revision = v.Revision
		v, err = s.Change(ctx, c)
		if action != "trial" && err != nil {
			t.Fatal(err)
		}
		c.Rules = nil
	}
	if !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("trial of expired allowlist: %v", err)
	}
}
