package decide_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

func awaitMatch(t *testing.T, h *harness, n int32) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for h.matched.Load() < n {
		if time.Now().After(deadline) {
			t.Fatal("entry did not reach the scheduler")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestPendingWalkUsesReplacementJudgeAndDoesNotReuseOldAnswers(t *testing.T) {
	first, second := porttest.NewJudge("jev", "first"), porttest.NewJudge("jev", "second")
	h := setup(t, first, 10000, "person")
	h.start(t)
	one, two := event(t, "one", 0), event(t, "two", time.Nanosecond)
	h.store(t, one, two)
	h.s.Publish(one)
	awaitMatch(t, h, 1)
	h.time.Add(int64(4 * time.Second))
	h.wait(t, 1)
	h.s.Publish(two)
	awaitMatch(t, h, 2)
	h.s.SetJudge(map[string]port.Judge{"jev": second}, "person")
	h.time.Add(int64(4 * time.Second))
	h.wait(t, 2)
	a, b := first.Calls(), second.Calls()
	if len(a) != 1 || len(b) != 1 || a[0].Document != b[0].Document {
		t.Fatalf("same input should call each provider once, got %d and %d", len(a), len(b))
	}
	second.Offer("some-other-version")
	h.s.SetJudge(map[string]port.Judge{"jev": second}, "record")
	if state := h.s.Graphs()[0]; state.Runnable || state.Why != "pin-not-offered" {
		t.Fatalf("wrong pin accepted: %+v", state)
	}
}

func TestWalkUsesUpdatedBudgetPolicy(t *testing.T) {
	h := setup(t, nil, 0, "person")
	h.start(t)
	e := event(t, "p", 0)
	h.store(t, e)
	h.s.Publish(e)
	awaitMatch(t, h, 1)
	h.s.SetJudge(map[string]port.Judge{"jev": porttest.NewJudge("jev", "new")}, "record")
	if !h.s.Graphs()[0].Runnable {
		t.Fatal("graph still disabled after matching its judge pin")
	}
	h.time.Add(int64(4 * time.Second))
	cases, _ := h.wait(t, 1)
	if len(cases) != 0 {
		t.Fatal("updated budget policy should have recorded and closed this route")
	}
}
