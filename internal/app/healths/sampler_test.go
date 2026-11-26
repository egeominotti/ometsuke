package healths_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/healths"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

func TestTheFirstSampleOnlySetsTheBaseline(t *testing.T) {
	r := newRig(t, rigOptions{})
	r.ring(100, 7)
	r.svc.Sample(context.Background())
	if es := r.losses(t); len(es) != 0 {
		t.Fatalf("the first sample stored %+v; what was lost before Ometsuke connected is not its to claim", es)
	}
}

func TestStreamLossBeforeTheFirstSampleIsCounted(t *testing.T) {
	r := newRig(t, rigOptions{})
	r.ring(100, 7)
	r.fake.SetStream(health.Stream{Received: 100, Refused: 2, RateLimited: 1})
	at := r.clock.add(time.Second)
	r.svc.Sample(context.Background())
	es := r.losses(t)
	if len(es) != 2 || es[0] != (health.LossEvent{At: at, Stage: health.StageStream, Lost: 1}) || es[1] != (health.LossEvent{At: at, Stage: health.StageLedger, Lost: 2}) {
		t.Fatalf("losses = %+v, want the new stream's single rate-limited event and two refused ledger entries", es)
	}
}

func TestARiseIsStoredAtTheSamplesTime(t *testing.T) {
	r := newRig(t, rigOptions{})
	ctx := context.Background()
	r.ring(100, 7)
	r.svc.Sample(ctx)
	r.ring(150, 10)
	at := r.clock.add(15 * time.Second)
	r.svc.Sample(ctx)
	es := r.losses(t)
	if len(es) != 1 || es[0] != (health.LossEvent{At: at, Stage: health.StageRingBuffer, Lost: 3}) {
		t.Fatalf("losses = %+v, want one of 3 on the ring buffer at %v", es, at)
	}
	r.clock.add(15 * time.Second)
	r.svc.Sample(ctx)
	if es := r.losses(t); len(es) != 1 {
		t.Errorf("a sample without a rise stored more: %+v", es)
	}
}

func TestACounterThatFellCountsFromZero(t *testing.T) {
	r := newRig(t, rigOptions{})
	ctx := context.Background()
	r.ring(100, 9)
	r.svc.Sample(ctx)
	r.ring(10, 2)
	r.clock.add(15 * time.Second)
	r.svc.Sample(ctx)
	if es := r.losses(t); len(es) != 1 || es[0].Lost != 2 || es[0].Stage != health.StageRingBuffer {
		t.Fatalf("losses = %+v, want 2 on the ring buffer", es)
	}
}

func TestTheStreamAndTheLedgerAreSampledFromTheConnection(t *testing.T) {
	r := newRig(t, rigOptions{})
	ctx := context.Background()
	r.meter.Set(health.Loss{Readings: []health.Reading{{Stage: health.StageStream, Lost: 1}, {Stage: health.StageAgentQueue, Lost: 5}}})
	r.svc.Sample(ctx)
	r.meter.Set(health.Loss{Readings: []health.Reading{{Stage: health.StageStream, Lost: 2}, {Stage: health.StageAgentQueue, Lost: 6}}})
	r.fake.SetStream(health.Stream{RateLimited: 3, Refused: 4})
	at := r.clock.add(15 * time.Second)
	r.svc.Sample(ctx)
	got := map[health.Stage]uint64{}
	for _, e := range r.losses(t) {
		if !e.At.Equal(at) {
			t.Errorf("loss at %v, want %v", e.At, at)
		}
		got[e.Stage] += e.Lost
	}
	want := map[health.Stage]uint64{health.StageAgentQueue: 1, health.StageStream: 1 + 3, health.StageLedger: 4}
	if len(got) != len(want) {
		t.Fatalf("losses = %v, want %v", got, want)
	}
	for st, n := range want {
		if got[st] != n {
			t.Errorf("%s lost %d, want %d", st, got[st], n)
		}
	}
}

func TestWithoutAMeterTheLedgerIsStillSampled(t *testing.T) {
	r := newRig(t, rigOptions{noMeter: true})
	ctx := context.Background()
	r.svc.Sample(ctx)
	r.fake.SetStream(health.Stream{Refused: 4})
	r.clock.add(15 * time.Second)
	r.svc.Sample(ctx)
	if es := r.losses(t); len(es) != 1 || es[0].Stage != health.StageLedger || es[0].Lost != 4 {
		t.Fatalf("losses = %+v, want 4 on the ledger", es)
	}
}

func TestAFailingMeterStoresNothingAndTheSamplerGoesOn(t *testing.T) {
	r := newRig(t, rigOptions{interval: 5 * time.Millisecond})
	r.meter.Fail(errs.Unavailable("Tetragon's metrics did not answer", "down"))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- r.svc.Run(ctx) }()
	deadline := time.Now().Add(5 * time.Second)
	for r.meter.Reads() < 3 {
		if time.Now().After(deadline) {
			t.Fatalf("the sampler read the meter %d times in 5 s", r.meter.Reads())
		}
		r.clock.add(time.Second)
		time.Sleep(time.Millisecond)
	}
	select {
	case err := <-done:
		t.Fatalf("Run returned %v while the meter failed", err)
	default:
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("Run = %v, want context.Canceled", err)
	}
	if es := r.losses(t); len(es) != 0 {
		t.Errorf("a failing meter stored %+v", es)
	}
}

