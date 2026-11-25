package health_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/health"
)

func TestDeltaIsTheRiseOfACounter(t *testing.T) {
	for _, tc := range []struct{ before, after, want uint64 }{
		{5, 9, 4},
		{9, 9, 0},
		// The agent restarted: its counter began again from zero.
		{9, 2, 2},
		{0, 0, 0},
	} {
		if got := health.Delta(tc.before, tc.after); got != tc.want {
			t.Errorf("Delta(%d, %d) = %d, want %d", tc.before, tc.after, got, tc.want)
		}
	}
}

func TestLossReadingOfAStage(t *testing.T) {
	l := health.Loss{Readings: []health.Reading{{Stage: health.StageRingBuffer, Passed: 7, Lost: 1}}}
	if r, ok := l.Reading(health.StageRingBuffer); !ok || r.Passed != 7 || r.Lost != 1 {
		t.Errorf("Reading(ring-buffer) = %+v, %v", r, ok)
	}
	if _, ok := l.Reading(health.StageAgentQueue); ok {
		t.Error("Reading of a stage the loss does not hold reported one")
	}
}

func TestMeteredStagesAreInTheOrderEventsPassThem(t *testing.T) {
	want := []health.Stage{health.StageRingBuffer, health.StageAgentQueue, health.StageProcessData, health.StageStream}
	got := health.MeteredStages()
	if len(got) != len(want) {
		t.Fatalf("MeteredStages = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("MeteredStages = %v, want %v", got, want)
		}
	}
}
