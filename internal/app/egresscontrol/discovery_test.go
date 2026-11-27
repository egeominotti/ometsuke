package egresscontrol

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type partialDiscovery struct {
	porttest.EgressTargets
	listCalls int
	err       error
}

func (d *partialDiscovery) List(context.Context) ([]egress.Target, error) {
	d.listCalls++
	return nil, d.err
}
func TestSelectedWorkloadIsIndependentOfOtherRuntimeDiscovery(t *testing.T) {
	d := &partialDiscovery{Targets: []egress.Target{workload}, err: errs.ErrUnavailable}
	s := New(d, porttest.NewEgressKernel(), porttest.NewStore(), "Alice")
	v, err := s.View(t.Context(), workload.Key, time.Time{}, time.Time{})
	if err != nil || v.ReadOnly || v.Target.Key != workload.Key || d.listCalls != 0 {
		t.Fatalf("selected %#v err=%v list calls=%d", v, err, d.listCalls)
	}
	if _, err := s.View(t.Context(), "", time.Time{}, time.Time{}); !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("missing inventory failure: %v", err)
	}
}

type slowInventory struct {
	porttest.EgressTargets
	entered, release chan struct{}
}

func (d *slowInventory) List(ctx context.Context) ([]egress.Target, error) {
	close(d.entered)
	select {
	case <-d.release:
		return d.EgressTargets.List(ctx)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
func TestInventoryDoesNotHoldUpSelectedReview(t *testing.T) {
	d := &slowInventory{Targets: []egress.Target{workload}, entered: make(chan struct{}), release: make(chan struct{})}
	s := New(d, porttest.NewEgressKernel(), porttest.NewStore(), "Alice")
	ctx := t.Context()
	go func() { _, _ = s.View(ctx, "", time.Time{}, time.Time{}) }()
	<-d.entered
	defer close(d.release)
	selected := make(chan error, 1)
	go func() { _, err := s.View(ctx, workload.Key, time.Time{}, time.Time{}); selected <- err }()
	select {
	case err := <-selected:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("unrelated runtime inventory held the selected workload review")
	}
}
