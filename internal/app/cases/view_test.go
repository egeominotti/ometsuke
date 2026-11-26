package cases

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestDeskKeepsOriginalJudgmentAfterRevisionAndMissingEvidence(t *testing.T) {
	u := porttest.NewStore()
	s := New(u, time.Now, "operator", nil)
	d := NewDesk(s, nil, false)
	at := time.Now()
	p := ledger.ProcessRef{Binary: "/tmp/recorded", Args: "<literal> --display", ExecID: "proc/=", Container: "test/host"}
	e, err := ledger.NewEntry(ledger.EntryFields{At: at, Node: "node", Kind: ledger.KindExec, Process: p})
	if err != nil {
		t.Fatal(err)
	}
	c := casework.Case{Graph: "past", Revision: 1, OpenedAt: at, Entry: e.ID, Container: p.Container, ContainerName: "<display>", Process: p.ExecID, State: casework.Waiting, Propose: decision.ProposeReview, Evidence: []ledger.EntryID{e.ID, "gone"}, Route: decision.Route{Hops: []decision.Hop{
		{Kind: decision.KindRead, Ask: "Read it?", Answer: decision.Yes, Rule: "old expression", Says: "old words"},
		{Kind: decision.KindJudged, Ask: "Does the evidence support it?", Answer: decision.Yes, Scope: decision.ScopeContainer, Thresholds: decision.Thresholds{No: .1, Yes: .9}, Judgment: &decision.Judgment{Judged: true, Probability: .94, Pin: decision.JudgePin{Name: "jev", Version: "jev-1"}, EvidenceEntries: 1}},
	}}}
	err = u.Do(t.Context(), func(r port.Repos) error {
		if err := porttest.AddEntries(t.Context(), r.Entries(), e); err != nil {
			return err
		}
		_, err := r.Cases().Add(t.Context(), c)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	v, err := d.Case(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if v.Command != "/tmp/recorded <literal> --display" || v.Container != "<display>" || v.Seal.LineageTo != "/tree/test%2Fhost?process=proc%2F%3D" {
		t.Error("display or link changed")
	}
	if len(v.Steps) != 3 || v.Steps[0].Note != "old expression" || v.Steps[1].Probability == nil || *v.Steps[1].Low != .1 || *v.Steps[1].High != .9 || v.Steps[1].Note != "Asked with 1 entry of the container." {
		t.Errorf("historical steps %+v", v.Steps)
	}
	if len(v.Evidence) != 2 || v.Evidence[1].N != 2 || v.Evidence[1].Text != "(no longer in the ledger)" || !v.Evidence[1].At.IsZero() {
		t.Errorf("missing row %+v", v.Evidence)
	}
	ov, err := d.Overview(t.Context())
	if err != nil || len(ov.Cases) != 1 || ov.Cases[0].Hops[0].Text != "old words" || !ov.Cases[0].Primary || ov.Cases[0].Hops[1].Value != "0.94" {
		t.Errorf("overview %+v %v", ov, err)
	}
}
func TestUnjudgedAndActionNotes(t *testing.T) {
	for _, tt := range []struct{ why, want string }{{"no-judge", "No judge named jev was configured. You can configure it in Settings."}, {"budget", "Today's budget is spent."}, {"no-answer", "The judge did not answer."}} {
		c := casework.Case{Propose: decision.ProposeKill, Route: decision.Route{Hops: []decision.Hop{{Kind: decision.KindJudged, Answer: decision.Uncertain, Judgment: &decision.Judgment{Why: tt.why, Pin: decision.JudgePin{Name: "jev", Version: "jev-1"}}}}}}
		rows, confidence := caseSteps(c, decision.Graph{})
		if rows[0].Probability != nil || rows[0].Answer != "Not judged" || rows[0].Note != tt.want || rows[1].Note != "Would end the process. Ometsuke does not do this itself." || confidence.Note != "0 judgments on the route. A step has no judge result." {
			t.Errorf("steps %+v confidence %+v", rows, confidence)
		}
	}
}
