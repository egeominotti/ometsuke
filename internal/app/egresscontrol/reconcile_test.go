package egresscontrol

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

type interruptedKernel struct {
	*porttest.EgressKernel
	interrupted bool
	reconciled  int
}

func (k *interruptedKernel) Status(ctx context.Context, t egress.Target) (egress.Status, error) {
	if k.interrupted {
		return egress.Status{}, errors.New("interrupted kernel stage")
	}
	return k.EgressKernel.Status(ctx, t)
}
func (k *interruptedKernel) Reconcile(ctx context.Context, t egress.Target) (egress.Status, error) {
	k.reconciled++
	k.interrupted = false
	return k.EgressKernel.Status(ctx, t)
}

func TestPendingEgressReconciliation(t *testing.T) {
	for _, mode := range []string{"worker", "retry"} {
		t.Run(mode, func(t *testing.T) {
			ctx := t.Context()
			k := &interruptedKernel{EgressKernel: porttest.NewEgressKernel()}
			store := &failCommit{UnitOfWork: porttest.NewStore(), fail: 2}
			s := New(&porttest.EgressTargets{Targets: []egress.Target{workload}}, k, store, "Alice")
			c := Change{Key: workload.Key, Generation: workload.Generation, Revision: "initial", OperationID: "once", Action: "observe", Reason: "observe"}
			if _, err := s.Change(ctx, c); err == nil {
				t.Fatal("expected interrupted settlement")
			}
			k.interrupted = true
			v, err := s.View(ctx, workload.Key, time.Time{}, time.Time{})
			if err != nil || v.Coverage != "unverified" || k.reconciled != 0 {
				t.Fatalf("read repaired attachment: %#v %d %v", v, k.reconciled, err)
			}
			if mode == "retry" {
				_, err = s.Change(ctx, c)
			} else {
				err = s.poll(ctx)
			}
			if err != nil || k.reconciled != 1 || k.Applied != 1 {
				t.Fatalf("reconciliation %d apply %d err %v", k.reconciled, k.Applied, err)
			}
		})
	}
}

func TestBoundedInventoryKeepsOmittedHistoryAddressable(t *testing.T) {
	ctx := t.Context()
	store := porttest.NewStore()
	if err := store.Do(ctx, func(r port.Repos) error {
		for i := range 270 {
			target := workload
			target.Key = "systemd:worker" + strconv.Itoa(i) + ".service"
			if err := r.Egress().Save(ctx, egress.Profile{Target: target}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	s := New(nil, nil, store, "Alice")
	v, err := s.View(ctx, "", time.Time{}, time.Time{})
	if err != nil || len(v.Targets) != 256 || v.DiscoveryIssue == "" {
		t.Fatalf("inventory len=%d issue=%q err=%v", len(v.Targets), v.DiscoveryIssue, err)
	}
	v, err = s.View(ctx, "systemd:worker0.service", time.Time{}, time.Time{})
	if err != nil || v.Target == nil || v.Target.Key != "systemd:worker0.service" || !v.ReadOnly {
		t.Fatalf("omitted history %#v %v", v, err)
	}
}

type failAfterDo struct{ port.UnitOfWork }

func (s failAfterDo) Do(ctx context.Context, fn func(port.Repos) error) error {
	var errCommit = errors.New("commit failed")
	return s.UnitOfWork.Do(ctx, func(r port.Repos) error {
		if err := fn(r); err != nil {
			return err
		}
		return errCommit
	})
}

func TestRetireKeepsHeartbeatWhenCommitFails(t *testing.T) {
	ctx := t.Context()
	now := time.Date(2026, 2, 9, 12, 0, 0, 0, time.UTC)
	targets := &porttest.EgressTargets{Targets: []egress.Target{workload}}
	kernel := porttest.NewEgressKernel()
	base := porttest.NewStore()
	observed := now
	if err := base.Do(ctx, func(r port.Repos) error {
		return r.Egress().Save(ctx, egress.Profile{Target: workload, ObservedSince: &observed})
	}); err != nil {
		t.Fatal(err)
	}
	s := New(targets, kernel, failAfterDo{base}, "Alice")
	id := workload.Key + "\x00" + workload.Generation
	s.heartbeat[id] = now
	targets.Targets = nil
	if err := s.poll(ctx); err == nil {
		t.Fatal("expected commit failure")
	}
	if _, ok := s.heartbeat[id]; !ok {
		t.Fatal("heartbeat was deleted before archive commit succeeded")
	}
}
