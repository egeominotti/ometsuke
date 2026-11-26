package apitypes_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/decide"
)

func TestDeskAndGraphArraysAndOptionalEvidence(t *testing.T) {
	v := apitypes.FromCase(cases.Detail{Evidence: []cases.EvidenceRow{{N: 3, Text: "(no longer in the ledger)"}}})
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"evidence":[{"n":3,"text":"(no longer in the ledger)"}]`, `"explanation":[]`, `"steps":[]`, `"answers":[]`} {
		if !strings.Contains(string(b), field) {
			t.Errorf("missing %s", field)
		}
	}
	g := apitypes.FromGraphs(decide.GraphView{})
	if g.Graphs == nil || g.Steps == nil || g.Question.Judges == nil || g.Answers.Parts == nil {
		t.Fatal("empty graph contains null arrays")
	}
	zero := 0.
	p := apitypes.FromCase(cases.Detail{Steps: []cases.Step{{Probability: &zero, Low: &zero, High: &zero}}})
	if p.Steps[0].Probability == nil || p.Steps[0].Target != nil || p.Steps[0].Answer != nil {
		t.Fatal("zero probability lost its judged variant")
	}
}
