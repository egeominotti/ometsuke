package decide_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/decide"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestReplayUsesOnlyMatchingRecordedJudgmentsAndLocalEvidence(t *testing.T) {
	ctx := t.Context()
	j := porttest.NewJudge("jev", "test")
	h := setup(t, j, 10000, "person")
	g := graph(t, 3*time.Second)
	pin := g.Judge()
	ask := func(id int, rev int, step string, p decision.JudgePin, judged bool, prob float64) {
		e := event(t, fmt.Sprint(id), time.Duration(id)*time.Minute)
		h.store(t, e)
		if err := h.u.Do(ctx, func(r port.Repos) error {
			ev := port.Evaluation{Entry: e.ID, Graph: g.Name(), Revision: rev, At: e.At, Outcome: "closed"}
			row := port.JudgmentRow{Entry: e.ID, Graph: ev.Graph, Revision: rev, Step: step, Pin: p, Judged: judged, Probability: prob, Answer: decision.No, At: e.At}
			return r.Evaluations().Record(ctx, ev, []port.JudgmentRow{row})
		}); err != nil {
			t.Fatal(err)
		}
	}
	ask(1, 1, "ask", pin, true, .94)
	connected := event(t, "1", time.Minute)
	outbound := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindKprobe, Exec: "1", Container: "web", Binary: "/tmp/app", Hook: "tcp_connect", At: connected.At.Add(time.Second)})
	h.store(t, outbound)
	ask(2, 1, "ask", pin, true, .1)
	ask(3, 1, "ask", pin, true, .5)
	ask(4, 2, "ask", pin, true, .1)
	ask(5, 1, "other", pin, true, .1)
	ask(6, 1, "ask", decision.JudgePin{Name: pin.Name, Version: "other"}, true, .1)
	ask(7, 1, "ask", pin, false, 0)
	h.store(t, event(t, "unjudged", 10*time.Minute))
	want := decide.Replay{Graph: g.Name(), Revision: 1, Sampled: 9, Skipped: 1, Closed: 1, Review: 1, Isolate: 1, Unavailable: 5}
	for range 2 {
		got, err := h.s.Replay(ctx, g.Name())
		if err != nil || got != want || len(j.Calls()) != 0 {
			t.Fatalf("got %+v, error %v, provider calls %d", got, err, len(j.Calls()))
		}
	}
	if _, err := h.s.Replay(ctx, "missing"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestReplaySamplesNewest200LedgerEntries(t *testing.T) {
	h := setup(t, nil, 10000, "person")
	old := event(t, "older", -time.Minute)
	h.store(t, old)
	var rows []ledger.Entry
	for i := range 200 {
		rows = append(rows, porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: ledger.ExecID(fmt.Sprint(i)), Binary: "/usr/bin/id", At: old.At.Add(time.Second * time.Duration(i+1))}))
	}
	h.store(t, rows...)
	v, err := h.s.Replay(t.Context(), "screen")
	if err != nil || v.Sampled != 200 || v.Skipped != 200 || v.Unavailable != 0 {
		t.Fatalf("%+v %v", v, err)
	}
}