func TestNothingIsSampledWhileNotConnected(t *testing.T) {
	r := newRig(t, rigOptions{})
	for _, st := range []health.ConnState{health.ConnNone, health.ConnConnecting, health.ConnReconnecting, health.ConnReplay} {
		r.agents.set(health.Connection{State: st, Socket: socket, Since: t0}, nil)
		r.svc.Sample(context.Background())
	}
	if n := r.meter.Reads(); n != 0 {
		t.Errorf("the meter was read %d times while not connected", n)
	}
}

func TestANewConnectionSetsANewBaseline(t *testing.T) {
	r := newRig(t, rigOptions{})
	ctx := context.Background()
	r.ring(100, 7)
	r.svc.Sample(ctx)
	// Tetragon restarted: a new connection, whose first sample is a baseline
	// again, whatever its counters say.
	since := r.clock.add(time.Minute)
	r.agents.set(health.Connection{State: health.ConnConnected, Socket: socket, Since: since}, r.fake.Connect())
	r.ring(5, 50)
	r.svc.Sample(ctx)
	if es := r.losses(t); len(es) != 0 {
		t.Fatalf("the first sample of a new connection stored %+v", es)
	}
}

func TestRunTakesTheBaselineAtOnceOnANewConnection(t *testing.T) {
	r := newRig(t, rigOptions{interval: time.Hour})
	r.ring(100, 7)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- r.svc.Run(ctx) }()
	deadline := time.Now().Add(5 * time.Second)
	for r.meter.Reads() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("no baseline within 5 s of a connection, with an hour between samples")
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
}

func TestSkippedEventsAreNotALossButRefusedEntriesAre(t *testing.T) {
	r := newRig(t, rigOptions{})
	ctx := context.Background()
	r.svc.Sample(ctx)
	r.fake.SetStream(health.Stream{Skipped: 40})
	r.clock.add(15 * time.Second)
	r.svc.Sample(ctx)
	if es := r.losses(t); len(es) != 0 {
		t.Fatalf("events the ledger skips by design were stored as lost: %+v", es)
	}
	r.fake.SetStream(health.Stream{Skipped: 40, Refused: 2})
	at := r.clock.add(15 * time.Second)
	r.svc.Sample(ctx)
	if es := r.losses(t); len(es) != 1 || es[0] != (health.LossEvent{At: at, Stage: health.StageLedger, Lost: 2}) {
		t.Fatalf("losses = %+v, want 2 refused on the ledger", es)
	}
}

func TestTheSamplerPrunesLossesPastTheRetentionHourly(t *testing.T) {
	r := newRig(t, rigOptions{})
	ctx := context.Background()
	old := health.LossEvent{At: t0.Add(-healths.Retention - time.Second), Stage: health.StageRingBuffer, Lost: 1}
	kept := health.LossEvent{At: t0.Add(-healths.Retention + 2*time.Hour), Stage: health.StageLedger, Lost: 2}
	r.add(t, old, kept)
	r.svc.Sample(ctx)
	if es := r.losses(t); len(es) != 1 || es[0].Stage != health.StageLedger {
		t.Fatalf("after the first sample = %+v, want only the loss within %v", es, healths.Retention)
	}
	r.add(t, old)
	r.clock.add(30 * time.Minute)
	r.svc.Sample(ctx)
	if es := r.losses(t); len(es) != 2 {
		t.Fatalf("pruned again within the hour: %+v", es)
	}
	r.clock.add(31 * time.Minute)
	r.svc.Sample(ctx)
	if es := r.losses(t); len(es) != 1 {
		t.Fatalf("not pruned after an hour: %+v", es)
	}
}

func TestWakeSamplesANewConnectionAtOnce(t *testing.T) {
	r := newRig(t, rigOptions{interval: time.Hour})
	r.agents.set(health.Connection{State: health.ConnConnecting, Socket: socket, Since: t0}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- r.svc.Run(ctx) }()
	time.Sleep(50 * time.Millisecond)
	if n := r.meter.Reads(); n != 0 {
		t.Fatalf("the meter was read %d times before a connection", n)
	}
	r.agents.set(health.Connection{State: health.ConnConnected, Socket: socket, Since: t0.Add(time.Second)}, r.fake.Connect())
	r.svc.Wake()
	deadline := time.Now().Add(5 * time.Second)
	for r.meter.Reads() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("Wake did not sample the new connection within 5 s, with an hour between samples")
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
}

func TestRunSamplesOnTheIntervalWithoutDrift(t *testing.T) {
	r := newRig(t, rigOptions{interval: 20 * time.Millisecond})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	start := time.Now()
	go func() { done <- r.svc.Run(ctx) }()
	for r.meter.Reads() < 11 { // the baseline at once, then ten on the ticker
		if time.Since(start) > 5*time.Second {
			t.Fatalf("%d reads in 5 s", r.meter.Reads())
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	<-done
	if d := time.Since(start); d > 600*time.Millisecond {
		t.Errorf("eleven samples 20 ms apart took %v", d)
	}
}

func TestACounterThatFellAndRoseAgainCountsEachRise(t *testing.T) {
	r := newRig(t, rigOptions{})
	ctx := context.Background()
	r.ring(100, 9)
	r.svc.Sample(ctx)
	r.ring(10, 2) // Tetragon restarted under the same connection
	r.clock.add(15 * time.Second)
	r.svc.Sample(ctx)
	r.ring(20, 5)
	r.clock.add(15 * time.Second)
	r.svc.Sample(ctx)
	es := r.losses(t)
	if len(es) != 2 || es[0].Lost != 2 || es[1].Lost != 3 {
		t.Fatalf("losses = %+v, want 2 then 3", es)
	}
}
