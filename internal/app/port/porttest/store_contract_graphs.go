package porttest

import (
	"context"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"testing"
	"time"
)

func graphReadings(t *testing.T, u port.UnitOfWork) {
	do(t, u, func(ctx context.Context, r port.Repos) error {
		c := casework.Case{Graph: "graph", Revision: 2, State: casework.Waiting, OpenedAt: epoch, Propose: decision.ProposeReview}
		id, err := r.Cases().Add(ctx, c)
		if err != nil {
			return err
		}
		c.ID = id
		seal, err := audit.NewSeal(audit.Operator("Operator"), epoch, audit.Rejected, "Reviewed", "")
		if err != nil {
			return err
		}
		if _, err = c.SealWith(seal); err != nil {
			return err
		}
		if err = r.Cases().Put(ctx, c); err != nil {
			return err
		}
		for _, row := range []struct {
			entry  string
			rev    int
			at     time.Time
			answer decision.Answer
		}{
			{"yes", 2, epoch, decision.Yes}, {"no", 2, epoch, decision.No}, {"old", 2, epoch.Add(-time.Hour), decision.Yes}, {"revision", 1, epoch, decision.Uncertain},
		} {
			e := port.Evaluation{Entry: ledger.EntryID(row.entry), Graph: "graph", Revision: row.rev, At: row.at, Outcome: "case", Case: id}
			j := port.JudgmentRow{Entry: e.Entry, Graph: e.Graph, Revision: e.Revision, Step: "ask", At: e.At, Judged: true, Answer: row.answer}
			if err := r.Evaluations().Record(ctx, e, []port.JudgmentRow{j}); err != nil {
				return err
			}
		}
		got, err := r.Evaluations().GraphReadings(ctx, "graph", 2, "ask", epoch)
		if err != nil {
			return err
		}
		if got != (port.GraphReadings{Reached: 2, Yes: 1, No: 1, Rejected: 1}) {
			t.Fatalf("readings %+v", got)
		}
		got, err = r.Evaluations().GraphReadings(ctx, "graph", 2, "other", epoch)
		if err == nil && got != (port.GraphReadings{Reached: 2}) {
			t.Fatalf("other step %+v", got)
		}
		return err
	})
}

func recordedProbability(t *testing.T, u port.UnitOfWork) {
	do(t, u, func(ctx context.Context, r port.Repos) error {
		pin := decision.JudgePin{Name: "jev", Version: "one"}
		e := port.Evaluation{Entry: "one", Graph: "graph", Revision: 2, At: epoch, Outcome: "closed"}
		k := port.JudgmentKey{Entry: e.Entry, Graph: e.Graph, Revision: e.Revision, Step: "ask", Pin: pin}
		j := port.JudgmentRow{Entry: k.Entry, Graph: k.Graph, Revision: k.Revision, Step: k.Step, Pin: pin, Judged: true, Probability: .84, Answer: decision.Uncertain, At: epoch}
		other := j
		other.Step = "unjudged"
		other.Judged = false
		mismatch := j
		mismatch.Step = "mismatch"
		mismatch.Revision++
		if err := r.Evaluations().Record(ctx, e, []port.JudgmentRow{j, other, mismatch}); err != nil {
			return err
		}
		hit, ok, err := r.Evaluations().RecordedProbability(ctx, k)
		if err != nil || !ok || hit != .84 {
			t.Fatalf("recorded probability %v %t %v", hit, ok, err)
		}
		for _, change := range []func(*port.JudgmentKey){
			func(k *port.JudgmentKey) { k.Entry = "two" }, func(k *port.JudgmentKey) { k.Graph = "else" },
			func(k *port.JudgmentKey) { k.Revision++ }, func(k *port.JudgmentKey) { k.Step = "other" },
			func(k *port.JudgmentKey) { k.Pin.Name = "other" }, func(k *port.JudgmentKey) { k.Pin.Version = "two" },
			func(k *port.JudgmentKey) { k.Step = "unjudged" }, func(k *port.JudgmentKey) { k.Step = "mismatch"; k.Revision++ },
		} {
			miss := k
			change(&miss)
			if _, ok, err := r.Evaluations().RecordedProbability(ctx, miss); ok || err != nil {
				t.Fatalf("unexpected answer for %+v: %t, %v", miss, ok, err)
			}
		}
		return nil
	})
}
