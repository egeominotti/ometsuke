package egresscontrol

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

var workload = egress.Target{Key: "systemd:backup.service", Name: "backup", Kind: "systemd", Generation: "first", Cgroup: "/sys/fs/cgroup/system.slice/backup.service", BootID: "boot", Inode: 41, Enforceable: true}

func TestReviewTrialRecoveryAndIdempotency(t *testing.T) {
	ctx := t.Context()
	targets := &porttest.EgressTargets{Targets: []egress.Target{workload}}
	kernel := porttest.NewEgressKernel()
	store := porttest.NewStore()
	s := New(targets, kernel, store, "Alice")
	v, err := s.View(ctx, workload.Key, time.Time{}, time.Time{})
	if err != nil || v.Status.Mode != "inactive" || !v.Preview.Insufficient {
		t.Fatalf("initial: %#v %v", v, err)
	}
	change := Change{Key: workload.Key, Generation: workload.Generation, Revision: v.Revision, OperationID: "one", Action: "save", Reason: "Review backup", Rules: []egress.Rule{{Address: "192.0.2.3", Port: 443}}}
	v, err = s.Change(ctx, change)
	if err != nil || v.Status.Mode != "inactive" || len(v.Rules) != 1 {
		t.Fatalf("save: %#v %v", v, err)
	}
	v, err = s.Change(ctx, change)
	if err != nil {
		t.Fatal("repeat save", err)
	}
	change.Rules = nil
	change.Action = "trial"
	if _, err := s.Change(ctx, change); !errors.Is(err, errs.ErrConflict) {
		t.Fatal("operation identifier reused", err)
	}
	act := func(action string) View {
		t.Helper()
		change.Action = action
		change.Revision = v.Revision
		change.OperationID = action
		res, err := s.Change(ctx, change)
		if err != nil {
			t.Fatal(action, err)
		}
		return res
	}
	v = act("observe")
	if v.Status.Revision != v.PolicyRevision || v.Coverage != "complete" {
		t.Fatalf("observe: %#v", v)
	}
	stale := Change{Key: workload.Key, Generation: workload.Generation, Revision: v.Revision, OperationID: "stale", Action: "restore", Reason: "done"}
	v = act("trial")
	if v.Status.Mode != "trial" || v.Status.Deadline == nil {
		t.Fatal(v.Status)
	}
	if _, err := s.Change(ctx, stale); !errors.Is(err, errs.ErrConflict) {
		t.Fatal("stale", err)
	}
	v = act("confirm")
	if v.Status.Mode != "enforced" {
		t.Fatal(v.Status)
	}
	if _, err := kernel.Apply(ctx, workload, egress.Command{Action: "restore"}); err != nil {
		t.Fatal(err)
	}
	v, err = New(targets, kernel, store, "Alice").Change(ctx, change)
	if err != nil || v.Status.Mode != "observe" {
		t.Fatalf("retry after independent recovery: %#v %v", v, err)
	}
	targets.Targets[0].Generation = "second"
	v, err = s.View(ctx, workload.Key, time.Time{}, time.Time{})
	if err != nil || v.Status.Mode != "inactive" || len(v.Rules) != 1 || v.Target.Generation != "second" {
		t.Fatalf("replacement: %#v %v", v, err)
	}
	if _, err := s.Change(ctx, change); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("old retry: %v", err)
	}
	replay := New(nil, nil, store, "Alice")
	v, err = replay.View(ctx, workload.Key, time.Time{}, time.Time{})
	if err != nil || !v.ReadOnly || v.Coverage != "historical" {
		t.Fatalf("replay: %#v %v", v, err)
	}
	if _, err := replay.Change(ctx, change); !errors.Is(err, errs.ErrNotConfigured) {
		t.Fatal(err)
	}
}

type failCommit struct {
	port.UnitOfWork
	count, fail int
}

func (s *failCommit) Do(ctx context.Context, f func(port.Repos) error) error {
	s.count++
	if s.count == s.fail {
		return errors.New("disk write failed")
	}
	return s.UnitOfWork.Do(ctx, f)
}

func TestInterruptedOperationIsReconciledByReadback(t *testing.T) {
	ctx := t.Context()
	targets := &porttest.EgressTargets{Targets: []egress.Target{workload}}
	kernel := porttest.NewEgressKernel()
	store := &failCommit{UnitOfWork: porttest.NewStore(), fail: 2}
	s := New(targets, kernel, store, "Alice")
	v, _ := s.View(ctx, workload.Key, time.Time{}, time.Time{})
	c := Change{Key: workload.Key, Generation: workload.Generation, Action: "observe", OperationID: "once", Revision: v.Revision, Reason: "Start observation"}
	if _, err := s.Change(ctx, c); err == nil {
		t.Fatal("missing settlement failure")
	}
	s = New(targets, kernel, store, "Alice")
	v, err := s.Change(ctx, c)
	if err != nil || v.Status.Mode != "observe" || kernel.Applied != 1 {
		t.Fatalf("readback retry %#v %v, %d applies", v, err, kernel.Applied)
	}
}
