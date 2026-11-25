package healths_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

func TestTheFirstSampleOnlySetsTheBaseline(t *testing.T) {
	r := newRig(t, rigOptions{})
	r.ring(100, 7)
	r.fake.SetStream(health.Stream{Received: 100, Unmapped: 2, RateLimited: 1})
	r.svc.Sample(context.Background())
	if es := r.losses(t); len(es) != 0 {
		t.Fatalf("the first sample stored %+v; what was lost before Ometsuke connected is not its to claim", es)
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
	r.fake.SetStream(health.Stream{RateLimited: 2, Unmapped: 3})
	r.svc.Sample(ctx)
	r.meter.Set(health.Loss{Readings: []health.Reading{{Stage: health.StageStream, Lost: 2}, {Stage: health.StageAgentQueue, Lost: 6}}})
	r.fake.SetStream(health.Stream{RateLimited: 5, Unmapped: 7})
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
	r.fake.SetStream(health.Stream{Unmapped: 4})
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
