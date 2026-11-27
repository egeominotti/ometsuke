package egresscontrol

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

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
