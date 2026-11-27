package egresscontrol

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

type stalledDiscovery struct {
	*porttest.EgressTargets
	started chan struct{}
}

func (d stalledDiscovery) Resolve(ctx context.Context, _ string) (egress.Target, error) {
	if err := ctx.Err(); err != nil {
		return egress.Target{}, err
	}
	close(d.started)
	<-ctx.Done()
	return egress.Target{}, ctx.Err()
}

func TestCanceledOperationDoesNotWaitForEgressDiscovery(t *testing.T) {
	for _, blocked := range []string{"review", "poll"} {
		t.Run(blocked, func(t *testing.T) {
			ctx := t.Context()
			store := porttest.NewStore()
			if err := store.Do(ctx, func(r port.Repos) error {
				return r.Egress().Save(ctx, egress.Profile{Target: workload, ObservedSince: new(time.Now())})
			}); err != nil {
				t.Fatal(err)
			}
			d := stalledDiscovery{&porttest.EgressTargets{Targets: []egress.Target{workload}}, make(chan struct{})}
			s := New(d, porttest.NewEgressKernel(), store, "operator")
			change := func(ctx context.Context) error {
				_, err := s.Change(ctx, Change{Key: workload.Key, Generation: workload.Generation, Revision: "initial", OperationID: "save", Action: "save", Reason: "Review observation"})
				return err
			}
			first, second := s.poll, change
			if blocked == "poll" {
				first, second = change, s.poll
			}
			owner, release := context.WithCancel(ctx)
			defer release()
			finished := make(chan error, 1)
			go func() { finished <- first(owner) }()
			<-d.started
			defer func() {
				release()
				if err := <-finished; !errors.Is(err, context.Canceled) {
					t.Error(err)
				}
			}()
			waiter, cancel := context.WithTimeout(ctx, 25*time.Millisecond)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- second(waiter) }()
			select {
			case err := <-done:
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("%s returned %v", blocked, err)
				}
			case <-time.After(2 * time.Second):
				t.Fatalf("canceled %s still waits for workload discovery", blocked)
			}
		})
	}
}
