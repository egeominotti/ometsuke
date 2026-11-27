package egresscontrol

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

type cancelAfterDrain struct {
	*porttest.EgressKernel
	cancel context.CancelFunc
}

func (k cancelAfterDrain) Drain(ctx context.Context, target egress.Target) ([]egress.Attempt, uint64, error) {
	attempts, lost, err := k.EgressKernel.Drain(ctx, target)
	k.cancel()
	return attempts, lost, err
}

func TestShutdownPreservesEvidenceAlreadyDrained(t *testing.T) {
	ctx := t.Context()
	pollCtx, stop := context.WithCancel(ctx)
	defer stop()
	kernel := cancelAfterDrain{porttest.NewEgressKernel(), stop}
	targets := &porttest.EgressTargets{Targets: []egress.Target{workload}}
	store := porttest.NewStore()
	s := New(targets, kernel, store, "Alice")
	_, err := s.Change(ctx, Change{Key: workload.Key, Generation: workload.Generation, Revision: "initial", OperationID: "watch", Action: "observe", Reason: "Observe attempts"})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	kernel.Record(workload, []egress.Attempt{{At: now, Address: "192.0.2.9", Port: 443, Verdict: "unknown", Count: 3}}, 2)
	if err := s.poll(pollCtx); err != nil && !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	restarted := New(targets, kernel, store, "Alice")
	view, err := restarted.View(ctx, workload.Key, now.Add(-time.Second), now.Add(time.Second))
	if err != nil || view.Preview.Unknown != 3 || view.Preview.Lost != 2 {
		t.Fatalf("drained sample after restart: %+v, error %v", view.Preview, err)
	}
}

func TestDrainedBatchWaitsForBusyWriter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := t.Context()
		kernel := porttest.NewEgressKernel()
		store := porttest.NewStore()
		s := New(&porttest.EgressTargets{Targets: []egress.Target{workload}}, kernel, store, "Alice")
		_, err := s.Change(ctx, Change{Key: workload.Key, Generation: workload.Generation, Revision: "initial", OperationID: "watch", Action: "observe", Reason: "Observe attempts"})
		if err != nil {
			t.Fatal(err)
		}
		now := time.Now()
		kernel.Record(workload, []egress.Attempt{{At: now, Address: "192.0.2.9", Port: 443, Count: 3}}, 0)
		locked := make(chan struct{})
		released := make(chan struct{})
		go func() {
			defer close(released)
			if err := store.Do(ctx, func(port.Repos) error {
				close(locked)
				time.Sleep(3 * time.Second)
				return nil
			}); err != nil {
				t.Error(err)
			}
		}()
		<-locked
		err = s.poll(ctx)
		<-released
		if err != nil {
			t.Fatal(err)
		}
		view, err := s.View(ctx, workload.Key, now.Add(-time.Second), now.Add(time.Second))
		if err != nil || view.Preview.Unknown != 3 {
			t.Fatalf("sample after writer released: %+v, error %v", view.Preview, err)
		}
	})
}

func TestRetainedEvidenceAndAlertReceipt(t *testing.T) {
	ctx := t.Context()
	now := time.Now().UTC()
	targets := &porttest.EgressTargets{Targets: []egress.Target{workload}}
	k := porttest.NewEgressKernel()
	store := porttest.NewStore()
	s := New(targets, k, store, "Alice")
	s.now = func() time.Time { return now }
	v, err := s.View(ctx, workload.Key, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"save", "observe"} {
		c := Change{Key: workload.Key, Generation: workload.Generation, Revision: v.Revision, OperationID: action, Action: action, Reason: "Review dependencies"}
		if action == "save" {
			c.Rules = []egress.Rule{{Address: "192.0.2.4", Port: 443}}
		}
		v, err = s.Change(ctx, c)
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := store.Do(ctx, func(r port.Repos) error { return r.Settings().Put(ctx, "alerts.enabled", "true") }); err != nil {
		t.Fatal(err)
	}
	record := egress.Attempt{Address: "192.0.2.9", Port: 443, Revision: v.PolicyRevision, Verdict: "outside", Count: 1}
	for range 2 {
		now = now.Add(time.Second)
		record.At = now
		k.Record(workload, []egress.Attempt{record}, 2)
		if err := s.poll(ctx); err != nil {
			t.Fatal(err)
		}
	}
	v, err = s.View(ctx, workload.Key, now.Add(-time.Hour), now.Add(time.Nanosecond))
	if err != nil || v.Preview.Outside != 2 || v.Preview.Lost != 4 || v.Preview.Unknown != 0 || len(v.Destinations) != 1 || len(v.Destinations[0].Attempts) != 2 {
		t.Fatalf("preview: %#v %v", v, err)
	}
	if err := store.Read(ctx, func(r port.Repos) error {
		records, err := r.Alerts().Newest(ctx, 5)
		if err != nil {
			return err
		}
		if len(records) != 1 || records[0].State != alert.Pending || records[0].Egress.Count != 2 || !records[0].Egress.Last.Equal(now) || records[0].Egress.Generation != workload.Generation {
			t.Fatalf("alerts: %#v", records)
		}
		due, err := r.Alerts().Due(ctx, now)
		if err != nil || due.ID != records[0].ID {
			t.Fatalf("due %#v %v", due, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	burst := make([]egress.Attempt, egress.MaxEvidence+1)
	for i := range burst {
		burst[i] = egress.Attempt{Address: "192.0.2.4", Port: 443, Verdict: "allowed", Count: 1, At: now.Add(time.Duration(i+1) * time.Microsecond)}
	}
	k.Record(workload, burst, 0)
	now = now.Add(time.Second)
	if err := s.poll(ctx); err != nil {
		t.Fatal(err)
	}
	v, err = s.View(ctx, workload.Key, time.Time{}, time.Time{})
	if err != nil || v.Preview.Evicted != 3 || v.Preview.Allowed != egress.MaxEvidence || len(v.Destinations) != 1 {
		t.Fatalf("bounded: %#v %v", v.Preview, err)
	}
}

func TestRestartMarksEvenShortSamplingInterruption(t *testing.T) {
	ctx := t.Context()
	now := time.Now().UTC()
	targets := &porttest.EgressTargets{Targets: []egress.Target{workload}}
	k := porttest.NewEgressKernel()
	store := porttest.NewStore()
	s := New(targets, k, store, "Alice")
	s.now = func() time.Time { return now }
	v, err := s.Change(ctx, Change{Key: workload.Key, Generation: workload.Generation, Revision: "initial", OperationID: "start", Action: "observe", Reason: "Watch"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.poll(ctx); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Second)
	s = New(targets, k, store, "Alice")
	s.now = func() time.Time { return now }
	if err := s.poll(ctx); err != nil {
		t.Fatal(err)
	}
	v, err = s.View(ctx, workload.Key, now.Add(-time.Millisecond), now)
	if err != nil || !v.Preview.Gaps || v.Preview.Unknown != 0 {
		t.Fatalf("short interruption: %#v %v", v.Preview, err)
	}
}
