package porttest

import (
	"context"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// MeterState is what a LossMeter under contract is made to report: the
// counters of Loss, or a meter that does not answer.
type MeterState struct {
	Loss health.Loss
	Down bool
}

// RunLossMeterContract checks that the meters open returns satisfy
// port.LossMeter: each reports the counters of the state it was opened on,
// one reading per metered stage in order, zero for what it does not report,
// and fails when it is down or the context has ended. Each subtest opens a
// meter of its own.
func RunLossMeterContract(t *testing.T, open func(*testing.T, MeterState) port.LossMeter) {
	t.Helper()
	full := health.Loss{
		Readings: []health.Reading{
			{Stage: health.StageRingBuffer, Passed: 6180, Lost: 3},
			{Stage: health.StageAgentQueue, Passed: 6177, Lost: 1},
			{Stage: health.StageProcessData, Passed: 12},
			{Stage: health.StageStream, Lost: 4},
		},
		Cache: health.Cache{Size: 4212, Capacity: 65536, Evictions: 2},
	}
	t.Run("ReportsTheCounters", func(t *testing.T) {
		got, err := open(t, MeterState{Loss: full}).Loss(context.Background())
		if err != nil {
			t.Fatalf("Loss: %v", err)
		}
		sameLoss(t, got, full)
	})
	t.Run("ZeroForWhatItDoesNotReport", func(t *testing.T) {
		got, err := open(t, MeterState{}).Loss(context.Background())
		if err != nil {
			t.Fatalf("Loss: %v", err)
		}
		sameLoss(t, got, CompleteLoss(health.Loss{}))
	})
	t.Run("FailsWhenDown", func(t *testing.T) {
		if got, err := open(t, MeterState{Down: true}).Loss(context.Background()); err == nil {
			t.Fatalf("Loss of a meter that is down = %+v, want an error", got)
		}
	})
	t.Run("FailsOnAnEndedContext", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if got, err := open(t, MeterState{Loss: full}).Loss(ctx); err == nil {
			t.Fatalf("Loss on an ended context = %+v, want an error", got)
		}
	})
}

func sameLoss(t *testing.T, got, want health.Loss) {
	t.Helper()
	if got.Cache != want.Cache {
		t.Errorf("Cache = %+v, want %+v", got.Cache, want.Cache)
	}
	if len(got.Readings) != len(want.Readings) {
		t.Fatalf("Readings = %+v, want %+v", got.Readings, want.Readings)
	}
	for i := range want.Readings {
		if got.Readings[i] != want.Readings[i] {
			t.Errorf("reading %d = %+v, want %+v", i, got.Readings[i], want.Readings[i])
		}
	}
}
