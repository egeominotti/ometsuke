package egresscontrol

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestRecreatedDockerDraftAndGenerationRetirement(t *testing.T) {
	ctx := t.Context()
	original := workload
	original.Kind = "docker"
	original.Key = "docker:" + strings.Repeat("a", 64)
	targets := &porttest.EgressTargets{Targets: []egress.Target{original}}
	k := porttest.NewEgressKernel()
	store := porttest.NewStore()
	s := New(targets, k, store, "Alice")
	c := Change{Key: original.Key, Generation: original.Generation, Action: "save", OperationID: "save", Revision: "initial", Reason: "Select the database", Rules: []egress.Rule{{Address: "192.0.2.42", Port: 5432}}}
	v, err := s.Change(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	c.Action = "observe"
	c.OperationID = "observe"
	c.Revision = v.Revision
	c.Rules = nil
	if _, err := s.Change(ctx, c); err != nil {
		t.Fatal(err)
	}
	replacement := original
	replacement.Key = "docker:" + strings.Repeat("b", 64)
	replacement.Generation = "new"
	replacement.Inode++
	targets.Targets = []egress.Target{replacement}
	if err := s.poll(ctx); err != nil {
		t.Fatal(err)
	}
	if active, _ := k.Status(ctx, original); active.Mode != "inactive" {
		t.Fatalf("vanished binding still attached: %v", active)
	}
	v, err = s.View(ctx, replacement.Key, time.Time{}, time.Time{})
	if err != nil || len(v.Rules) != 1 || v.Rules[0].Port != 5432 || v.Status.Mode != "inactive" || v.ObservedSince != nil || slices.Contains(v.Actions, "trial") {
		t.Fatalf("recreated: %#v %v", v, err)
	}
	v, err = s.ViewGeneration(ctx, original.Key, original.Generation, time.Time{}, time.Time{})
	if err != nil || !v.ReadOnly || len(v.Actions) != 0 || v.Coverage != "historical" {
		t.Fatalf("archived: %#v %v", v, err)
	}
}

func TestSealPartialCoverageAndExpiry(t *testing.T) {
	ctx := t.Context()
	now := time.Now().UTC()
	targets := &porttest.EgressTargets{Targets: []egress.Target{workload}}
	k := porttest.NewEgressKernel()
	k.Now = func() time.Time { return now }
	s := New(targets, k, porttest.NewStore(), "Alice")
	v, err := s.View(ctx, workload.Key, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	c := Change{Key: workload.Key, Generation: workload.Generation, Revision: v.Revision, Action: "save", OperationID: "one", Rules: []egress.Rule{{Address: "192.0.2.42", Port: 443}}}
	if _, err := s.Change(ctx, c); !errors.Is(err, errs.ErrSealRequired) {
		t.Fatalf("without seal: %v", err)
	}
	c.Reason = "Review"
	v, err = s.Change(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	action := func(mode, id string) {
		t.Helper()
		c.Action = mode
		c.OperationID = id
		c.Revision = v.Revision
		c.Rules = nil
		v, err = s.Change(ctx, c)
		if err != nil {
			t.Fatal(err)
		}
	}
	action("observe", "two")
	action("trial", "three")
	partial := v.Status
	partial.IPv6 = false
	k.Bindings[workload.Key+"\x00"+workload.Generation] = partial
	v, err = s.View(ctx, workload.Key, time.Time{}, time.Time{})
	if err != nil || v.Coverage != "partial" || slices.Contains(v.Actions, "confirm") {
		t.Fatalf("partial: %#v %v", v, err)
	}
	c.Action = "confirm"
	c.OperationID = "partial"
	c.Revision = v.Revision
	if _, err := s.Change(ctx, c); !errors.Is(err, errs.ErrConflict) {
		t.Fatal("partial confirmed", err)
	}
	now = now.Add(time.Minute)
	v, err = s.View(ctx, workload.Key, time.Time{}, time.Time{})
	if err != nil || v.Status.Mode != "observe" {
		t.Fatal(v.Status, err)
	}
	action("trial", "four")
	action("confirm", "five")
	first := v.Status.Revision
	c.Action = "save"
	c.Rules = []egress.Rule{{Address: "192.0.2.8", Port: 80}}
	c.OperationID = "six"
	c.Revision = v.Revision
	v, err = s.Change(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	action("trial", "seven")
	now = now.Add(time.Minute)
	v, err = s.View(ctx, workload.Key, time.Time{}, time.Time{})
	if err != nil || v.Status.Mode != "enforced" || v.Status.Revision != first {
		t.Fatalf("fallback %#v %v", v.Status, err)
	}
}

func TestLosingEligibilityRetiresAndStartsNewObservationPeriod(t *testing.T) {
	ctx := t.Context()
	now := time.Now().UTC()
	targets := &porttest.EgressTargets{Targets: []egress.Target{workload}}
	k := porttest.NewEgressKernel()
	s := New(targets, k, porttest.NewStore(), "Alice")
	s.now = func() time.Time { return now }
	c := Change{Key: workload.Key, Generation: workload.Generation, Revision: "initial", OperationID: "start", Action: "observe", Reason: "Start"}
	if _, err := s.Change(ctx, c); err != nil {
		t.Fatal(err)
	}
	targets.Targets[0].Enforceable = false
	if err := s.poll(ctx); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Hour)
	v, err := s.View(ctx, workload.Key, time.Time{}, time.Time{})
	if err != nil || v.Status.Mode != "inactive" || v.ObservedSince != nil || !slices.Contains(v.Actions, "observe") {
		t.Fatalf("after retirement: %#v %v", v, err)
	}
	c.OperationID = "again"
	c.Revision = v.Revision
	v, err = s.Change(ctx, c)
	if err != nil || v.ObservedSince == nil || !v.ObservedSince.Equal(now) {
		t.Fatalf("new observation: %#v %v", v, err)
	}
}
